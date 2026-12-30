"""Convert reStructuredText docstring markup to the Docyard Markdown subset.

The output follows the markup contract of the docs schema: CommonMark with
GFM tables, no raw HTML, fenced code with a language, and links to other
documented symbols written ``[text](docyard:<key>)``. The keys come from a
caller-supplied resolver; the Go side later turns them into item ids and
demotes links whose key names no item.

The converter handles the constructs docstrings use in practice: inline
literals, roles, interpreted text, hyperlinks, paragraphs, bullet and
enumerated lists, definition lists, literal blocks, doctest blocks, section
titles, and directives. Markdown that docstring authors write directly
(fences, headings, links) passes through unchanged.
"""

from __future__ import annotations

import ast
import re
from dataclasses import dataclass, field
from typing import Callable

# A resolver maps the text of a cross reference and its mode ("role" for an
# explicit role or interpreted text, "literal" for a double-backtick literal)
# to ("key", item key), ("url", external URL), or None.
Resolver = Callable[[str, str], "tuple[str, str] | None"]


@dataclass
class Converted:
    """The result of converting a block of reST."""

    markdown: str = ""
    # Version from a versionadded directive.
    since: str | None = None
    # (version, markdown message, raw message) per deprecated directive.
    deprecated: list[tuple[str, str, str]] = field(default_factory=list)
    # (kind, markdown) for note, warning, and seealso directives found at the
    # top level; the caller files them as sections.
    sections: list[tuple[str, str]] = field(default_factory=list)


_IDENT_PATH = re.compile(r"^[A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*(?:\(\))?$")

_INLINE = re.compile(
    r"(?P<lit>``(?P<litbody>.+?)``)"
    r"|(?P<role>:(?:[A-Za-z]+:)?(?P<rname>[A-Za-z]+):`(?P<rbody>[^`]+)`)"
    r"|(?P<interp>`(?P<ibody>[^`]+)`(?P<isuf>__?)?)"
)

_TITLED_TARGET = re.compile(r"^(?P<text>.*?)\s*<(?P<target>[^<>]+)>$", re.S)

LINK_ROLES = {
    "class", "func", "meth", "attr", "data", "const", "exc", "mod", "obj",
    "method", "function", "type", "var", "cls", "py",
}
CODE_ROLES = {"code", "kbd", "samp", "file", "command", "program", "math", "envvar", "option", "literal"}
PLAIN_ROLES = {"ref", "doc", "term", "abbr", "emphasis", "sub", "sup", "numref", "download", "any"}


def is_title(title: str, line: str) -> bool:
    """Report whether line underlines title as a section title."""
    title, line = title.strip(), line.strip()
    return bool(
        _UNDERLINE.match(line)
        and (len(line) >= len(title) or len(line) >= 4)
        and (title[:1].isalnum() or title.startswith(("`", ":")))
    )


def code_span(text: str) -> str:
    """Return text as a Markdown code span, whatever backticks it holds."""
    text = " ".join(text.split("\n"))
    longest = max((len(run) for run in re.findall(r"`+", text)), default=0)
    fence = "`" * (longest + 1)
    pad = " " if text.startswith("`") or text.endswith("`") else ""
    return f"{fence}{pad}{text}{pad}{fence}"


# Emphasis that closes within its paragraph, else a starred parameter name.
_STARRED = re.compile(
    r"(?<![\w*\\])(?P<mark>\*{1,2})(?=[^\s*])(?P<inner>(?:(?!\n[ \t]*\n).)+?)(?<=[^\s*])(?P=mark)(?![\w*])"
    r"|(?<![\w*\\])(?P<stars>\*{1,2})(?P<name>[A-Za-z_]\w*)(?![\w*])",
    re.S,
)
_DUNDER = re.compile(r"(?<![\w\\])__([A-Za-z0-9]\w*?)__(?!\w)")


def _plain(text: str) -> str:
    """Escape the plain text between inline constructs for Markdown."""
    def starred(m: re.Match[str]) -> str:
        if m.group("mark") is not None:
            return m.group("mark") + _plain(m.group("inner")) + m.group("mark")
        return "\\" + "\\".join(m.group("stars")) + m.group("name")

    text = _STARRED.sub(starred, text)
    return _DUNDER.sub(lambda m: f"\\_\\_{m.group(1)}\\_\\_", text)


def _link(display: str, target: tuple[str, str] | None) -> str:
    span = code_span(display)
    if target is None:
        return span
    kind, value = target
    if kind == "key":
        return f"[{span}](docyard:{value})"
    return f"[{span}]({value})"


def _split_title(body: str) -> tuple[str | None, str]:
    m = _TITLED_TARGET.match(body.strip())
    if m and m.group("text"):
        return m.group("text"), m.group("target").strip()
    return None, body.strip()


def _display_of(target: str, titled: str | None, role: str) -> tuple[str, str]:
    """Return (lookup name, display text) of a role target."""
    name = target
    if name.startswith(("~", "!")):
        marker, name = name[0], name[1:]
        display = name.rsplit(".", 1)[-1] if marker == "~" else name
    else:
        display = name
    if titled is not None:
        display = titled
    elif role in ("func", "meth", "function", "method") and not display.endswith("()"):
        display += "()"
    return name.removesuffix("()"), display


def inline(text: str, resolve: Resolver | None = None) -> str:
    """Convert the inline markup of text to Markdown."""
    # The constructs are set aside while the text is escaped as a whole, so
    # that emphasis around one of them is still seen as emphasis.
    spans: list[str] = []

    def aside(m: re.Match[str]) -> str:
        spans.append(_span(m, resolve))
        return f"\x00{len(spans) - 1}\x00"

    plain = _plain(_INLINE.sub(aside, text))
    return re.sub("\x00(\\d+)\x00", lambda m: spans[int(m.group(1))], plain)


def _span(m: re.Match[str], resolve: Resolver | None) -> str:
    if m.group("lit") is not None:
        body = m.group("litbody")
        target = None
        if resolve and _IDENT_PATH.match(body):
            target = resolve(body.removesuffix("()"), "literal")
        return _link(body, target)

    if m.group("role") is not None:
        role = m.group("rname").lower()
        body = m.group("rbody")
        titled, target = _split_title(body)
        if role in LINK_ROLES:
            name, display = _display_of(target, titled, role)
            if titled is None:
                # A leading dot says where to look; it is not part of the name.
                display = display.lstrip(".")
            found = None
            if resolve and not target.startswith("!"):
                found = resolve(name, "role")
            return _link(display, found)
        if role in CODE_ROLES:
            return code_span(body)
        if role == "strong":
            return f"**{body}**"
        if role in ("pep", "rfc"):
            return f"{role.upper()} {body}"
        if role in PLAIN_ROLES:
            return _plain(titled if titled is not None else target)
        return code_span(body)

    body = m.group("ibody")
    suffix = m.group("isuf")
    titled, target = _split_title(body)
    if suffix:
        if titled is not None and re.match(r"^[a-z][a-z0-9+.-]*://", target):
            return f"[{_plain(titled)}]({target})"
        return _plain(titled if titled is not None else target)
    name, display = _display_of(target, titled, "obj")
    found = None
    if resolve and _IDENT_PATH.match(name):
        found = resolve(name, "role")
    return _link(display, found)


# --- block structure -------------------------------------------------------

_BULLET = re.compile(r"^([-*+•])\s+(.*)$")
_ENUM = re.compile(r"^(\d+|#)([.)])\s+(.*)$")
_DIRECTIVE = re.compile(r"^\.\.\s+([A-Za-z][\w:+-]*)::(?:\s+(.*))?$")
_FOOTNOTE = re.compile(r"^\.\.\s+\[([^\]]+)\]\s*(.*)$")
_FENCE = re.compile(r"^(`{3,}|~{3,})\s*(\S*)\s*$")
_UNDERLINE = re.compile(r"^([=\-~^\"'`#*+_.:])\1{2,}\s*$")
_OPTION = re.compile(r"^:[\w-]+:(\s|$)")
_SIMPLE_BORDER = re.compile(r"^=+(?: +=+)+\s*$")
_GRID_BORDER = re.compile(r"^\+(?:-+\+)+\s*$")
_GRID_RULE = re.compile(r"^\+(?:(?:-+|=+)\+)+$")


def is_table(line: str) -> bool:
    """Report whether line is the top border of a reST table."""
    return bool(_SIMPLE_BORDER.match(line) or _GRID_BORDER.match(line))


def _split_row(line: str, starts: list[int]) -> list[str]:
    """Split a row of a simple table at the columns of its top border."""
    cells: list[str] = []
    pos = 0
    for start in starts[1:]:
        cut = max(start, pos)
        if line[cut - 1 : cut].strip():
            # The text runs over the margin, so the cell ends at the next gap.
            gap = line.find("  ", cut)
            cut = len(line) if gap < 0 else gap
        cells.append(line[pos:cut].strip())
        pos = cut
    cells.append(line[pos:].strip())
    return cells


def _merge(row: list[str], more: list[str]) -> list[str]:
    return [" ".join(filter(None, pair)) for pair in zip(row, more)]


def _simple_table(lines: list[str], i: int) -> tuple[_Node, int] | None:
    """Parse the simple table whose top border is lines[i], if it ends."""
    starts = [m.start() for m in re.finditer("=+", lines[i])]
    rows: list[list[str]] = []
    header = 0
    for j in range(i + 1, len(lines)):
        line = lines[j].rstrip()
        if _SIMPLE_BORDER.match(line):
            if j + 1 == len(lines) or not lines[j + 1].strip():
                return _Node("table", rows=rows, level=header), j + 1
            header = len(rows)
        # A line of dashes underlines a heading that spans columns.
        elif line.strip("- "):
            cells = _split_row(line, starts)
            if cells[0] or not rows:
                rows.append(cells)
            else:
                rows[-1] = _merge(rows[-1], cells)
    return None


def _grid_table(lines: list[str], i: int) -> tuple[_Node, int]:
    """Parse the grid table whose top border is lines[i].

    A table with merged cells has no Markdown form, so it keeps its layout
    as preformatted text.
    """
    j = i
    while j < len(lines) and lines[j].startswith(("+", "|")):
        j += 1
    block = [ln.rstrip() for ln in lines[i:j]]
    edges = [m.start() for m in re.finditer(r"\+", block[0])]
    rows: list[list[str]] = []
    header = 0
    row: list[str] | None = None
    for line in block[1:]:
        ruled = bool(_GRID_RULE.match(line))
        marks = "+" if ruled else "|"
        if len(line) != edges[-1] + 1 or any(line[e] != marks for e in edges) or (ruled and [m.start() for m in re.finditer(r"\+", line)] != edges):
            return _Node("literal", lines=block), j
        if not ruled:
            cells = [line[a + 1 : b].strip() for a, b in zip(edges, edges[1:])]
            row = cells if row is None else _merge(row, cells)
        elif row is not None:
            rows.append(row)
            row = None
            if "=" in line:
                header = len(rows)
    if row is not None or not rows:
        return _Node("literal", lines=block), j
    return _Node("table", rows=rows, level=header), j

ADMONITIONS = {
    "note": "Note", "warning": "Warning", "tip": "Tip", "hint": "Hint",
    "important": "Important", "caution": "Caution", "danger": "Danger",
    "attention": "Attention", "error": "Error", "todo": "Todo",
}
CODE_DIRECTIVES = {"code-block", "code", "sourcecode", "testcode"}
DROPPED_DIRECTIVES = {
    "toctree", "image", "figure", "literalinclude", "testsetup", "testcleanup",
    "testoutput", "autoclass", "autofunction", "automodule", "automethod",
    "autoattribute", "autodata", "currentmodule", "module", "highlight",
    "index", "contents", "include", "only", "raw", "sectionauthor", "moduleauthor",
}


def _indent(line: str) -> int:
    return len(line) - len(line.lstrip(" "))


def _dedent(lines: list[str]) -> list[str]:
    body = [ln for ln in lines if ln.strip()]
    if not body:
        return [""] * len(lines)
    width = min(_indent(ln) for ln in body)
    return [ln[width:] if ln.strip() else "" for ln in lines]


def _trim_blank(lines: list[str]) -> list[str]:
    start, end = 0, len(lines)
    while start < end and not lines[start].strip():
        start += 1
    while end > start and not lines[end - 1].strip():
        end -= 1
    return lines[start:end]


@dataclass
class _Node:
    kind: str
    text: str = ""
    lines: list[str] = field(default_factory=list)
    lang: str = ""
    ordered: bool = False
    items: list[list["_Node"]] = field(default_factory=list)
    terms: list[tuple[str, list["_Node"]]] = field(default_factory=list)
    name: str = ""
    arg: str = ""
    level: int = 0
    rows: list[list[str]] = field(default_factory=list)


def _collect_indented(lines: list[str], start: int) -> tuple[list[str], int]:
    """Collect the lines from start that are blank or indented (a block body)."""
    end = start
    last = start
    while end < len(lines):
        ln = lines[end]
        if ln.strip() and _indent(ln) == 0:
            break
        if ln.strip():
            last = end + 1
        end += 1
    return lines[start:last], last


def _parse(lines: list[str]) -> list[_Node]:
    nodes: list[_Node] = []
    underline_styles: list[str] = []
    i = 0
    n = len(lines)
    while i < n:
        line = lines[i]
        if not line.strip():
            i += 1
            continue
        if _indent(line) > 0:
            block, i = _collect_indented(lines, i)
            nodes.append(_Node("quote", lines=_dedent(block)))
            continue

        m = _FENCE.match(line)
        if m:
            fence = m.group(1)
            j = i + 1
            while j < n and not (lines[j].startswith(fence[0] * len(fence)) and not lines[j].strip(fence[0])):
                j += 1
            nodes.append(_Node("fence", lines=lines[i : min(j + 1, n)]))
            i = j + 1
            continue

        m = _DIRECTIVE.match(line)
        if m:
            j = i + 1
            body, j = _collect_indented(lines, j)
            nodes.append(_Node("directive", name=m.group(1).lower().removeprefix("py:"), arg=(m.group(2) or "").strip(), lines=body))
            i = j
            continue
        m = _FOOTNOTE.match(line)
        if m:
            body, j = _collect_indented(lines, i + 1)
            text = " ".join(filter(None, [m.group(2).strip(), *[ln.strip() for ln in body if ln.strip()]]))
            nodes.append(_Node("p", text=f"[{m.group(1)}] {text}"))
            i = j
            continue
        if line.startswith("..") and (len(line) == 2 or line[2] == " "):
            _, i = _collect_indented(lines, i + 1)
            continue

        if line.startswith(">>>"):
            j = i
            while j < n and lines[j].strip():
                j += 1
            nodes.append(_Node("doctest", lines=lines[i:j]))
            i = j
            continue

        bullet = _BULLET.match(line)
        enum = None if bullet else _ENUM.match(line)
        if bullet or enum:
            i = _parse_list(lines, i, bullet is None, nodes)
            continue

        if _SIMPLE_BORDER.match(line) and (table := _simple_table(lines, i)):
            node, i = table
            nodes.append(node)
            continue
        if _GRID_BORDER.match(line):
            node, i = _grid_table(lines, i)
            nodes.append(node)
            continue

        if i + 1 < n and is_title(line, lines[i + 1]):
            style = lines[i + 1].strip()[0]
            if style not in underline_styles:
                underline_styles.append(style)
            nodes.append(_Node("heading", text=line.strip(), level=underline_styles.index(style)))
            i += 2
            continue

        if i + 1 < n and lines[i + 1].strip() and _indent(lines[i + 1]) > 0 and not line.rstrip().endswith("::"):
            i = _parse_definitions(lines, i, nodes)
            continue

        j = i
        while j < n and lines[j].strip() and not _FENCE.match(lines[j]):
            j += 1
        para = [ln.strip() for ln in lines[i:j]]
        i = j
        text = "\n".join(para)
        if text.endswith("::"):
            k = i
            while k < n and not lines[k].strip():
                k += 1
            body, end = _collect_indented(lines, k) if k < n and _indent(lines[k]) > 0 else ([], i)
            text = text[:-2].rstrip()
            if text:
                text += ":" if not text.endswith(":") else ""
                nodes.append(_Node("p", text=text))
            if body:
                nodes.append(_Node("literal", lines=_dedent(_trim_blank(body))))
                i = end
            continue
        nodes.append(_Node("p", text=text))
    return nodes


def _parse_list(lines: list[str], i: int, ordered: bool, nodes: list[_Node]) -> int:
    items: list[list[_Node]] = []
    n = len(lines)
    marker = _ENUM if ordered else _BULLET
    while i < n:
        m = marker.match(lines[i])
        if not m:
            break
        first = m.group(3) if ordered else m.group(2)
        j = i + 1
        rest: list[str] = []
        blank_pending = 0
        while j < n:
            ln = lines[j]
            if not ln.strip():
                blank_pending += 1
                j += 1
                continue
            if _indent(ln) > 0:
                rest.extend([""] * blank_pending)
                blank_pending = 0
                rest.append(ln)
                j += 1
                continue
            if blank_pending == 0 and not marker.match(ln) and not _DIRECTIVE.match(ln):
                rest.append("  " + ln)
                j += 1
                continue
            break
        body = [first] + _dedent(rest) if rest else [first]
        items.append(_parse(body))
        i = j
        while i < n and not lines[i].strip():
            i += 1
        if i >= n or not marker.match(lines[i]):
            break
    nodes.append(_Node("list", ordered=ordered, items=items))
    return i


def _parse_definitions(lines: list[str], i: int, nodes: list[_Node]) -> int:
    n = len(lines)
    terms: list[tuple[str, list[_Node]]] = []
    while i + 1 < n and lines[i].strip() and _indent(lines[i]) == 0 and lines[i + 1].strip() and _indent(lines[i + 1]) > 0:
        term = lines[i].strip()
        body, j = _collect_indented(lines, i + 1)
        terms.append((term, _parse(_dedent(body))))
        i = j
    nodes.append(_Node("definitions", terms=terms))
    return i


# --- rendering -------------------------------------------------------------


def _fence(code: str, lang: str) -> str:
    longest = max((len(run) for run in re.findall(r"`{3,}", code)), default=2)
    bar = "`" * (longest + 1)
    return f"{bar}{lang}\n{code}\n{bar}"


def _literal_language(code: str) -> str:
    if code.lstrip().startswith(">>>"):
        return "pycon"
    try:
        ast.parse(code)
    except (SyntaxError, ValueError):
        return "text"
    return "python"


class _Renderer:
    def __init__(self, resolve: Resolver | None, top: bool):
        self.resolve = resolve
        self.out = Converted()
        self.top = top

    def blocks(self, nodes: list[_Node], top: bool) -> list[str]:
        out: list[str] = []
        for node in nodes:
            text = self.node(node, top)
            if text:
                out.append(text)
        return out

    def node(self, node: _Node, top: bool) -> str:
        k = node.kind
        if k == "p":
            return inline(node.text, self.resolve)
        if k == "heading":
            return "#" * min(4 + node.level, 6) + " " + inline(node.text, self.resolve)
        if k == "fence":
            return "\n".join(node.lines)
        if k == "doctest":
            return _fence("\n".join(node.lines), "pycon")
        if k == "literal":
            code = "\n".join(node.lines)
            return _fence(code, _literal_language(code))
        if k == "quote":
            inner = "\n\n".join(self.blocks(_parse(node.lines), False))
            return "\n".join(("> " + ln) if ln else ">" for ln in inner.split("\n"))
        if k == "table":
            return self.table(node)
        if k == "list":
            return self.list(node)
        if k == "definitions":
            return "\n".join(self.definition(term, body) for term, body in node.terms)
        if k == "directive":
            return self.directive(node, top)
        return ""

    def table(self, node: _Node) -> str:
        if not node.rows:
            return ""

        def row(cells: list[str]) -> str:
            return "| " + " | ".join(cells) + " |"

        def convert(cells: list[str]) -> list[str]:
            return [inline(c, self.resolve).replace("|", "\\|") for c in cells]

        columns = len(node.rows[0])
        # Markdown has exactly one heading row, which may be empty.
        head = [""] * columns
        for cells in node.rows[: node.level]:
            head = _merge(head, cells)
        body = [row(convert(cells)) for cells in node.rows[node.level :]]
        return "\n".join([row(convert(head)), row(["---"] * columns), *body])

    def list(self, node: _Node) -> str:
        rendered: list[str] = []
        for number, item in enumerate(node.items, 1):
            text = "\n\n".join(self.blocks(item, False))
            lines = text.split("\n")
            marker = f"{number}. " if node.ordered else "- "
            pad = " " * len(marker)
            rendered.append(marker + lines[0] + "".join("\n" + (pad + ln if ln else "") for ln in lines[1:]))
        return "\n".join(rendered)

    def definition(self, term: str, body: list[_Node]) -> str:
        label = inline(term, self.resolve)
        if not label.startswith("`") and not label.startswith("["):
            label = f"**{label}**"
        parts = self.blocks(body, False)
        if len(parts) == 1 and "\n\n" not in parts[0] and not parts[0].startswith(("- ", "1. ", "```", ">")):
            return f"- {label}: {parts[0]}".replace("\n", "\n  ")
        text = f"- {label}"
        for part in parts:
            text += "\n\n" + "\n".join(("  " + ln) if ln else "" for ln in part.split("\n"))
        return text

    def body_markdown(self, text_lines: list[str]) -> str:
        return "\n\n".join(self.blocks(_parse(_trim_blank(_dedent(text_lines))), False))

    def directive(self, node: _Node, top: bool) -> str:
        name = node.name
        body = [ln for ln in node.lines]
        while body and _OPTION.match(body[0].strip()):
            body.pop(0)
        lines = _trim_blank(_dedent(body))
        arg = node.arg
        if name in ADMONITIONS or name == "admonition" or name == "seealso":
            content = ([arg] if arg and name != "admonition" else []) + lines
            md = self.body_markdown(content)
            if top and name == "note":
                self.out.sections.append(("notes", md))
                return ""
            if top and name == "warning":
                self.out.sections.append(("warnings", md))
                return ""
            if top and name == "seealso":
                self.out.sections.append(("see-also", md))
                return ""
            label = "See also" if name == "seealso" else (arg if name == "admonition" and arg else ADMONITIONS.get(name, "Note"))
            md_lines = md.split("\n")
            quoted = [f"> **{label}:** {md_lines[0]}" if md_lines[0] else f"> **{label}**"]
            quoted += [("> " + ln) if ln else ">" for ln in md_lines[1:]]
            return "\n".join(quoted)
        if name == "deprecated":
            parts = arg.split(None, 1)
            content = ([parts[1]] if len(parts) > 1 else []) + lines
            self.out.deprecated.append((parts[0] if parts else "", self.body_markdown(content), "\n".join(content)))
            return ""
        if name == "versionadded":
            version = arg.split(None, 1)[0] if arg else ""
            if self.out.since is None:
                self.out.since = version
            return ""
        if name in ("versionchanged", "versionremoved"):
            parts = arg.split(None, 1)
            version = parts[0] if parts else ""
            content = ([parts[1]] if len(parts) > 1 else []) + lines
            what = "Changed in" if name == "versionchanged" else "Removed in"
            text = self.body_markdown(content)
            return f"*{what} {version}*" + (f": {text}" if text else ".")
        if name in CODE_DIRECTIVES:
            lang = {"python3": "python", "py": "python", "default": "python"}.get(arg.lower(), arg.lower()) or "text"
            return _fence("\n".join(lines), lang)
        if name == "doctest":
            return _fence("\n".join(lines), "pycon")
        if name == "rubric":
            return "#### " + inline(arg, self.resolve)
        if name in DROPPED_DIRECTIVES:
            return ""
        text = self.body_markdown(([arg] if arg else []) + lines)
        return text


def convert(text: str, resolve: Resolver | None = None, *, top: bool = False) -> Converted:
    """Convert a block of reST to Markdown.

    With top set, note, warning, and seealso directives are returned as
    sections instead of being rendered in place.
    """
    text = text.expandtabs(4).replace("\r\n", "\n")
    renderer = _Renderer(resolve, top)
    nodes = _parse(_trim_blank(text.split("\n")))
    renderer.out.markdown = "\n\n".join(renderer.blocks(nodes, top))
    return renderer.out


def first_reference(text: str, resolve: Resolver | None) -> tuple[str, str] | None:
    """Return the first role or literal target in text that the resolver knows."""
    if resolve is None:
        return None
    for m in _INLINE.finditer(text):
        if m.group("role") is not None and m.group("rname").lower() in LINK_ROLES:
            _, target = _split_title(m.group("rbody"))
            name, _ = _display_of(target, None, m.group("rname"))
            found = resolve(name, "role")
        elif m.group("lit") is not None and _IDENT_PATH.match(m.group("litbody")):
            found = resolve(m.group("litbody").removesuffix("()"), "role")
        else:
            continue
        if found and found[0] == "key":
            return found
    return None


def split_examples(text: str, resolve: Resolver | None) -> tuple[list[tuple[str, str, str]], str]:
    """Split the body of an examples section into (caption, code, language).

    Prose before a code block becomes its caption (Markdown). Consecutive code
    blocks of one language without prose between them form one example. Prose
    after the last block is returned as the second value.
    """
    text = text.expandtabs(4).replace("\r\n", "\n")
    renderer = _Renderer(resolve, False)
    nodes = _parse(_trim_blank(text.split("\n")))
    found: list[list[str]] = []
    caption: list[str] = []
    for node in nodes:
        code: tuple[str, str] | None = None
        if node.kind == "doctest":
            code = ("\n".join(node.lines), "pycon")
        elif node.kind == "literal":
            body = "\n".join(node.lines)
            code = (body, _literal_language(body))
        elif node.kind == "directive" and (node.name in CODE_DIRECTIVES or node.name == "doctest"):
            body_lines = list(node.lines)
            while body_lines and _OPTION.match(body_lines[0].strip()):
                body_lines.pop(0)
            lang = "pycon" if node.name == "doctest" else {"python3": "python", "py": "python"}.get(node.arg.lower(), node.arg.lower()) or "text"
            code = ("\n".join(_trim_blank(_dedent(body_lines))), lang)
        elif node.kind == "fence":
            m = _FENCE.match(node.lines[0])
            inner = node.lines[1:-1] if len(node.lines) > 1 and _FENCE.match(node.lines[-1]) else node.lines[1:]
            code = ("\n".join(inner), (m.group(2) if m else "") or "text")
        if code is None:
            rendered = renderer.node(node, False)
            if rendered:
                caption.append(rendered)
            continue
        if found and not caption and found[-1][2] == code[1]:
            found[-1][1] += "\n\n" + code[0]
        else:
            found.append(["\n\n".join(caption), code[0], code[1]])
            caption = []
    if not found and caption:
        raw = _trim_blank(text.split("\n"))
        body = "\n".join(raw)
        try:
            ast.parse(body)
        except (SyntaxError, ValueError):
            pass
        else:
            return [("", body, "python")], ""
    return [(c, code, lang) for c, code, lang in found], "\n\n".join(caption)
