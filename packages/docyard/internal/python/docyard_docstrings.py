"""Split a docstring into its description and structured sections.

Google, NumPy, and reStructuredText (Sphinx) field-list docstrings are
recognized, each docstring on its own when the style is "auto". The result is
style independent: entries keep their reST text, and the caller converts it
to Markdown. Nothing here depends on griffe.
"""

from __future__ import annotations

import re
from dataclasses import dataclass, field

import docyard_rst as rst

STYLES = ("auto", "google", "numpy", "sphinx")


@dataclass
class Entry:
    """One parameter, attribute, return, yield, raise, or warn entry."""

    name: str = ""
    type: str = ""
    desc: str = ""


@dataclass
class SeeAlso:
    names: list[str]
    desc: str = ""


@dataclass
class Doc:
    style: str = "plain"
    # The prose outside every section, reST.
    body: str = ""
    params: list[Entry] = field(default_factory=list)
    other_params: list[Entry] = field(default_factory=list)
    attributes: list[Entry] = field(default_factory=list)
    returns: list[Entry] = field(default_factory=list)
    yields: list[Entry] = field(default_factory=list)
    raises: list[Entry] = field(default_factory=list)
    warns: list[Entry] = field(default_factory=list)
    examples: list[str] = field(default_factory=list)
    notes: list[str] = field(default_factory=list)
    warnings: list[str] = field(default_factory=list)
    see_also: list[SeeAlso] = field(default_factory=list)
    see_also_text: list[str] = field(default_factory=list)
    other: list[tuple[str, str]] = field(default_factory=list)


# Section names shared by the Google and NumPy conventions, by lower-case
# header, mapped to the field of Doc that receives them.
_SECTIONS = {
    "args": "params", "arguments": "params", "parameters": "params",
    "params": "params", "keyword args": "params", "keyword arguments": "params",
    "other parameters": "other_params", "other args": "other_params",
    "attributes": "attributes", "attribute": "attributes",
    "returns": "returns", "return": "returns",
    "yields": "yields", "yield": "yields", "receives": "yields",
    "raises": "raises", "raise": "raises", "except": "raises",
    "exceptions": "raises",
    "warns": "warns", "warn": "warns",
    "example": "examples", "examples": "examples",
    "note": "notes", "notes": "notes",
    "warning": "warnings", "warnings": "warnings",
    "see also": "see_also",
    "methods": "skip", "functions": "skip", "classes": "skip", "modules": "skip",
}
# Headers that only Google style uses as admonition-like sections.
_GOOGLE_OTHER = {
    "references": "References", "reference": "References", "todo": "Todo",
    "tip": "Tip", "hint": "Hint", "important": "Important", "caution": "Caution",
    "danger": "Danger", "attention": "Attention", "error": "Error",
}
_NUMPY_OTHER = {"references": "References", "reference": "References"}

_GOOGLE_HEADER = re.compile(r"^([A-Za-z][A-Za-z ]*?):\s*$")
_NUMPY_UNDERLINE = re.compile(r"^-{3,}\s*$")
_SPHINX_FIELD = re.compile(
    r"^:(?P<name>[A-Za-z]+)(?P<arg>(?:\s+[^:]*?)?):(?:\s+(?P<body>.*)|\s*)$"
)
_ROLE_START = re.compile(r":(?:[A-Za-z]+:)?[A-Za-z]+:`")
_SPHINX_NAMES = {
    "param", "parameter", "arg", "argument", "key", "keyword", "type", "return",
    "returns", "rtype", "raises", "raise", "except", "exception", "var", "ivar",
    "cvar", "vartype", "yield", "yields", "ytype",
}


def _indent(line: str) -> int:
    return len(line) - len(line.lstrip(" "))


def _dedent(lines: list[str]) -> list[str]:
    body = [ln for ln in lines if ln.strip()]
    if not body:
        return [""] * len(lines)
    width = min(_indent(ln) for ln in body)
    return [ln[width:] if ln.strip() else "" for ln in lines]


def _trim(lines: list[str]) -> list[str]:
    start, end = 0, len(lines)
    while start < end and not lines[start].strip():
        start += 1
    while end > start and not lines[end - 1].strip():
        end -= 1
    return lines[start:end]


def _text(lines: list[str]) -> str:
    return "\n".join(_trim(_dedent(lines)))


def detect_style(text: str) -> str:
    """Return "numpy", "sphinx", "google", or "plain" for one docstring."""
    lines = text.expandtabs(4).split("\n")
    for i, line in enumerate(lines[:-1]):
        if _NUMPY_UNDERLINE.match(lines[i + 1]) and line.strip().lower() in _SECTIONS | _NUMPY_OTHER:
            return "numpy"
    for line in lines:
        m = _SPHINX_FIELD.match(line.strip()) if not line.startswith(" ") else None
        if m and m.group("name").lower() in _SPHINX_NAMES:
            return "sphinx"
    for i, line in enumerate(lines[:-1]):
        m = _GOOGLE_HEADER.match(line)
        if not m or _indent(line) != 0:
            continue
        key = m.group(1).strip().lower()
        if key in _SECTIONS or key in _GOOGLE_OTHER:
            nxt = next((ln for ln in lines[i + 1 :] if ln.strip()), "")
            if _indent(nxt) > 0:
                return "google"
    return "plain"


def parse(text: str, style: str = "auto") -> Doc:
    """Parse one docstring (already dedented) in the given style."""
    text = text.expandtabs(4).replace("\r\n", "\n").strip("\n")
    if style == "auto":
        style = detect_style(text)
    lines = text.split("\n")
    if style == "numpy":
        return _parse_numpy(lines)
    if style == "google":
        return _parse_google(lines)
    if style == "sphinx":
        return _parse_sphinx(lines)
    return Doc(style="plain", body=_text(lines))


def _file(doc: Doc, key: str, title: str, lines: list[str], style: str) -> None:
    """Store the content of one section in the field of doc it belongs to."""
    if key == "skip":
        return
    if key == "other":
        text = _text(lines)
        if text:
            doc.other.append((title, text))
        return
    if key in ("params", "other_params", "attributes"):
        entries = _entries(lines, style)
        getattr(doc, key).extend(entries)
    elif key in ("returns", "yields"):
        getattr(doc, key).extend(_returns(lines, style))
    elif key in ("raises", "warns"):
        getattr(doc, key).extend(_raises(lines, style))
    elif key == "examples":
        doc.examples.append("\n".join(_trim(_dedent(lines))))
    elif key == "notes":
        doc.notes.append(_text(lines))
    elif key == "warnings":
        doc.warnings.append(_text(lines))
    elif key == "see_also":
        if style == "numpy":
            doc.see_also.extend(_see_also(lines))
        else:
            doc.see_also_text.append(_text(lines))


# --- entries ---------------------------------------------------------------

_GOOGLE_ENTRY = re.compile(
    r"^(?P<name>\*{0,2}[A-Za-z_][\w.]*)(?:\s*\((?P<type>.+?)\))?\s*:(?:\s+(?P<desc>.*))?$"
)
_NUMPY_ENTRY = re.compile(r"^(\*{0,2}[^\s:]+(?:,\s*\*{0,2}[^\s:]+)*)\s*:\s*(.*)$")
_OPTIONAL_TAIL = re.compile(r",\s*(?:optional|default\b.*)$", re.I)


def _clean_type(text: str) -> str:
    return _OPTIONAL_TAIL.sub("", text.strip()).strip()


def _group(lines: list[str]) -> list[tuple[str, list[str]]]:
    """Group dedented lines into (head line, continuation lines) entries."""
    groups: list[tuple[str, list[str]]] = []
    for ln in lines:
        if ln.strip() and _indent(ln) == 0:
            groups.append((ln.strip(), []))
        elif groups:
            groups[-1][1].append(ln)
    return groups


def _entries(lines: list[str], style: str) -> list[Entry]:
    lines = _trim(_dedent(lines))
    out: list[Entry] = []
    if style == "google":
        for head, rest in _group(lines):
            m = _GOOGLE_ENTRY.match(head)
            if not m:
                if out:
                    out[-1].desc = "\n".join(filter(None, [out[-1].desc, head, _text(rest)]))
                continue
            out.append(Entry(m.group("name"), _clean_type(m.group("type") or ""), _dedent_join(m.group("desc") or "", rest)))
        return out
    for head, rest in _group(lines):
        m = _NUMPY_ENTRY.match(head)
        name, typ = (m.group(1), m.group(2)) if m else (head, "")
        out.append(Entry(name.strip(), _clean_type(typ), _text(rest)))
    return out


def _dedent_join(first: str, rest: list[str]) -> str:
    tail = _text(rest)
    return (first + ("\n" + tail if tail else "")).strip()


def _returns(lines: list[str], style: str) -> list[Entry]:
    lines = _trim(_dedent(lines))
    if style == "google":
        text = _text(lines)
        m = re.match(r"^(?P<type>[A-Za-z_][\w.\[\], |]*?):\s+(?P<desc>.*)$", text, re.S)
        if m and "  " not in m.group("type") and len(m.group("type").split()) <= 4:
            return [Entry("", m.group("type").strip(), m.group("desc").strip())]
        return [Entry("", "", text)] if text else []
    out: list[Entry] = []
    for head, rest in _group(lines):
        if " : " in head:
            name, _, typ = head.partition(" : ")
        else:
            name, typ = "", head
        out.append(Entry(name.strip(), _clean_type(typ), _text(rest)))
    return out


def _raises(lines: list[str], style: str) -> list[Entry]:
    lines = _trim(_dedent(lines))
    out: list[Entry] = []
    for head, rest in _group(lines):
        if style == "google":
            typ, sep, first = head.partition(":")
            if not sep:
                if out:
                    out[-1].desc = "\n".join(filter(None, [out[-1].desc, head]))
                continue
            out.append(Entry("", typ.strip(), _dedent_join(first.strip(), rest)))
        else:
            out.append(Entry("", head.strip(), _text(rest)))
    return out


def _see_also(lines: list[str]) -> list[SeeAlso]:
    out: list[SeeAlso] = []
    for head, rest in _group(_trim(_dedent(lines))):
        names, sep, desc = head.partition(" : ")
        if not sep and ":" in head:
            names, _, desc = head.partition(":")
        entry_names = [n.strip().lstrip(":").strip() for n in re.split(r",\s*", names) if n.strip()]
        out.append(SeeAlso([_strip_role(n) for n in entry_names], _dedent_join(desc.strip(), rest)))
    return out


def _strip_role(name: str) -> str:
    m = re.match(r"^:[\w:]+:`~?([^`]+)`$", name)
    return m.group(1) if m else name


# --- styles ----------------------------------------------------------------


def _parse_numpy(lines: list[str]) -> Doc:
    doc = Doc(style="numpy")
    body: list[str] = []
    current: tuple[str, str, list[str]] | None = None
    sections: list[tuple[str, str, list[str]]] = []
    i = 0
    while i < len(lines):
        if i + 1 < len(lines) and _NUMPY_UNDERLINE.match(lines[i + 1]) and lines[i].strip():
            header = lines[i].strip()
            low = header.lower()
            key = _SECTIONS.get(low) or ("other" if low in _NUMPY_OTHER else None)
            if key is not None:
                current = (key, _NUMPY_OTHER.get(low, header), [])
                sections.append(current)
                i += 2
                continue
        (current[2] if current else body).append(lines[i])
        i += 1
    doc.body = _text(body)
    for key, title, content in sections:
        _file(doc, key, title, content, "numpy")
    return doc


def _parse_google(lines: list[str]) -> Doc:
    doc = Doc(style="google")
    body: list[str] = []
    sections: list[tuple[str, str, list[str]]] = []
    i = 0
    while i < len(lines):
        m = _GOOGLE_HEADER.match(lines[i]) if _indent(lines[i]) == 0 else None
        if m:
            low = m.group(1).strip().lower()
            key = _SECTIONS.get(low) or ("other" if low in _GOOGLE_OTHER else None)
            nxt = next((ln for ln in lines[i + 1 :] if ln.strip()), "")
            if key is not None and _indent(nxt) > 0:
                content: list[str] = []
                j = i + 1
                while j < len(lines) and (not lines[j].strip() or _indent(lines[j]) > 0):
                    content.append(lines[j])
                    j += 1
                sections.append((key, _GOOGLE_OTHER.get(low, m.group(1).strip()), content))
                i = j
                continue
        body.append(lines[i])
        i += 1
    doc.body = _text(body)
    for key, title, content in sections:
        _file(doc, key, title, content, "google")
    return doc


def _parse_sphinx(lines: list[str]) -> Doc:
    doc = Doc(style="sphinx")
    body: list[str] = []
    types: dict[str, str] = {}
    params: dict[str, Entry] = {}
    order: list[str] = []
    rtype = ""
    ytype = ""
    i = 0
    while i < len(lines):
        line = lines[i]
        m = _SPHINX_FIELD.match(line) if _indent(line) == 0 else None
        if not m or m.group("name").lower() not in _SPHINX_NAMES:
            body.append(line)
            i += 1
            continue
        name = m.group("name").lower()
        arg = m.group("arg").strip()
        j = i + 1
        cont: list[str] = []
        while j < len(lines):
            ln = lines[j]
            if not ln.strip():
                k = j
                while k < len(lines) and not lines[k].strip():
                    k += 1
                if k < len(lines) and _indent(lines[k]) > 0:
                    cont.extend([""] * (k - j))
                    j = k
                    continue
                break
            if _indent(ln) == 0:
                break
            cont.append(ln)
            j += 1
        first = (m.group("body") or "").strip()
        desc = _dedent_join(first, cont)
        i = j
        if name in ("param", "parameter", "arg", "argument", "key", "keyword", "var", "ivar", "cvar"):
            pieces = arg.rsplit(None, 1)
            pname, ptype = (pieces[-1], pieces[0] if len(pieces) > 1 else "")
            target = doc.attributes if name in ("var", "ivar", "cvar") else doc.params
            entry = params.get(f"{name in ('var', 'ivar', 'cvar')}:{pname}")
            if entry is None:
                entry = Entry(pname, ptype, desc)
                params[f"{name in ('var', 'ivar', 'cvar')}:{pname}"] = entry
                target.append(entry)
            else:
                entry.desc = entry.desc or desc
                entry.type = entry.type or ptype
        elif name in ("type", "vartype"):
            types[arg] = _clean_type(desc)
        elif name in ("return", "returns"):
            doc.returns.append(Entry("", "", desc))
        elif name == "rtype":
            rtype = desc
        elif name in ("yield", "yields"):
            doc.yields.append(Entry("", "", desc))
        elif name == "ytype":
            ytype = desc
        elif name in ("raises", "raise", "except", "exception"):
            doc.raises.append(Entry("", arg, desc))
    for entry in doc.params + doc.attributes:
        entry.type = entry.type or types.get(entry.name, "")
    if rtype:
        if doc.returns:
            doc.returns[0].type = rtype
        else:
            doc.returns.append(Entry("", rtype, ""))
    if ytype:
        if doc.yields:
            doc.yields[0].type = ytype
        else:
            doc.yields.append(Entry("", ytype, ""))
    doc.body = _text(body)
    return doc


def split_summary(body: str) -> tuple[str, str]:
    """Split description prose into its first paragraph and the rest.

    A section title at the top is the first paragraph, without the lines
    that mark it as a title.
    """
    lines = body.split("\n")
    if not lines or not lines[0].strip():
        return "", body
    over = 1 if len(lines) > 2 and lines[0].strip() == lines[2].strip() else 0
    if len(lines) > over + 1 and rst.is_title(lines[over], lines[over + 1]):
        return lines[over].strip(), "\n".join(lines[2 * over + 2 :]).strip("\n")
    first = lines[0].lstrip()
    if rst.is_table(first) or first.startswith(("..", ">>>", "- ", "* ", "```")) or (first.startswith(":") and not _ROLE_START.match(first)):
        return "", body
    end = 1
    while end < len(lines) and lines[end].strip():
        end += 1
    summary = " ".join(ln.strip() for ln in lines[:end])
    return summary, "\n".join(lines[end:]).strip("\n")
