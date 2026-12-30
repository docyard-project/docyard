"""Unit tests for docyard_rst."""

import unittest

import docyard_rst as r

KEYS = {
    "JobQueue": "pkg.queue.JobQueue",
    "pkg.queue.JobQueue": "pkg.queue.JobQueue",
    "enqueue": "pkg.queue.JobQueue.enqueue",
}


def resolve(target, mode):
    if mode == "literal" and target == "enqueue":
        return None
    if target in KEYS:
        return ("key", KEYS[target])
    if target == "KeyError":
        return ("url", "https://docs.python.org/3/library/exceptions.html#KeyError")
    return None


class Inline(unittest.TestCase):
    def test_literal_is_a_code_span(self):
        self.assertEqual(r.inline("use ``cap`` here"), "use `cap` here")

    def test_literal_with_backtick(self):
        self.assertEqual(r.inline("``a`b``"), "``a`b``")

    def test_literal_links_when_it_names_an_item(self):
        self.assertEqual(r.inline("``JobQueue`` holds", resolve), "[`JobQueue`](docyard:pkg.queue.JobQueue) holds")
        self.assertEqual(r.inline("``enqueue`` is a parameter", resolve), "`enqueue` is a parameter")

    def test_roles(self):
        self.assertEqual(
            r.inline(":class:`~pkg.queue.JobQueue` and :meth:`enqueue`", resolve),
            "[`JobQueue`](docyard:pkg.queue.JobQueue) and [`enqueue()`](docyard:pkg.queue.JobQueue.enqueue)",
        )

    def test_role_with_title_and_domain(self):
        self.assertEqual(
            r.inline(":py:class:`the queue <JobQueue>`", resolve),
            "[`the queue`](docyard:pkg.queue.JobQueue)",
        )

    def test_unresolved_role_is_code(self):
        self.assertEqual(r.inline(":func:`os.walk`", resolve), "`os.walk()`")

    def test_external_role(self):
        self.assertEqual(
            r.inline(":class:`KeyError`", resolve),
            "[`KeyError`](https://docs.python.org/3/library/exceptions.html#KeyError)",
        )

    def test_interpreted_text_and_hyperlinks(self):
        self.assertEqual(r.inline("see `JobQueue`", resolve), "see [`JobQueue`](docyard:pkg.queue.JobQueue)")
        self.assertEqual(r.inline("`Docs <https://x.org/a>`_", None), "[Docs](https://x.org/a)")

    def test_star_names_and_dunders_are_escaped(self):
        self.assertEqual(r.inline("pass *args and **kwargs"), "pass \\*args and \\*\\*kwargs")
        self.assertEqual(r.inline("calls __init__ first"), "calls \\_\\_init\\_\\_ first")
        self.assertEqual(r.inline("*emphasis* and **strong**"), "*emphasis* and **strong**")


class Emphasis(unittest.TestCase):
    def test_emphasis_of_several_words_stays(self):
        for text in (
            "**Write:** High-speed",
            "the **Ensemble Transform Filter**\n(ETKF)",
            "- **Config nodes** that",
            "*two words* here",
        ):
            self.assertEqual(r.inline(text), text)

    def test_emphasis_around_a_construct_stays(self):
        self.assertEqual(r.inline("**Use ``x`` now**"), "**Use `x` now**")

    def test_starred_names_are_still_escaped(self):
        self.assertEqual(r.inline("*args, **kwargs"), "\\*args, \\*\\*kwargs")
        self.assertEqual(r.inline("**kwargs and **options"), "\\*\\*kwargs and \\*\\*options")


class LeadingDots(unittest.TestCase):
    def test_role_target_loses_its_leading_dot(self):
        self.assertEqual(r.inline(":class:`.JobQueue`"), "`JobQueue`")
        self.assertEqual(r.inline(":meth:`.queue.enqueue`"), "`queue.enqueue()`")

    def test_interpreted_text_keeps_its_dot(self):
        # Single backticks often hold a file suffix or name, as in Markdown.
        self.assertEqual(r.inline("a `.env` file", resolve), "a `.env` file")


def table(*lines):
    return r.convert("\n".join(lines), resolve).markdown


class Tables(unittest.TestCase):
    def test_simple_table_with_a_header(self):
        self.assertEqual(
            table("=====  ========", "Form   Meaning", "=====  ========", "``a``  set", "=====  ========", "", "After."),
            "| Form | Meaning |\n| --- | --- |\n| `a` | set |\n\nAfter.",
        )

    def test_simple_table_without_a_header(self):
        self.assertEqual(table("==  ==", "a   b", "==  =="), "|  |  |\n| --- | --- |\n| a | b |")

    def test_a_row_without_a_first_cell_continues_the_row_above(self):
        out = table("=====  ======", "A      B", "=====  ======", "one    first", "       second", "", "two    third", "=====  ======")
        self.assertEqual(out.split("\n")[2:], ["| one | first second |", "| two | third |"])

    def test_text_over_the_margin_ends_its_cell_at_the_next_gap(self):
        out = table("====  =====", "longer name  value", "====  =====")
        self.assertEqual(out.split("\n")[2], "| longer name | value |")

    def test_the_last_column_may_run_on(self):
        out = table("==  ==", "a   a long last cell", "==  ==")
        self.assertEqual(out.split("\n")[2], "| a | a long last cell |")

    def test_cells_hold_links_and_pipes(self):
        out = table("===============================  =====", ":class:`~pkg.queue.JobQueue`     a | b", "===============================  =====")
        self.assertEqual(out.split("\n")[2], "| [`JobQueue`](docyard:pkg.queue.JobQueue) | a \\| b |")

    def test_indented_table_stays_a_table(self):
        self.assertEqual(table("Intro:", "", "  ==  ==", "  a   b", "  ==  ==").split("\n")[-1], "> | a | b |")

    def test_a_border_without_an_end_is_text(self):
        self.assertEqual(table("==  ==", "a   b"), "==  ==\na   b")

    def test_grid_table(self):
        out = table("+-----+------+", "| A   | B    |", "+=====+======+", "| one | two  |", "|     | more |", "+-----+------+")
        self.assertEqual(out, "| A | B |\n| --- | --- |\n| one | two more |")

    def test_grid_table_with_merged_cells_keeps_its_layout(self):
        grid = ["+-----+------+", "| A over both|", "+-----+------+", "| one | two  |", "+-----+------+"]
        self.assertEqual(table(*grid), "```text\n" + "\n".join(grid) + "\n```")


class Blocks(unittest.TestCase):
    def test_paragraphs_and_lists(self):
        text = "One.\n\n- a\n- b\n  more\n\n1. x\n2. y"
        self.assertEqual(r.convert(text).markdown, "One.\n\n- a\n- b\n  more\n\n1. x\n2. y")

    def test_definition_list_becomes_bullets(self):
        text = "``jobs``\n    Enumerations.\n``queue``\n    The queue."
        self.assertEqual(r.convert(text).markdown, "- `jobs`: Enumerations.\n- `queue`: The queue.")

    def test_literal_block(self):
        md = r.convert("Run it::\n\n    x = 1\n    print(x)\n").markdown
        self.assertEqual(md, "Run it:\n\n```python\nx = 1\nprint(x)\n```")

    def test_literal_block_that_is_not_python(self):
        md = r.convert("Output::\n\n    a  b  c\n").markdown
        self.assertEqual(md, "Output:\n\n```text\na  b  c\n```")

    def test_doctest_block(self):
        self.assertEqual(r.convert(">>> a = 1\n>>> a\n1\n").markdown, "```pycon\n>>> a = 1\n>>> a\n1\n```")

    def test_code_block_directive(self):
        md = r.convert(".. code-block:: python\n\n    codec = JobCodec()\n").markdown
        self.assertEqual(md, "```python\ncodec = JobCodec()\n```")

    def test_markdown_fence_passes_through(self):
        text = "```json\n{\"a\": 1}\n```"
        self.assertEqual(r.convert(text).markdown, text)

    def test_title_becomes_a_level_four_heading(self):
        self.assertEqual(r.convert("Details\n-------\n\nText.").markdown, "#### Details\n\nText.")

    def test_admonition_in_place(self):
        md = r.convert(".. tip::\n   Be quick.\n").markdown
        self.assertEqual(md, "> **Tip:** Be quick.")

    def test_top_level_note_warning_seealso_become_sections(self):
        c = r.convert(".. note::\n   N.\n\n.. warning::\n   W.\n\n.. seealso::\n   S.\n", top=True)
        self.assertEqual(c.markdown, "")
        self.assertEqual(c.sections, [("notes", "N."), ("warnings", "W."), ("see-also", "S.")])

    def test_nested_note_stays_in_place(self):
        c = r.convert("- item\n\n  .. note::\n     inner\n", top=True)
        self.assertEqual(c.sections, [])
        self.assertIn("> **Note:** inner", c.markdown)

    def test_deprecated_and_versionadded(self):
        c = r.convert(".. deprecated:: 0.2.0\n   Use :func:`enqueue`.\n\n.. versionadded:: 0.1\n", resolve=resolve)
        self.assertEqual(c.markdown, "")
        self.assertEqual(c.since, "0.1")
        self.assertEqual(c.deprecated, [("0.2.0", "Use [`enqueue()`](docyard:pkg.queue.JobQueue.enqueue).", "Use :func:`enqueue`.")])

    def test_versionchanged_is_inline(self):
        self.assertEqual(r.convert(".. versionchanged:: 2.0\n   Now faster.\n").markdown, "*Changed in 2.0*: Now faster.")

    def test_footnote_definition_keeps_its_text(self):
        self.assertEqual(r.convert(".. [1] Some reference.\n   More.").markdown, "[1] Some reference. More.")

    def test_comments_and_targets_vanish(self):
        self.assertEqual(r.convert(".. _target:\n\nText.\n\n.. a comment\n").markdown, "Text.")


class Examples(unittest.TestCase):
    def test_captions_and_code(self):
        text = "Enqueue.\n\n>>> a = 1\n>>> a\n1\n\nThen close.\n\n>>> b = 2\n"
        found, rest = r.split_examples(text, None)
        self.assertEqual(found, [
            ("Enqueue.", ">>> a = 1\n>>> a\n1", "pycon"),
            ("Then close.", ">>> b = 2", "pycon"),
        ])
        self.assertEqual(rest, "")

    def test_consecutive_code_merges(self):
        found, _ = r.split_examples(">>> a = 1\n\n>>> b = 2\n", None)
        self.assertEqual(found, [("", ">>> a = 1\n\n>>> b = 2", "pycon")])

    def test_plain_python_without_prompts(self):
        found, rest = r.split_examples("x = 1\nprint(x)\n", None)
        self.assertEqual(found, [("", "x = 1\nprint(x)", "python")])
        self.assertEqual(rest, "")

    def test_literal_and_directive_blocks(self):
        text = "Use it::\n\n    f()\n\n.. code-block:: bash\n\n    run --now\n"
        found, _ = r.split_examples(text, None)
        self.assertEqual(found, [("Use it:", "f()", "python"), ("", "run --now", "bash")])

    def test_trailing_prose_is_returned(self):
        found, rest = r.split_examples(">>> a\n\nThat is all.\n", None)
        self.assertEqual(len(found), 1)
        self.assertEqual(rest, "That is all.")


if __name__ == "__main__":
    unittest.main()
