#!/usr/bin/env python3
"""Extract a Python package API with griffe for the Docyard docs format.

Usage:

    python extract-python.py --package <name> --src <dir> --out <file.json>
        [--docstring-style auto|google|numpy|sphinx]

The script reads the package statically (nothing is imported) and writes a
JSON document that the Go side turns into a version 2 docs file. Items have
the field names of the docs schema, with two differences that only the Go
side can resolve: every item carries a "key" (its public dotted path) and a
"parentKey", and every field that holds an item id holds the key of the
target item instead. Prose links are written [text](docyard:<key>).

Docstrings are parsed here (see docyard_docstrings.py) and their reST markup
converted to Markdown (see docyard_rst.py); griffe supplies the code
structure only.
"""

from __future__ import annotations

import argparse
import ast
import builtins
import importlib.util
import json
import logging
import re
import sys
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, Iterator

import griffe  # type: ignore[reportMissingTypeStubs]

import docyard_docstrings as docstrings
import docyard_rst as rst

PARAM_KINDS = {
    "positional_only": "positional-only",
    "positional_or_keyword": "positional",
    "var_positional": "var-positional",
    "keyword_only": "keyword-only",
    "var_keyword": "var-keyword",
}

MODEL_BASES = {
    "pydantic.BaseModel", "pydantic.main.BaseModel",
    "pydantic_settings.BaseSettings", "pydantic_settings.main.BaseSettings",
}
ENUM_BASES = {
    "enum.Enum", "enum.IntEnum", "enum.StrEnum", "enum.Flag", "enum.IntFlag", "enum.ReprEnum",
}
PROTOCOL_BASES = {"typing.Protocol", "typing_extensions.Protocol"}
# Bases that the class signature and subkind already express.
HIDDEN_BASES = {"typing.Generic", "typing.Protocol", "typing_extensions.Protocol", "object"}
TYPE_VAR_FACTORIES = {"TypeVar", "ParamSpec", "TypeVarTuple"}
ANNOTATION_WRAPPERS = {"ClassVar", "Final", "NotRequired", "Required", "ReadOnly"}
ITERATOR_ORIGINS = {
    "Iterator", "Iterable", "Generator", "AsyncIterator", "AsyncIterable", "AsyncGenerator",
}
# Decorators that other item fields already carry.
CARRIED_DECORATORS = {
    "property", "classmethod", "staticmethod", "abstractmethod", "abc.abstractmethod",
    "overload", "typing.overload", "final", "typing.final", "override", "typing.override",
    "deprecated", "warnings.deprecated", "typing_extensions.deprecated",
}
DEPRECATED_DECORATORS = {"deprecated", "warnings.deprecated", "typing_extensions.deprecated"}
STDTYPES = {
    "str", "list", "tuple", "dict", "set", "frozenset", "bytes", "bytearray", "range",
}
HUGE = 1 << 30


def is_dunder(name: str) -> bool:
    return len(name) > 4 and name.startswith("__") and name.endswith("__")


def external_url(path: str) -> str | None:
    """Return the Python documentation URL of a builtin or standard library name."""
    if not path or "[" in path:
        return None
    first = path.split(".", 1)[0]
    if "." not in path:
        obj = getattr(builtins, path, None)
        if obj is None or path in ("None", "True", "False"):
            return None
        if isinstance(obj, type) and issubclass(obj, BaseException):
            return f"https://docs.python.org/3/library/exceptions.html#{path}"
        if path in STDTYPES:
            return f"https://docs.python.org/3/library/stdtypes.html#{path}"
        return f"https://docs.python.org/3/library/functions.html#{path}"
    if first not in sys.stdlib_module_names:
        return None
    parts = path.split(".")
    module = first
    if len(parts) > 2:
        try:
            if importlib.util.find_spec(".".join(parts[:2])) is not None:
                module = ".".join(parts[:2])
        except (ImportError, ValueError, AttributeError):
            pass
    return f"https://docs.python.org/3/library/{module}.html#{path}"


def compact(value: Any) -> Any:
    """Drop empty values from a nested structure, keeping integers (0 included)."""
    if isinstance(value, dict):
        out = {}
        for k, v in value.items():
            if k == "deprecated" and isinstance(v, dict):
                out[k] = compact(v)  # present means deprecated, even with nothing to say
                continue
            v = compact(v)
            if v is None or v == "" or v == [] or v == {} or v is False:
                continue
            out[k] = v
        return out
    if isinstance(value, list):
        return [compact(v) for v in value]
    return value


@dataclass
class Exposure:
    """A name a module makes available: a definition or a re-export."""

    name: str
    member: Any
    target: Any
    key: str
    is_alias: bool
    sort: tuple[int, str]
    index: int


@dataclass
class Node:
    """One documented entry of the tree."""

    key: str
    name: str
    obj: Any
    role: str  # module, class, function, attribute, typealias, constructor, alias
    parent: "Node | None" = None
    kind: str = ""
    subkind: str = ""
    alias_of: "Node | None" = None
    synthesized: bool = False
    inherited: bool = False  # a constructor that a parent class defines
    exposed: Any = None  # the alias object that re-exports the target
    children: list["Node"] = field(default_factory=list)
    sort: tuple[int, str] = (0, "")
    exposures: list[Exposure] = field(default_factory=list)


class Extractor:
    def __init__(self, module: Any, package: str, source_dir: Path, style: str):
        self.root_obj = module
        self.package = package
        self.source_dir = source_dir
        self.style = style
        self.diagnostics: list[dict[str, Any]] = []
        self.by_path: dict[str, Node] = {}
        self.by_name: dict[str, list[Node]] = {}
        self.groups: dict[str, list[Exposure]] = {}
        self.primary_key: dict[str, str] = {}
        self.module_nodes: list[Node] = []
        self.counter = 0
        self.docs: dict[str, docstrings.Doc] = {}
        self._ast: dict[str, dict[tuple[int, str], ast.AST]] = {}
        self.warned_ast: set[str] = set()

    # --- diagnostics and locations -----------------------------------------

    def relpath(self, file: Any) -> str:
        if not file:
            return ""
        p = Path(str(file))
        try:
            return p.relative_to(self.source_dir).as_posix()
        except ValueError:
            return p.as_posix()

    def warn(self, message: str, obj: Any = None, level: str = "warning") -> None:
        d: dict[str, Any] = {"level": level, "message": message}
        file = getattr(obj, "filepath", None) if obj is not None else None
        if isinstance(file, list):
            file = file[0] if file else None
        if file:
            d["file"] = self.relpath(file)
            if getattr(obj, "lineno", None):
                d["line"] = obj.lineno
        self.diagnostics.append(d)

    # --- AST facts ----------------------------------------------------------

    def node_ast(self, obj: Any) -> ast.AST | None:
        """Return the def or class statement of obj, found by file and line."""
        file = getattr(obj, "filepath", None)
        line = getattr(obj, "lineno", None)
        if not file or not line:
            return None
        path = str(file)
        index = self._ast.get(path)
        if index is None:
            index = {}
            try:
                tree = ast.parse(Path(path).read_text(encoding="utf-8"))
            except (OSError, SyntaxError, ValueError):
                tree = None
            if tree is not None:
                for node in ast.walk(tree):
                    if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
                        index[(node.lineno, node.name)] = node
                        if node.decorator_list:
                            index[(node.decorator_list[0].lineno, node.name)] = node
            self._ast[path] = index
        return index.get((line, obj.name))

    @staticmethod
    def has_yield(node: ast.AST) -> bool:
        stack = list(getattr(node, "body", []))
        while stack:
            cur = stack.pop()
            if isinstance(cur, (ast.Yield, ast.YieldFrom)):
                return True
            if isinstance(cur, (ast.FunctionDef, ast.AsyncFunctionDef, ast.Lambda, ast.ClassDef)):
                continue
            stack.extend(ast.iter_child_nodes(cur))
        return False

    def decorators_of(self, obj: Any) -> list[ast.expr]:
        node = self.node_ast(obj)
        return list(getattr(node, "decorator_list", [])) if node is not None else []

    @staticmethod
    def decorator_name(dec: ast.expr) -> str:
        target = dec.func if isinstance(dec, ast.Call) else dec
        return ast.unparse(target)

    # --- griffe helpers -----------------------------------------------------

    @staticmethod
    def final_target(obj: Any) -> Any | None:
        if not getattr(obj, "is_alias", False):
            return obj
        try:
            target = obj.final_target
        except Exception:  # unresolved or cyclic alias
            return None
        return target

    @staticmethod
    def text(expr: Any) -> str:
        return "" if expr is None else str(expr)

    def unwrap(self, expr: Any) -> tuple[str, set[str]]:
        """Strip ClassVar, Final, and similar wrappers off an annotation."""
        flags: set[str] = set()
        while isinstance(expr, griffe.ExprSubscript):
            left = str(expr.left)
            if left.split(".")[-1] not in ANNOTATION_WRAPPERS:
                break
            flags.add(left.split(".")[-1])
            expr = expr.slice
        return self.text(expr), flags

    # --- discovery ----------------------------------------------------------

    def build(self) -> Node:
        root = Node(self.package, self.package, self.root_obj, "module")
        self.collect(root)
        for group in self.groups.values():
            defining = [e for e in group if not e.is_alias]
            chosen = defining[0] if defining else min(group, key=lambda e: (e.key.count("."), e.index))
            for e in group:
                self.primary_key[e.key] = chosen.key
        self.populate(root)
        self.link_aliases()
        return root

    def collect(self, node: Node) -> None:
        """Gather what a module exposes, and recurse into its public submodules."""
        self.module_nodes.append(node)
        mod = node.obj
        for name, member in mod.members.items():
            if name.startswith("_"):
                continue
            if member.is_alias:
                target = self.final_target(member)
                if target is None or target.is_module:
                    continue
                if not (target.canonical_path + ".").startswith(self.package + "."):
                    continue
                if not (member.is_public or self.implicit_export(mod, target)):
                    continue
                sort = (member.alias_lineno or HUGE, name)
            elif member.is_module:
                continue
            else:
                if not member.is_public:
                    continue
                target = member
                sort = (member.lineno or HUGE, name)
            key = f"{node.key}.{name}"
            self.counter += 1
            exp = Exposure(name, member, target, key, member.is_alias, sort, self.counter)
            node.exposures.append(exp)
            self.groups.setdefault(target.canonical_path, []).append(exp)
        node.exposures.sort(key=lambda e: e.sort)
        subs = sorted(
            (m for n, m in mod.members.items() if not m.is_alias and m.is_module and not n.startswith("_")),
            key=lambda m: m.name,
        )
        for sub in subs:
            child = Node(f"{node.key}.{sub.name}", sub.name, sub, "module", parent=node, sort=(HUGE, sub.name))
            node.children.append(child)
            self.collect(child)

    @staticmethod
    def implicit_export(module: Any, target: Any) -> bool:
        """True for a name that a package's __init__ imports from inside the
        package when the module declares no __all__: such an import is how a
        package presents its public names, so it counts as an export."""
        file = getattr(module, "filepath", None)
        if module.exports is not None or file is None or Path(str(file)).name != "__init__.py":
            return False
        return (target.canonical_path + ".").startswith(module.canonical_path + ".")

    def register(self, node: Node) -> None:
        self.by_path[node.key] = node
        if node.role != "constructor":
            self.by_name.setdefault(node.name, []).append(node)
        canonical = getattr(node.obj, "canonical_path", None)
        if canonical and node.role != "alias" and not node.inherited:
            self.by_path.setdefault(canonical, node)

    def populate(self, node: Node) -> None:
        """Build the children of a module node, then of every class below."""
        self.register(node)
        node.kind, node.subkind = self.kind_of(node.obj)
        if node.role == "module":
            for exp in node.exposures:
                child = self.exposure_node(exp, node)
                node.children.append(child)
            node.children.sort(key=lambda n: n.sort)
            for child in node.children:
                if child.role == "module":
                    self.populate(child)
                else:
                    self.populate_member(child)

    def exposure_node(self, exp: Exposure, parent: Node) -> Node:
        target = exp.target
        if self.primary_key[exp.key] != exp.key:
            node = Node(exp.key, exp.name, target, "alias", parent=parent, sort=exp.sort, exposed=exp.member)
            node.kind, node.subkind = self.kind_of(target)
            return node
        role = self.role_of(target)
        return Node(exp.key, exp.name, target, role, parent=parent, sort=exp.sort)

    @staticmethod
    def role_of(obj: Any) -> str:
        if obj.is_class:
            return "class"
        if obj.is_function:
            return "function"
        if obj.is_type_alias:
            return "typealias"
        return "attribute"

    def populate_member(self, node: Node) -> None:
        if node.role == "alias":
            return
        if node.role != "class":
            node.kind, node.subkind = self.kind_of(node.obj)
            self.register(node)
            return
        node.kind, node.subkind = self.kind_of(node.obj)
        self.register(node)
        cls = node.obj
        children: list[Node] = []
        ctor = self.constructor_node(node)
        for name, member in cls.members.items():
            if member.is_alias or name == "__init__" or (ctor is not None and name == ctor.name):
                continue
            if is_dunder(name):
                if not member.is_function:
                    continue
            elif name.startswith("_"):
                continue
            role = self.role_of(member)
            child = Node(f"{node.key}.{name}", name, member, role, parent=node, sort=(member.lineno or HUGE, name))
            child.kind, child.subkind = self.kind_of(member)
            children.append(child)
        if ctor is not None:
            children.append(ctor)
        children.sort(key=lambda n: n.sort)
        node.children = children
        for child in children:
            if child.role == "class":
                self.populate_member(child)
            else:
                self.register(child)

    def link_aliases(self) -> None:
        for mod in self.module_nodes:
            for child in mod.children:
                if child.role == "alias" and child.alias_of is None:
                    primary = self.by_path.get(self.primary_key[child.key])
                    if primary is not None:
                        child.alias_of = primary
                        self.by_path.setdefault(child.key, primary)

    # --- kinds --------------------------------------------------------------

    def base_paths(self, cls: Any) -> list[str]:
        out = []
        for b in cls.bases:
            if isinstance(b, griffe.ExprSubscript):
                b = b.left
            out.append(getattr(b, "canonical_path", None) or str(b))
        return out

    def class_flags(self, cls: Any, _seen: set[str] | None = None) -> set[str]:
        """Return facts about a class that follow from its bases: enum, protocol,
        exception, namedtuple, typeddict."""
        seen = _seen if _seen is not None else set()
        if cls.canonical_path in seen:
            return set()
        seen.add(cls.canonical_path)
        flags: set[str] = set()
        for path in self.base_paths(cls):
            if path in ENUM_BASES:
                flags.add("enum")
            elif path in PROTOCOL_BASES:
                flags.add("protocol")
            elif path in ("typing.NamedTuple",):
                flags.add("namedtuple")
            elif path in ("typing.TypedDict", "typing_extensions.TypedDict"):
                flags.add("typeddict")
            else:
                base = getattr(builtins, path, None)
                if isinstance(base, type) and issubclass(base, BaseException):
                    flags.add("exception")
        try:
            resolved = cls.resolved_bases
        except Exception:
            resolved = []
        for base in resolved:
            # A base may name something other than a class (a function that
            # builds one); it says nothing about this class.
            if getattr(base, "is_class", False):
                flags |= self.class_flags(base, seen) & {"enum", "exception"}
        return flags

    def kind_of(self, obj: Any) -> tuple[str, str]:
        """Return the schema kind and subkind of a griffe object."""
        if obj.is_module:
            file = getattr(obj, "filepath", None)
            return "module", "package" if file is not None and Path(str(file)).name == "__init__.py" else ""
        if obj.is_class:
            flags = self.class_flags(obj)
            if "enum" in flags:
                return "enum", ""
            if "protocol" in flags:
                return "trait", "protocol"
            for dec in self.decorators_of(obj):
                if self.decorator_name(dec).split(".")[-1] == "dataclass":
                    return "class", "dataclass"
            for sub in ("namedtuple", "typeddict", "exception"):
                if sub in flags:
                    return "class", sub
            return "class", ""
        if obj.is_function:
            in_class = obj.parent is not None and obj.parent.is_class
            if is_dunder(obj.name):
                return "method", "special"
            return ("method" if in_class else "function"), ""
        if obj.is_type_alias:
            return "typealias", ""
        # Attribute.
        labels = obj.labels
        if "property" in labels:
            return "property", ""
        value = obj.value
        factory = self.value_factory(value)
        if obj.parent is not None and obj.parent.is_class:
            if "enum" in self.class_flags(obj.parent):
                return "variant", ""
            _, flags = self.unwrap(obj.annotation)
            return ("constant" if "Final" in flags or (obj.name.isupper() and "ClassVar" not in flags) else "field"), ""
        annotation = self.text(obj.annotation)
        if factory is not None:
            return "typealias", "newtype" if factory == "NewType" else "typevar"
        if annotation.split(".")[-1] == "TypeAlias":
            return "typealias", ""
        _, flags = self.unwrap(obj.annotation)
        return ("constant" if "Final" in flags or obj.name.isupper() else "variable"), ""

    @staticmethod
    def value_factory(value: Any) -> str | None:
        """Return TypeVar, ParamSpec, TypeVarTuple, or NewType for such a call."""
        if isinstance(value, griffe.ExprCall):
            name = str(value.function).split(".")[-1]
            if name in TYPE_VAR_FACTORIES or name == "NewType":
                return name
        return None

    # --- constructors -------------------------------------------------------

    def constructor_node(self, cls_node: Node) -> Node | None:
        cls = cls_node.obj
        is_enum = "enum" in self.class_flags(cls)
        init = self.constructor_of(cls)
        # The __new__ of an enum builds its members; no reader calls it.
        if init is not None and init.name == "__new__" and is_enum:
            init = None
        if init is not None:
            synthesized = init.name == "__init__" and not self.declares_init(cls)
            params = [p for p in list(init.parameters)[1:]]
            documented = bool(init.docstring and init.docstring.value.strip())
            if not synthesized and not params and not documented:
                return None
            if synthesized and not params:
                return None
            node = Node(f"{cls_node.key}.{init.name}", init.name, init, "constructor", parent=cls_node,
                        sort=(-1, "") if synthesized else (init.lineno or HUGE, init.name))
            node.kind, node.synthesized = "constructor", synthesized
            return node
        if "namedtuple" in self.class_flags(cls):
            fields = self.namedtuple_fields(cls)
            if fields:
                node = Node(f"{cls_node.key}.__init__", "__init__", cls, "constructor", parent=cls_node, sort=(-1, ""))
                node.kind, node.synthesized = "constructor", True
                return node
        if is_enum or not self.doc_of(cls, cls_node.key).params:
            return None
        return self.unwritten_constructor_node(cls_node)

    def unwritten_constructor_node(self, cls_node: Node) -> Node | None:
        """The constructor of a class that documents parameters without
        spelling one out: the fields of a pydantic model, or a parent's."""
        cls = cls_node.obj
        if self.is_model(cls) and self.model_fields(cls):
            node = Node(f"{cls_node.key}.__init__", "__init__", cls, "constructor", parent=cls_node, sort=(-1, ""))
            node.kind, node.synthesized = "constructor", True
            return node
        for base in self.ancestors(cls):
            init = self.constructor_of(base)
            if init is None:
                continue
            node = Node(f"{cls_node.key}.{init.name}", init.name, init, "constructor", parent=cls_node, sort=(-1, ""))
            node.kind, node.inherited = "constructor", True
            node.synthesized = init.name == "__init__" and not self.declares_init(base)
            return node
        return None

    def base_classes(self, cls: Any) -> Iterator[Any]:
        """The parents of cls that the package defines."""
        for path in self.base_paths(cls):
            try:
                base = cls.modules_collection.get_member(path)
                if base.is_alias:
                    base = base.final_target
                if base.is_class:
                    yield base
            except Exception:  # a base outside the package is not loaded
                continue

    def ancestors(self, cls: Any, _seen: set[str] | None = None) -> Iterator[Any]:
        """Every parent of cls that the package defines, depth first."""
        seen = {cls.canonical_path} if _seen is None else _seen
        for base in self.base_classes(cls):
            if base.canonical_path not in seen:
                seen.add(base.canonical_path)
                yield base
                yield from self.ancestors(base, seen)

    def is_model(self, cls: Any) -> bool:
        return any(path in MODEL_BASES for c in (cls, *self.ancestors(cls)) for path in self.base_paths(c))

    def model_fields(self, cls: Any) -> list[Any]:
        """The fields of a pydantic model, those of its parents first."""
        fields: dict[str, Any] = {}
        for c in reversed([cls, *self.ancestors(cls)]):
            # The class body is read: griffe drops ClassVar from an annotation.
            body = getattr(self.node_ast(c), "body", [])
            for stmt in body:
                if not isinstance(stmt, ast.AnnAssign) or not isinstance(stmt.target, ast.Name):
                    continue
                name = stmt.target.id
                annotation = ast.unparse(stmt.annotation).strip("'\"")
                if name.startswith("_") or name == "model_config" or re.match(r"(\w+\.)*ClassVar\b", annotation):
                    continue
                m = c.members.get(name)
                if m is not None and not m.is_alias and m.is_attribute:
                    fields[name] = m
        return list(fields.values())

    def model_default(self, attr: Any) -> str:
        """The written default of a model field, "" for a required one."""
        value = attr.value
        if value is None:
            return ""
        if isinstance(value, griffe.ExprCall) and str(value.function).split(".")[-1] == "Field":
            for arg in value.arguments:
                if not isinstance(arg, griffe.ExprKeyword):
                    return "" if str(arg) == "..." else str(arg)
                if arg.name == "default_factory":
                    return self.factory_text(arg.value)
                if arg.name == "default":
                    return "" if str(arg.value) == "..." else str(arg.value)
            return ""
        return str(value)

    def forward_params(self, cls: Any, params: list[dict[str, Any]],
                       entries: list[docstrings.Entry]) -> list[Any]:
        """Add the documented parameters that **kwargs passes on to a parent's
        constructor. Returns their expressions, for the type links."""
        at = next((i for i, p in enumerate(params) if p["kind"] == "var-keyword"), None)
        if at is None:
            return []
        wanted = {n.strip() for e in entries for n in e.name.split(",")}
        have = {p["name"] for p in params}
        exprs: list[Any] = []
        for base in self.ancestors(cls):
            fn = self.constructor_of(base)
            if fn is None:
                continue
            for p in self.param_dicts(fn, True):
                if p["name"] not in wanted - have or p["kind"] in ("var-positional", "var-keyword"):
                    continue
                params.insert(at, {**p, "kind": "keyword-only"})
                at += 1
                have.add(p["name"])
                exprs += [x for q in fn.parameters if q.name == p["name"] for x in (q.annotation, q.default)]
        return exprs

    @staticmethod
    def constructor_of(cls: Any) -> Any | None:
        """The function a call of the class passes its arguments to: __init__,
        else __new__, as in a subclass of str or tuple."""
        for name in ("__init__", "__new__"):
            member = cls.members.get(name)
            if member is not None and member.is_function:
                return member
        return None

    def declares_init(self, cls: Any) -> bool:
        """True when the class body defines __init__ itself, as opposed to a
        constructor that griffe or the language generates."""
        node = self.node_ast(cls)
        return node is not None and any(
            isinstance(n, (ast.FunctionDef, ast.AsyncFunctionDef)) and n.name == "__init__" for n in node.body
        )

    def namedtuple_fields(self, cls: Any) -> list[Any]:
        out = []
        for name, m in cls.members.items():
            if m.is_alias or not m.is_attribute or name.startswith("_") or "property" in m.labels:
                continue
            if m.annotation is None:
                continue
            _, flags = self.unwrap(m.annotation)
            if "ClassVar" in flags:
                continue
            out.append(m)
        return sorted(out, key=lambda m: m.lineno or HUGE)

    # --- link resolution ----------------------------------------------------

    def scope_chain(self, scope: Any) -> list[Any]:
        chain = []
        cur = scope
        while cur is not None:
            if getattr(cur, "is_module", False) or getattr(cur, "is_class", False):
                chain.append(cur)
            cur = cur.parent
        return chain

    def member_path(self, scope: Any, parts: list[str]) -> str | None:
        """Follow dotted parts through members and imports; return the canonical path."""
        cur = scope
        for i, part in enumerate(parts):
            member = cur.members.get(part) if hasattr(cur, "members") else None
            if member is None:
                return None
            if member.is_alias:
                rest = parts[i + 1 :]
                target = self.final_target(member)
                if target is None:
                    path = member.target_path
                    return ".".join([path, *rest]) if isinstance(path, str) else None
                member = target
            cur = member
        return cur.canonical_path

    def resolve(self, name: str, mode: str, scope: Any) -> tuple[str, str] | None:
        name = name.strip().lstrip("~.!")
        if not name:
            return None
        node = self.by_path.get(name)
        if node is not None:
            return "key", node.key
        chain = self.scope_chain(scope)
        if mode == "literal":
            modules = [c for c in chain if c.is_module]
            chain = [modules[0], modules[-1]] if modules else []
            if len(chain) == 2 and chain[0] is chain[1]:
                chain = chain[:1]
        parts = name.split(".")
        for s in chain:
            node = self.by_path.get(f"{s.canonical_path}.{name}")
            if node is None:
                path = self.member_path(s, parts)
                if path is not None:
                    node = self.by_path.get(path)
                    if node is None and mode == "role":
                        url = external_url(path)
                        if url:
                            return "url", url
            if node is not None:
                return "key", node.key
        if mode == "role":
            found = [n for n in self.by_name.get(parts[-1], []) if n.key.endswith("." + name)]
            if len(found) == 1:
                return "key", found[0].key
            url = external_url(name)
            if url:
                return "url", url
        return None

    def resolver(self, scope: Any, hide: set[str] | None = None):
        def resolve(name: str, mode: str) -> tuple[str, str] | None:
            if hide and mode == "literal" and name in hide:
                return None
            return self.resolve(name, mode, scope)

        return resolve

    # --- refs ---------------------------------------------------------------

    def collect_refs(self, expr: Any, refs: dict[str, dict[str, str]]) -> None:
        if expr is None or isinstance(expr, str):
            return
        if isinstance(expr, (griffe.ExprName, griffe.ExprAttribute)):
            text = str(expr)
            path = getattr(expr, "canonical_path", None)
            if text not in refs and isinstance(path, str) and "[" not in path:
                node = self.by_path.get(path)
                if node is not None:
                    refs[text] = {"text": text, "id": node.key}
                else:
                    url = external_url(path)
                    if url:
                        refs[text] = {"text": text, "url": url}
            return
        for child in expr.iterate(flat=False):
            self.collect_refs(child, refs)

    # --- docstrings ---------------------------------------------------------

    def doc_of(self, obj: Any, key: str) -> docstrings.Doc:
        doc = self.docs.get(key)
        if doc is None:
            text = obj.docstring.value if getattr(obj, "docstring", None) else ""
            doc = docstrings.parse(text, self.style) if text.strip() else docstrings.Doc()
            self.docs[key] = doc
        return doc

    def prose(self, scope: Any, hide: set[str] | None = None):
        return self.resolver(scope, hide)

    def inline_md(self, text: str, res) -> str:
        return rst.inline(" ".join(text.split()), res)

    def block_md(self, text: str, res) -> str:
        return rst.convert(text, res).markdown if text.strip() else ""

    @staticmethod
    def parameter_names(obj: Any) -> set[str]:
        """Names a literal must not link to: the parameters of a callable, or of
        the constructor of a class."""
        fn = obj
        if getattr(obj, "is_class", False):
            fn = Extractor.constructor_of(obj)
        params = getattr(fn, "parameters", None) if fn is not None and getattr(fn, "is_function", False) else None
        return {p.name for p in params} if params else set()

    def parts(self, obj: Any, key: str, scope: Any, hide: set[str] | None = None) -> dict[str, Any]:
        """Convert the description, examples, and sections of obj's docstring."""
        doc = self.doc_of(obj, key)
        if hide is None:
            hide = self.parameter_names(obj)
        res = self.prose(scope, hide)
        summary_rst, rest = docstrings.split_summary(doc.body)
        conv = rst.convert(rest, res, top=True)
        out: dict[str, Any] = {
            "summary": self.inline_md(summary_rst, res),
            "description": conv.markdown,
            "since": conv.since or "",
            "sections": [],
            "examples": [],
            "see": [],
        }
        sections: list[dict[str, Any]] = out["sections"]
        for kind, md in conv.sections:
            sections.append({"kind": kind, "markdown": md})
        if conv.deprecated:
            since, md, raw = conv.deprecated[0]
            out["deprecated"] = {"since": since, "message": md, "raw": raw}
        for text in doc.notes:
            sections.append({"kind": "notes", "markdown": self.block_md(text, res)})
        for text in doc.warnings:
            sections.append({"kind": "warnings", "markdown": self.block_md(text, res)})
        if doc.warns:
            lines = []
            for w in doc.warns:
                md = self.block_md(w.desc, res).replace("\n", "\n  ")
                lines.append(f"- {rst.code_span(w.type)}" + (f": {md}" if md else ""))
            sections.append({"kind": "other", "title": "Warns", "markdown": "\n".join(lines)})
        for title, text in doc.other:
            sections.append({"kind": "other", "title": title, "markdown": self.block_md(text, res)})
        prose: list[str] = []
        for entry in doc.see_also:
            names: list[str] = []
            complete = True
            for name in entry.names:
                found = res(name, "role")
                if found and found[0] == "key":
                    label = self.see_label(found[1], name)
                    out["see"].append({"text": label, "id": found[1]})
                    names.append(f"[{rst.code_span(label)}](docyard:{found[1]})")
                elif found:
                    out["see"].append({"text": name, "url": found[1]})
                    names.append(f"[{rst.code_span(name)}]({found[1]})")
                else:
                    complete = False
                    names.append(rst.code_span(name))
            # A See entry has no room for a description, and a name that
            # resolves to nothing has no entry at all; both stay as prose.
            if entry.desc or not complete:
                line = "- " + ", ".join(names)
                if entry.desc:
                    line += ": " + self.block_md(entry.desc, res).replace("\n", "\n  ")
                prose.append(line)
        if prose:
            sections.append({"kind": "see-also", "markdown": "\n".join(prose)})
        for text in doc.see_also_text:
            sections.append({"kind": "see-also", "markdown": self.block_md(text, res)})
        leftovers: list[str] = []
        for raw in doc.examples:
            found, rest_text = rst.split_examples(raw, res)
            for caption, code, lang in found:
                ex: dict[str, Any] = {"text": caption, "code": code, "language": lang}
                if "doctest: +SKIP" in code:
                    ex["flags"] = ["ignore"]
                out["examples"].append(ex)
            if rest_text:
                leftovers.append(rest_text)
        if leftovers:
            sections.append({"kind": "other", "title": "Examples", "markdown": "\n\n".join(leftovers)})
        return out

    def see_label(self, key: str, written: str) -> str:
        """Label a See entry by the name below its module: Class.member."""
        node = self.by_path.get(key)
        if node is None:
            return written
        names = [node.name]
        cur = node.parent
        while cur is not None and cur.role != "module":
            names.append(cur.name)
            cur = cur.parent
        return ".".join(reversed(names))

    def entry_md(self, text: str, scope: Any, hide: set[str] | None = None) -> str:
        return self.block_md(text, self.prose(scope, hide))

    # --- item building ------------------------------------------------------

    def source(self, obj: Any, line: int | None = None) -> dict[str, Any] | None:
        file = getattr(obj, "filepath", None)
        if isinstance(file, list):
            file = file[0] if file else None
        if not file:
            return None
        return {"file": self.relpath(file), "line": line or getattr(obj, "lineno", None) or 1}

    def type_param_dicts(self, obj: Any, scope: Any) -> list[dict[str, Any]]:
        out = []
        for tp in getattr(obj, "type_parameters", None) or []:
            kind = {"type-var": "", "type-var-tuple": "typevartuple", "param-spec": "paramspec"}.get(tp.kind.value, "")
            bound = ""
            if tp.bound is not None:
                bound = str(tp.bound)
            elif getattr(tp, "constraints", None):
                bound = "(" + ", ".join(str(c) for c in tp.constraints) + ")"
            out.append({"name": tp.name, "kind": kind, "bound": bound, "default": self.text(tp.default)})
        return out

    @staticmethod
    def type_params_text(params: list[dict[str, Any]]) -> str:
        if not params:
            return ""
        parts = []
        for p in params:
            piece = {"typevartuple": "*", "paramspec": "**"}.get(p.get("kind", ""), "") + p["name"]
            if p.get("bound"):
                piece += f": {p['bound']}"
            if p.get("default"):
                piece += f" = {p['default']}"
            parts.append(piece)
        return "[" + ", ".join(parts) + "]"

    def generic_base_type_params(self, cls: Any) -> list[dict[str, Any]]:
        """List the type variables of Generic[...] and Protocol[...] bases."""
        out: list[dict[str, Any]] = []
        for b in cls.bases:
            if not (isinstance(b, griffe.ExprSubscript) and str(b.left).split(".")[-1] in ("Generic", "Protocol")):
                continue
            names = [str(e) for e in (b.slice.elements if isinstance(b.slice, griffe.ExprTuple) else [b.slice])]
            for name in names:
                tp: dict[str, Any] = {"name": name}
                member = cls.module.members.get(name)
                target = self.final_target(member) if member is not None else None
                if target is not None and target.is_attribute and isinstance(target.value, griffe.ExprCall):
                    call = target.value
                    factory = str(call.function).split(".")[-1]
                    tp["kind"] = {"ParamSpec": "paramspec", "TypeVarTuple": "typevartuple"}.get(factory, "")
                    bound, constraints = "", []
                    for arg in call.arguments[1:]:
                        if isinstance(arg, griffe.ExprKeyword):
                            if arg.name == "bound":
                                bound = str(arg.value)
                        else:
                            constraints.append(str(arg))
                    tp["bound"] = bound or ("(" + ", ".join(constraints) + ")" if constraints else "")
                    if target.docstring and target.docstring.value.strip():
                        first, _ = docstrings.split_summary(docstrings.parse(target.docstring.value, "plain").body)
                        tp["doc"] = self.inline_md(first, self.prose(cls))
                out.append(tp)
        return out

    def param_dicts(self, fn: Any, receiver: bool, defaults: dict[str, str] | None = None,
                    skip: set[str] | None = None) -> list[dict[str, Any]]:
        out = []
        for idx, p in enumerate(fn.parameters):
            if idx == 0 and receiver:
                continue
            if skip and p.name in skip:
                continue
            kind = PARAM_KINDS.get(p.kind.name, "positional")
            variadic = kind in ("var-positional", "var-keyword")
            default = ""
            if not variadic:
                default = (defaults or {}).get(p.name) or (self.text(p.default) if p.default is not None else "")
            out.append({
                "name": p.name,
                "kind": kind,
                "type": self.text(p.annotation),
                "default": default,
                "optional": bool(default),
            })
        return out

    @staticmethod
    def render_params(params: list[dict[str, Any]], receiver: str = "") -> str:
        pieces = [receiver] if receiver else []
        seen_star = False
        prev = ""
        for p in params:
            kind = p["kind"]
            if prev == "positional-only" and kind != "positional-only":
                pieces.append("/")
            if kind == "keyword-only" and not seen_star:
                pieces.append("*")
                seen_star = True
            star = {"var-positional": "*", "var-keyword": "**"}.get(kind, "")
            if kind == "var-positional":
                seen_star = True
            piece = star + p["name"]
            if p.get("type"):
                piece += f": {p['type']}"
            if p.get("default"):
                piece += (" = " if p.get("type") else "=") + p["default"]
            pieces.append(piece)
            prev = kind
        if prev == "positional-only":
            pieces.append("/")
        return ", ".join(pieces)

    def build_signature(self, name: str, params: list[dict[str, Any]], receiver: str, returns: str,
                        is_async: bool, type_params: list[dict[str, Any]]) -> str:
        head = ("async def " if is_async else "def ") + name + self.type_params_text(type_params)
        sig = f"{head}({self.render_params(params, receiver)})"
        if returns:
            sig += f" -> {returns}"
        return sig

    @staticmethod
    def yield_type(annotation: Any) -> str:
        if isinstance(annotation, griffe.ExprSubscript) and str(annotation.left).split(".")[-1] in ITERATOR_ORIGINS:
            sl = annotation.slice
            first = sl.elements[0] if isinstance(sl, griffe.ExprTuple) and sl.elements else sl
            return str(first)
        return ""

    def merge_params(self, params: list[dict[str, Any]], entries: list[docstrings.Entry], scope: Any,
                     owner: Any, label: str, hide: set[str] | None = None) -> None:
        by_name: dict[str, docstrings.Entry] = {}
        for e in entries:
            for nm in (n.strip() for n in e.name.split(",")):
                by_name.setdefault(nm.lstrip("*"), e)
        for p in params:
            e = by_name.pop(p["name"], None)
            if e is None:
                continue
            p["doc"] = self.entry_md(e.desc, scope, hide)
            if not p["type"] and e.type:
                p["type"] = e.type
        for name in by_name:
            self.warn(f'the docstring of {label} documents the parameter "{name}", which the signature does not have; the entry is dropped', owner)

    def raise_dicts(self, entries: list[docstrings.Entry], scope: Any, hide: set[str] | None = None) -> list[dict[str, Any]]:
        out = []
        for e in entries:
            if not e.type:
                continue
            found = self.resolve(e.type, "role", scope)
            item: dict[str, Any] = {"type": e.type, "doc": self.entry_md(e.desc, scope, hide)}
            if found and found[0] == "key":
                item["id"] = found[1]
            out.append(item)
        return out

    def deprecation(self, obj: Any, parts: dict[str, Any], scope: Any) -> dict[str, Any] | None:
        decorator_message = None
        found_decorator = False
        for dec in self.decorators_of(obj):
            if self.decorator_name(dec) in DEPRECATED_DECORATORS:
                found_decorator = True
                if isinstance(dec, ast.Call) and dec.args and isinstance(dec.args[0], ast.Constant) and isinstance(dec.args[0].value, str):
                    decorator_message = dec.args[0].value
        directive = parts.get("deprecated")
        if directive is None and not found_decorator:
            return None
        res = self.prose(scope)
        out: dict[str, Any] = {}
        raw = ""
        if directive is not None:
            out["since"] = directive["since"]
            out["message"] = directive["message"]
            raw = directive["raw"]
        elif decorator_message:
            out["message"] = rst.convert(decorator_message, res).markdown
            raw = decorator_message
        if raw:
            replacement = rst.first_reference(raw, res)
            if replacement is None:
                m = re.match(r"^\s*Use\s+`?([A-Za-z_][\w.]*)(?:\(\))?`?", raw)
                if m:
                    replacement = self.resolve(m.group(1), "role", scope)
            if replacement and replacement[0] == "key" and re.match(r"^\s*Use\b", raw):
                out["replacement"] = replacement[1]
        return out

    def decorator_dicts(self, obj: Any) -> list[dict[str, str]]:
        out = []
        for dec in self.decorators_of(obj):
            name = self.decorator_name(dec)
            if name in CARRIED_DECORATORS or name.endswith((".setter", ".getter", ".deleter")):
                continue
            out.append({"name": name, "text": "@" + ast.unparse(dec)})
        return out

    def common(self, node: Node, item: dict[str, Any]) -> None:
        item["key"] = node.key
        item["name"] = node.name
        if node.parent is not None:
            item["parentKey"] = node.parent.key
        item["order"] = 0
        item["kind"] = node.kind

    # --- per-role builders --------------------------------------------------

    def build_item(self, node: Node) -> dict[str, Any]:
        builder = getattr(self, f"item_{node.role}")
        item = {}
        self.common(node, item)
        if node.subkind:
            item["subkind"] = node.subkind
        builder(node, item)
        return item

    def item_module(self, node: Node, item: dict[str, Any]) -> None:
        obj = node.obj
        parts = self.parts(obj, node.key, obj)
        doc = self.doc_of(obj, node.key)
        self.apply_parts(item, parts, obj, obj)
        children = {c.name: c for c in node.children}
        leftovers = [e for e in doc.attributes if e.name.lstrip("*") not in children]
        self.attribute_section(item, leftovers, obj)
        yields = doc.yields[0] if doc.yields else None
        if yields is not None:
            item["yields"] = {"type": yields.type, "doc": self.entry_md(yields.desc, obj)}
        item["source"] = self.source(obj, 1)
        item["raises"] = self.raise_dicts(doc.raises, obj)

    def apply_parts(self, item: dict[str, Any], parts: dict[str, Any], obj: Any, scope: Any) -> None:
        item["summary"] = parts["summary"]
        item["description"] = parts["description"]
        item["examples"] = parts["examples"]
        item["sections"] = parts["sections"]
        item["see"] = parts["see"]
        if parts["since"]:
            item["since"] = parts["since"]
        dep = self.deprecation(obj, parts, scope)
        if dep is not None:
            item["deprecated"] = dep if dep else {}

    def attribute_section(self, item: dict[str, Any], entries: list[docstrings.Entry], scope: Any) -> None:
        if not entries:
            return
        lines = []
        for e in entries:
            head = rst.code_span(e.name) + (f" ({rst.code_span(e.type)})" if e.type else "")
            md = self.entry_md(e.desc, scope).replace("\n", "\n  ")
            lines.append(f"- {head}" + (f": {md}" if md else ""))
        item.setdefault("sections", []).append({"kind": "attributes", "markdown": "\n".join(lines)})

    def item_function(self, node: Node, item: dict[str, Any]) -> None:
        fn = node.obj
        in_class = fn.parent is not None and fn.parent.is_class
        ast_node = self.node_ast(fn)
        decorators = self.decorators_of(fn)
        names = {self.decorator_name(d) for d in decorators}
        is_async = isinstance(ast_node, ast.AsyncFunctionDef)
        is_static = "staticmethod" in names
        is_class = "classmethod" in names
        receiver = in_class and not is_static
        modifiers: set[str] = set()
        if is_async:
            modifiers.add("async")
        if is_static:
            modifiers.add("static")
        if is_class:
            modifiers.add("classmethod")
        if names & {"abstractmethod", "abc.abstractmethod"}:
            modifiers.add("abstract")
        if names & {"final", "typing.final"}:
            modifiers.add("final")
        if names & {"override", "typing.override"}:
            modifiers.add("override")
        is_generator = ast_node is not None and self.has_yield(ast_node)
        if is_generator:
            modifiers.add("generator")

        doc = self.doc_of(fn, node.key)
        parts = self.parts(fn, node.key, fn)
        self.apply_parts(item, parts, fn, fn)
        params = self.param_dicts(fn, receiver)
        type_params = self.type_param_dicts(fn, fn)
        returns_text = self.text(fn.returns)
        recv_name = ""
        if receiver and len(fn.parameters) > 0:
            recv_name = fn.parameters[0].name
        # The signature shows the source; docstring types only fill the gaps
        # in the parameter list below it.
        item["signature"] = self.build_signature(node.name, params, recv_name, returns_text, is_async, type_params)
        self.merge_params(params, doc.params + doc.other_params, fn, fn, f"`{node.key}`")
        item["params"] = params
        item["typeParams"] = type_params
        item["modifiers"] = sorted(modifiers)
        self.returns_fields(item, fn, doc, is_generator, returns_text, fn)
        item["raises"] = self.raise_dicts(doc.raises, fn)
        item["decorators"] = self.decorator_dicts(fn)
        overloads = list(getattr(fn, "overloads", None) or [])
        if len(overloads) >= 2:
            item["overloads"] = [self.overload_dict(o, node, receiver, is_async) for o in overloads]
        refs: dict[str, dict[str, str]] = {}
        for p in fn.parameters:
            self.collect_refs(p.annotation, refs)
            self.collect_refs(p.default, refs)
        self.collect_refs(fn.returns, refs)
        for o in overloads if len(overloads) >= 2 else []:
            for p in o.parameters:
                self.collect_refs(p.annotation, refs)
                self.collect_refs(p.default, refs)
            self.collect_refs(o.returns, refs)
        self.decorator_refs(fn, refs)
        item["refs"] = list(refs.values())
        item["source"] = self.source(fn)

    def decorator_refs(self, obj: Any, refs: dict[str, dict[str, str]]) -> None:
        for dec in getattr(obj, "decorators", None) or []:
            self.collect_refs(getattr(dec, "value", None), refs)

    def overload_dict(self, fn: Any, node: Node, receiver: bool, is_async: bool) -> dict[str, Any]:
        params = self.param_dicts(fn, receiver)
        type_params = self.type_param_dicts(fn, fn)
        returns_text = self.text(fn.returns)
        recv = fn.parameters[0].name if receiver and len(fn.parameters) else ""
        out: dict[str, Any] = {
            "signature": self.build_signature(node.name, params, recv, returns_text, is_async, type_params),
            "typeParams": type_params,
            "params": params,
        }
        if returns_text and returns_text != "None":
            out["returns"] = {"type": returns_text}
        return out

    def returns_fields(self, item: dict[str, Any], fn: Any, doc: docstrings.Doc, is_generator: bool,
                       returns_text: str, scope: Any) -> None:
        ret = doc.returns[0] if doc.returns else None
        yld = doc.yields[0] if doc.yields else None
        if is_generator or yld is not None:
            ytype = self.yield_type(fn.returns) or (yld.type if yld else "")
            item["yields"] = {"type": ytype, "doc": self.entry_md(yld.desc, scope) if yld else ""}
            if ret is not None and ret.desc:
                item["returns"] = {"type": returns_text or ret.type, "doc": self.entry_md(ret.desc, scope)}
            return
        if len(doc.returns) > 1:
            # A tuple of several values, each documented on its own.
            types = [e.type for e in doc.returns]
            rtype = returns_text or ("tuple[" + ", ".join(types) + "]" if all(types) else "")
            lines = []
            for e in doc.returns:
                head = rst.code_span(e.name) + (f" ({rst.code_span(e.type)})" if e.type else "") if e.name else (
                    rst.code_span(e.type) if e.type else ""
                )
                md = self.entry_md(e.desc, scope).replace("\n", "\n  ")
                lines.append("- " + head + (": " if head and md else "") + md)
            item["returns"] = {"type": rtype, "doc": "\n".join(lines)}
            return
        rtype = returns_text or (ret.type if ret else "")
        if ret is not None and (ret.desc or rtype):
            item["returns"] = {"type": rtype, "doc": self.entry_md(ret.desc, scope)}
        elif rtype and rtype != "None":
            item["returns"] = {"type": rtype}

    def attribute_parts(self, node: Node, attr: Any) -> dict[str, Any] | None:
        """Return the prose of an attribute: its own docstring, else the entry for
        it in the Attributes section of the class or module that holds it."""
        if attr.docstring and attr.docstring.value.strip():
            return self.parts(attr, node.key, attr)
        owner = node.parent
        if owner is None or owner.role not in ("class", "module"):
            return None
        doc = self.doc_of(owner.obj, owner.key)
        # A class documents its stored data under Attributes, or as constructor
        # parameters when each parameter is also a field (dataclasses, named tuples).
        entries = doc.attributes + (doc.params if owner.role == "class" else [])
        entry = next((e for e in entries if e.name.lstrip("*") == attr.name), None)
        if entry is None:
            return None
        res = self.prose(attr)
        summary, rest = docstrings.split_summary(entry.desc)
        return {
            "summary": self.inline_md(summary, res),
            "description": rst.convert(rest, res).markdown,
            "examples": [], "sections": [], "see": [], "since": "",
        }

    def item_attribute(self, node: Node, item: dict[str, Any]) -> None:
        attr = node.obj
        if "property" in attr.labels:
            self.property_item(node, item, attr)
            return
        parent = attr.parent
        in_class = parent is not None and parent.is_class
        parts = self.attribute_parts(node, attr)
        if parts is not None:
            self.apply_parts(item, parts, attr, attr)
        unwrapped, flags = self.unwrap(attr.annotation)
        written = self.text(attr.annotation)
        value = self.text(attr.value)
        modifiers: set[str] = set()
        refs: dict[str, dict[str, str]] = {}
        self.collect_refs(attr.annotation, refs)
        self.collect_refs(attr.value, refs)
        item["source"] = self.source(attr)

        if node.kind == "variant":
            item["signature"] = f"{attr.name} = {value}" if value else attr.name
            item["value"] = value
        elif node.kind == "typealias":
            item["signature"] = f"{attr.name}: {written} = {value}" if written else f"{attr.name} = {value}"
            if self.value_factory(attr.value) is None:
                item["type"] = value
        else:
            type_text = unwrapped
            if in_class:
                owner_flags = self.class_flags(parent)
                if "typeddict" in owner_flags and "NotRequired" in flags:
                    modifiers.add("optional")
                if "namedtuple" in owner_flags or self.is_frozen_dataclass(parent):
                    modifiers.add("readonly")
                default = self.field_default(attr)
                if default is not None:
                    value = default
                if not written:
                    type_text = self.infer_instance_type(attr, parent)
                    if self.value_is_param(attr, parent):
                        value = ""
            if "Final" in flags:
                modifiers.add("final")
            sig = attr.name
            if written:
                sig += f": {written}"
            elif type_text:
                sig += f": {type_text}"
            if value:
                sig += f" = {value}"
            item["signature"] = sig
            item["type"] = type_text
            item["value"] = value
            item["modifiers"] = sorted(modifiers)
        item["refs"] = list(refs.values())

    def property_item(self, node: Node, item: dict[str, Any], attr: Any) -> None:
        setter = getattr(attr, "setter", None)
        parts = self.parts(attr, node.key, attr)
        self.apply_parts(item, parts, attr, attr)
        doc = self.doc_of(attr, node.key)
        if not (attr.docstring and attr.docstring.value.strip()) and setter is not None and setter.docstring:
            parts = self.parts(setter, node.key + "#setter", attr)
            self.apply_parts(item, parts, setter, attr)
            doc = self.doc_of(setter, node.key + "#setter")
        modifiers: set[str] = set()
        if setter is None:
            modifiers.add("readonly")
        if "abstractmethod" in attr.labels:
            modifiers.add("abstract")
        ann = self.text(attr.annotation)
        item["signature"] = f"{attr.name}: {ann}" if ann else attr.name
        item["type"] = ann
        item["modifiers"] = sorted(modifiers)
        item["raises"] = self.raise_dicts(doc.raises, attr)
        item["decorators"] = self.decorator_dicts(attr)
        refs: dict[str, dict[str, str]] = {}
        self.collect_refs(attr.annotation, refs)
        item["refs"] = list(refs.values())
        item["source"] = self.source(attr)

    def item_typealias(self, node: Node, item: dict[str, Any]) -> None:
        alias = node.obj
        parts = self.parts(alias, node.key, alias)
        self.apply_parts(item, parts, alias, alias)
        type_params = self.type_param_dicts(alias, alias)
        value = self.text(alias.value)
        item["signature"] = f"type {alias.name}{self.type_params_text(type_params)} = {value}"
        item["type"] = value
        item["typeParams"] = type_params
        refs: dict[str, dict[str, str]] = {}
        self.collect_refs(alias.value, refs)
        item["refs"] = list(refs.values())
        item["source"] = self.source(alias)

    def item_alias(self, node: Node, item: dict[str, Any]) -> None:
        target = node.alias_of
        item["aliasOf"] = target.key if target is not None else ""
        if target is not None:
            built = self.cache.get(target.key)
            if built is not None:
                for k in ("signature", "summary", "type", "value", "typeParams", "params", "modifiers"):
                    if k in built:
                        item[k] = built[k]
                if "refs" in built:
                    item["refs"] = built["refs"]
                if "subkind" in built:
                    item["subkind"] = built["subkind"]
        exposed = node.exposed
        parent_file = getattr(exposed.parent, "filepath", None) if exposed is not None and exposed.parent is not None else None
        if parent_file is not None:
            item["source"] = {"file": self.relpath(parent_file), "line": exposed.alias_lineno or 1}

    def item_class(self, node: Node, item: dict[str, Any]) -> None:
        cls = node.obj
        doc = self.doc_of(cls, node.key)
        parts = self.parts(cls, node.key, cls)
        self.apply_parts(item, parts, cls, cls)
        names = {self.decorator_name(d) for d in self.decorators_of(cls)}
        modifiers: set[str] = set()
        if names & {"final", "typing.final"}:
            modifiers.add("final")
        if any(c.kind in ("method", "property") and "abstract" in self.abstract_marks(c) for c in node.children):
            modifiers.add("abstract")
        type_params = self.type_param_dicts(cls, cls) or self.generic_base_type_params(cls)
        bases = [b for b in cls.bases]
        shown = [str(b) for b in bases]
        sig = f"class {cls.name}"
        if getattr(cls, "type_parameters", None):
            sig += self.type_params_text(type_params)
        if shown:
            sig += "(" + ", ".join(shown) + ")"
        item["signature"] = sig
        item["typeParams"] = type_params
        item["modifiers"] = sorted(modifiers)
        item["decorators"] = self.decorator_dicts(cls)
        base_dicts = []
        for b in bases:
            expr = b.left if isinstance(b, griffe.ExprSubscript) else b
            path = getattr(expr, "canonical_path", None) or str(expr)
            if path in HIDDEN_BASES:
                continue
            entry: dict[str, Any] = {"text": str(b), "relation": "extends"}
            target = self.by_path.get(path)
            if target is not None:
                entry["id"] = target.key
            base_dicts.append(entry)
        item["bases"] = base_dicts
        refs: dict[str, dict[str, str]] = {}
        for b in bases:
            self.collect_refs(b, refs)
        self.decorator_refs(cls, refs)
        item["refs"] = list(refs.values())
        children = {c.name for c in node.children}
        leftovers = [e for e in doc.attributes if e.name.lstrip("*") not in children]
        self.attribute_section(item, leftovers, cls)
        has_ctor = any(c.role == "constructor" for c in node.children)
        if doc.params and not has_ctor:
            self.warn(f"the docstring of `{node.key}` documents parameters, but the class has no constructor to take them; the entries are dropped", cls)
        item["source"] = self.source(cls)

    def abstract_marks(self, child: Node) -> set[str]:
        obj = child.obj
        marks: set[str] = set()
        if "abstractmethod" in getattr(obj, "labels", set()):
            marks.add("abstract")
        for d in self.decorators_of(obj):
            if self.decorator_name(d) in ("abstractmethod", "abc.abstractmethod"):
                marks.add("abstract")
        return marks

    def is_frozen_dataclass(self, cls: Any) -> bool:
        for dec in self.decorators_of(cls):
            if self.decorator_name(dec).split(".")[-1] == "dataclass" and isinstance(dec, ast.Call):
                for kw in dec.keywords:
                    if kw.arg == "frozen" and isinstance(kw.value, ast.Constant) and kw.value.value is True:
                        return True
        return False

    def field_call(self, attr: Any) -> griffe.ExprCall | None:
        value = attr.value
        if isinstance(value, griffe.ExprCall) and str(value.function).split(".")[-1] == "field":
            return value
        return None

    def field_default(self, attr: Any) -> str | None:
        """Return the written default of a dataclass field, "<factory: X>" for a
        default factory, or None when the value is not a field() call."""
        call = self.field_call(attr)
        if call is None:
            return None
        for arg in call.arguments:
            if isinstance(arg, griffe.ExprKeyword):
                if arg.name == "default_factory":
                    return self.factory_text(arg.value)
                if arg.name == "default":
                    return str(arg.value)
        return ""

    @staticmethod
    def factory_text(expr: Any) -> str:
        if isinstance(expr, griffe.ExprLambda):
            body = expr.body
            if isinstance(body, griffe.ExprCall) and not body.arguments:
                return f"<factory: {body.function}>"
            return "<factory: lambda>"
        return f"<factory: {expr}>"

    def value_is_param(self, attr: Any, cls: Any) -> bool:
        """True for an instance attribute that stores an __init__ parameter as is."""
        if cls is None or not isinstance(attr.value, griffe.ExprName):
            return False
        init = cls.members.get("__init__")
        if init is None or not init.is_function:
            return False
        return any(p.name == attr.value.name for p in init.parameters)

    def infer_instance_type(self, attr: Any, cls: Any) -> str:
        if self.value_is_param(attr, cls):
            init = cls.members["__init__"]
            for p in init.parameters:
                if p.name == attr.value.name and p.annotation is not None:
                    return str(p.annotation)
            return ""
        value = self.text(attr.value)
        if value in ("True", "False"):
            return "bool"
        if re.fullmatch(r"-?\d+", value):
            return "int"
        if re.fullmatch(r"-?\d+\.\d*", value):
            return "float"
        if re.fullmatch(r"""(['"]).*\1""", value):
            return "str"
        return ""

    def item_constructor(self, node: Node, item: dict[str, Any]) -> None:
        cls_node = node.parent
        cls = cls_node.obj
        init = node.obj
        synthesized = node.synthesized
        class_doc = self.doc_of(cls, cls_node.key)
        defaults: dict[str, str] = {}
        fields: list[Any] = []
        forwarded: list[Any] = []
        if init is cls:  # NamedTuple or pydantic model: parameters come from the fields
            model = self.is_model(cls)
            fields = self.model_fields(cls) if model else self.namedtuple_fields(cls)
            params = []
            for f in fields:
                if model:
                    default = self.model_default(f)
                else:
                    default = self.text(f.value) if f.value is not None else ""
                params.append({
                    "name": f.name, "kind": "keyword-only" if model else "positional",
                    "type": self.unwrap(f.annotation)[0] or self.text(f.annotation),
                    "default": default, "optional": bool(default),
                })
            fn_for_refs = None
            scope = cls
            own_doc = docstrings.Doc()
        else:
            fn_for_refs = init
            scope = init if not synthesized else cls
            own_doc = self.doc_of(init, node.key) if init.docstring and init.docstring.value.strip() else docstrings.Doc()
            if synthesized:
                for name in [p.name for p in list(init.parameters)[1:]]:
                    attr = self.find_attribute(cls, name)
                    if attr is not None:
                        d = self.field_default(attr)
                        if d:
                            defaults[name] = d
            params = self.param_dicts(init, True, defaults)
        entries = own_doc.params + own_doc.other_params + class_doc.params + class_doc.other_params
        if init is not cls:
            forwarded = self.forward_params(cls, params, entries)
        recv = init.parameters[0].name if init is not cls and len(init.parameters) else "self"
        name, returns = "__init__", "None"
        if init is not cls and init.name == "__new__":
            name, returns = "__new__", self.text(init.returns)
        item["signature"] = self.build_signature(name, params, recv, returns, False, [])
        self.merge_params(params, entries, scope, cls if synthesized or init is cls else init, f"`{cls_node.key}`")
        for p in params:
            if p.get("doc"):
                continue
            attr = self.find_attribute(cls, p["name"])
            if attr is not None and attr.docstring and attr.docstring.value.strip():
                p["doc"] = self.entry_md(attr.docstring.value, attr)
        if not synthesized and init is not cls:
            parts = self.parts(init, node.key, init)
            self.apply_parts(item, parts, init, init)
        item["raises"] = self.raise_dicts(own_doc.raises + class_doc.raises, scope)
        item["params"] = params
        item["synthesized"] = synthesized
        refs: dict[str, dict[str, str]] = {}
        if fn_for_refs is not None:
            for p in list(fn_for_refs.parameters)[1:]:
                self.collect_refs(p.annotation, refs)
                self.collect_refs(p.default, refs)
        else:
            for f in fields:
                self.collect_refs(f.annotation, refs)
                self.collect_refs(f.value, refs)
        for expr in forwarded:
            self.collect_refs(expr, refs)
        item["refs"] = list(refs.values())
        if synthesized:
            item["source"] = self.source(cls)
        else:
            item["source"] = self.source(init)

    def find_attribute(self, cls: Any, name: str, _seen: set[str] | None = None) -> Any | None:
        seen = _seen if _seen is not None else set()
        if cls.canonical_path in seen:
            return None
        seen.add(cls.canonical_path)
        member = cls.members.get(name)
        if member is not None and not member.is_alias and member.is_attribute:
            return member
        try:
            bases = cls.resolved_bases
        except Exception:
            bases = []
        for base in bases:
            found = self.find_attribute(base, name, seen)
            if found is not None:
                return found
        return None

    # --- version ------------------------------------------------------------

    def package_version(self) -> str:
        member = self.root_obj.members.get("__version__")
        try:
            # An alias to another top-level package, which is not loaded,
            # cannot be read; the project metadata is read instead.
            raw = member.value if member is not None else None
        except griffe.AliasResolutionError:
            raw = None
        if raw is not None:
            try:
                value = ast.literal_eval(str(raw))
            except (ValueError, SyntaxError):
                value = None
            if isinstance(value, str) and value:
                return value
        try:
            import tomllib
        except ImportError:  # Python before 3.11 has no TOML reader
            return ""
        for directory in (self.source_dir, self.source_dir.parent):
            path = directory / "pyproject.toml"
            if not path.is_file():
                continue
            try:
                data = tomllib.loads(path.read_text(encoding="utf-8"))
            except (OSError, ValueError):
                continue
            version = data.get("project", {}).get("version") or data.get("tool", {}).get("poetry", {}).get("version")
            if isinstance(version, str) and version:
                return version
        return ""

    # --- output -------------------------------------------------------------

    def walk(self, node: Node):
        yield node
        for child in node.children:
            yield from self.walk(child)

    def guarded_item(self, node: Node) -> dict[str, Any]:
        """Build an item; when its documentation cannot be processed, keep the
        declaration and report the failure instead of losing the whole API."""
        try:
            return self.build_item(node)
        except Exception as exc:  # a defect in one docstring must not stop the others
            self.warn(f"cannot document `{node.key}` completely ({type(exc).__name__}: {exc}); only its declaration is kept", node.obj, "error")
            item: dict[str, Any] = {}
            self.common(node, item)
            item["signature"] = "" if node.kind in ("module", "namespace") else node.name
            source = self.source(node.exposed or node.obj)
            if source:
                item["source"] = source
            return item

    def items(self, root: Node) -> list[dict[str, Any]]:
        self.cache: dict[str, dict[str, Any]] = {}
        out: list[dict[str, Any]] = []
        nodes = list(self.walk(root))
        # Aliases copy from their targets, so build every real entry first.
        for node in nodes:
            if node.role != "alias":
                self.cache[node.key] = self.guarded_item(node)
        orders: dict[str, int] = {}
        for node in nodes:
            built = self.cache[node.key] if node.role != "alias" else self.guarded_item(node)
            parent = node.parent.key if node.parent else ""
            built["order"] = orders.get(parent, 0)
            orders[parent] = built["order"] + 1
            out.append(compact(built))
        return out


def check_syntax(package_dir: Path, source_dir: Path, diagnostics: list[dict[str, Any]]) -> None:
    """Report every file of the package that cannot be parsed."""
    files = [package_dir] if package_dir.is_file() else sorted(package_dir.rglob("*.py"))
    for path in files:
        rel = path.relative_to(source_dir).as_posix()
        try:
            ast.parse(path.read_text(encoding="utf-8"), filename=str(path))
        except SyntaxError as exc:
            diagnostics.append({
                "level": "error",
                "message": f"cannot parse {rel}: {exc.msg}; the module is left out",
                "file": rel,
                "line": exc.lineno or 1,
            })
        except (OSError, UnicodeDecodeError, ValueError) as exc:
            diagnostics.append({"level": "error", "message": f"cannot read {rel}: {exc}; the module is left out", "file": rel})


class _Collect(logging.Handler):
    def __init__(self) -> None:
        super().__init__(level=logging.WARNING)
        self.records: list[logging.LogRecord] = []

    def emit(self, record: logging.LogRecord) -> None:
        self.records.append(record)


def griffe_version() -> str:
    from importlib.metadata import PackageNotFoundError, version

    try:
        return version("griffe")
    except PackageNotFoundError:
        return ""


def main(argv: list[str] | None = None) -> int:
    p = argparse.ArgumentParser(description="Extract Python API via griffe")
    p.add_argument("--package", required=True, help="Python package name")
    p.add_argument("--src", required=True, type=Path, help="Directory containing the package")
    p.add_argument("--out", required=True, type=Path, help="Output JSON file path")
    p.add_argument("--docstring-style", default="auto", choices=docstrings.STYLES)
    args = p.parse_args(argv)

    source_dir = args.src.resolve()
    package = args.package
    diagnostics: list[dict[str, Any]] = []
    package_path = source_dir / package
    if not package_path.is_dir():
        package_path = source_dir / f"{package}.py"
    if package_path.exists():
        check_syntax(package_path, source_dir, diagnostics)

    handler = _Collect()
    logger = logging.getLogger("griffe")
    logger.addHandler(handler)
    try:
        module = griffe.load(
            package,
            search_paths=[str(source_dir)],
            docstring_parser=None,
            allow_inspection=False,
        )
    except Exception as exc:  # the package itself cannot be loaded
        print(f"extract-python.py: cannot load package {package!r} from {source_dir}: {exc}", file=sys.stderr)
        return 1
    finally:
        logger.removeHandler(handler)
    for record in handler.records:
        diagnostics.append({"level": "error" if record.levelno >= logging.ERROR else "warning", "message": record.getMessage()})

    ext = Extractor(module, package, source_dir, args.docstring_style)
    ext.diagnostics = diagnostics
    root = ext.build()
    items = ext.items(root)
    version = ext.package_version()
    payload = {
        "generator": {"tool": "griffe", "toolVersion": griffe_version()},
        "package": package,
        "version": version,
        "diagnostics": ext.diagnostics,
        "items": items,
    }
    out_path: Path = args.out
    out_path.parent.mkdir(parents=True, exist_ok=True)
    out_path.write_text(json.dumps(payload, ensure_ascii=False, allow_nan=False), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
