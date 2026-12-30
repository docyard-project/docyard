"""Unit tests for docyard_docstrings."""

import unittest

import docyard_docstrings as d

GOOGLE = """Enqueue a job.

The delay is stored.

Args:
    queue: The queue that receives the job.
    *tags: Labels.
    delay (float | str, optional): Seconds to wait.
        Keyword-only.
    **payload: Arguments.

Returns:
    The stored job.

Raises:
    ValueError: If the delay is negative.
        Or cannot be parsed.
    QueueFullError: If full.

Example:
    >>> parse_interval("2m")
    120.0
"""

NUMPY = """A priority queue.

Parameters
----------
name : str, optional
    Name used.
capacity, size : int
    Limit.
*names : str
    More names.

Returns
-------
Job
    The job.

See Also
--------
JobResult : The record.
other.module.func

Notes
-----
Two jobs differ.

Examples
--------
Enqueue.

>>> x
1
"""

SPHINX = """Encodes jobs.

More text.

:param indent: Number of spaces.
    Continued.
:type indent: int or None
:param sort_keys: Sort.
:returns: The text.
:rtype: str
:raises SerializationError: If the payload
    cannot be encoded.

.. code-block:: python

    codec = JobCodec(indent=2)
"""


class DetectStyle(unittest.TestCase):
    def test_each_style(self):
        self.assertEqual(d.detect_style(GOOGLE), "google")
        self.assertEqual(d.detect_style(NUMPY), "numpy")
        self.assertEqual(d.detect_style(SPHINX), "sphinx")
        self.assertEqual(d.detect_style("Just a summary.\n\nAnd a paragraph."), "plain")

    def test_numpy_wins_over_a_stray_colon_line(self):
        self.assertEqual(d.detect_style("Parameters\n----------\nx : int\n    Note:\n"), "numpy")

    def test_unknown_header_is_not_google(self):
        self.assertEqual(d.detect_style("Summary.\n\nCaveats:\n    Be careful.\n"), "plain")


class Google(unittest.TestCase):
    def setUp(self):
        self.doc = d.parse(GOOGLE)

    def test_body_excludes_sections(self):
        self.assertEqual(self.doc.body, "Enqueue a job.\n\nThe delay is stored.")

    def test_params(self):
        names = [(e.name, e.type, e.desc) for e in self.doc.params]
        self.assertEqual(names[0], ("queue", "", "The queue that receives the job."))
        self.assertEqual(names[1][0], "*tags")
        self.assertEqual(names[2], ("delay", "float | str", "Seconds to wait.\nKeyword-only."))
        self.assertEqual(names[3][0], "**payload")

    def test_returns_and_raises(self):
        self.assertEqual(self.doc.returns[0].desc, "The stored job.")
        self.assertEqual(self.doc.returns[0].type, "")
        self.assertEqual([(e.type, e.desc) for e in self.doc.raises], [
            ("ValueError", "If the delay is negative.\nOr cannot be parsed."),
            ("QueueFullError", "If full."),
        ])

    def test_examples(self):
        self.assertEqual(self.doc.examples, ['>>> parse_interval("2m")\n120.0'])

    def test_returns_with_type_prefix(self):
        doc = d.parse("Do it.\n\nReturns:\n    int: The count.\n")
        self.assertEqual((doc.returns[0].type, doc.returns[0].desc), ("int", "The count."))


class Numpy(unittest.TestCase):
    def setUp(self):
        self.doc = d.parse(NUMPY)

    def test_params_drop_optional(self):
        self.assertEqual([(e.name, e.type) for e in self.doc.params], [
            ("name", "str"), ("capacity, size", "int"), ("*names", "str"),
        ])

    def test_returns(self):
        self.assertEqual((self.doc.returns[0].type, self.doc.returns[0].desc), ("Job", "The job."))

    def test_see_also(self):
        self.assertEqual([(s.names, s.desc) for s in self.doc.see_also], [
            (["JobResult"], "The record."),
            (["other.module.func"], ""),
        ])

    def test_notes_and_examples(self):
        self.assertEqual(self.doc.notes, ["Two jobs differ."])
        self.assertEqual(self.doc.examples, ["Enqueue.\n\n>>> x\n1"])

    def test_unknown_header_stays_in_body(self):
        doc = d.parse("Summary.\n\nCaveats\n-------\nBe careful.\n", "numpy")
        self.assertIn("Caveats", doc.body)


class Sphinx(unittest.TestCase):
    def setUp(self):
        self.doc = d.parse(SPHINX)

    def test_fields(self):
        self.assertEqual([(e.name, e.type, e.desc) for e in self.doc.params], [
            ("indent", "int or None", "Number of spaces.\nContinued."),
            ("sort_keys", "", "Sort."),
        ])
        self.assertEqual((self.doc.returns[0].type, self.doc.returns[0].desc), ("str", "The text."))
        self.assertEqual([(e.type, e.desc) for e in self.doc.raises], [
            ("SerializationError", "If the payload\ncannot be encoded."),
        ])

    def test_text_after_the_fields_is_body(self):
        self.assertIn(".. code-block:: python", self.doc.body)
        self.assertTrue(self.doc.body.startswith("Encodes jobs.\n\nMore text."))


class ForcedStyle(unittest.TestCase):
    def test_numpy_text_read_as_google_has_no_sections(self):
        doc = d.parse(NUMPY, "google")
        self.assertEqual(doc.params, [])
        self.assertIn("Parameters", doc.body)


class Summary(unittest.TestCase):
    def test_first_paragraph_is_one_line(self):
        self.assertEqual(d.split_summary("One two\nthree.\n\nRest."), ("One two three.", "Rest."))

    def test_role_at_the_start_is_prose(self):
        summary, _ = d.split_summary(":mod:`x`: turn jobs into data.\n\nMore.")
        self.assertEqual(summary, ":mod:`x`: turn jobs into data.")

    def test_directive_has_no_summary(self):
        self.assertEqual(d.split_summary(".. note::\n   Hi")[0], "")

    def test_underlined_title_is_the_summary(self):
        self.assertEqual(d.split_summary("A title.\n========\n\nRest."), ("A title.", "Rest."))
        self.assertEqual(d.split_summary("A title\n-------\nRest."), ("A title", "Rest."))

    def test_overlined_title_is_the_summary(self):
        self.assertEqual(d.split_summary("=====\nTitle\n=====\n\nRest."), ("Title", "Rest."))

    def test_four_marks_underline_a_longer_title(self):
        self.assertEqual(d.split_summary("Visuals.\n=======\n\nRest."), ("Visuals.", "Rest."))

    def test_a_table_at_the_top_is_no_summary(self):
        self.assertEqual(d.split_summary("==  ==\na   b\n==  ==")[0], "")
        self.assertEqual(d.split_summary("+---+\n| a |\n+---+")[0], "")

    def test_a_short_rule_is_not_an_underline(self):
        self.assertEqual(d.split_summary("Two words\n---\n")[0], "Two words ---")


if __name__ == "__main__":
    unittest.main()
