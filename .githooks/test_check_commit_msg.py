import importlib.util
import tempfile
import unittest
from pathlib import Path

_spec = importlib.util.spec_from_file_location("check_commit_msg", Path(__file__).with_name("check-commit-msg.py"))
assert _spec is not None and _spec.loader is not None
check = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(check)

SCISSORS = "# ------------------------ >8 ------------------------"


def errors_of(message: str) -> list[str]:
    return check.validate(check.clean(message))


def header_of_length(length: int) -> str:
    prefix = "feat/x: "
    return prefix + "a" * (length - len(prefix))


class ValidMessages(unittest.TestCase):
    def assert_ok(self, message: str) -> None:
        self.assertEqual([], errors_of(message))

    def test_plain(self) -> None:
        self.assert_ok("chore/setup: setup commitlint for commit-msg\n")

    def test_scope_with_hyphen(self) -> None:
        self.assert_ok("feat/update-payment-status: change status")

    def test_vietnamese_subject(self) -> None:
        self.assert_ok("feat/invoice: tạo hóa đơn mới cho khách hàng")

    def test_header_exactly_min(self) -> None:
        self.assertEqual(10, len("feat/a: bc"))
        self.assert_ok("feat/a: bc")

    def test_header_exactly_max(self) -> None:
        self.assert_ok(header_of_length(160))

    def test_body_line_exactly_max(self) -> None:
        self.assert_ok("feat/x: header ok\n\n" + "b" * 120)

    def test_body_with_trailer(self) -> None:
        self.assert_ok("feat/x: header ok\n\nbody text\n\nCo-Authored-By: Claude <noreply@anthropic.com>\n")

    def test_crlf(self) -> None:
        self.assert_ok("feat/x: header ok\r\n\r\nbody\r\n")

    def test_bom(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "MSG"
            path.write_bytes(b"\xef\xbb\xbffeat/x: header ok\n")
            self.assertEqual(0, check.main(path))

    def test_long_comment_lines_ignored(self) -> None:
        self.assert_ok("feat/x: header ok\n\n# " + "c" * 300 + "\n")

    def test_scissors_cuts_diff(self) -> None:
        self.assert_ok(f"feat/x: header ok\n{SCISSORS}\n" + "d" * 300 + "\n")


class InvalidMessages(unittest.TestCase):
    def assert_fails(self, message: str) -> None:
        self.assertNotEqual([], errors_of(message))

    def test_scope_in_parentheses(self) -> None:
        self.assert_fails("chore(setup): x")

    def test_uppercase_type(self) -> None:
        self.assert_fails("Feat/x: abc defgh")

    def test_unknown_type_names_it(self) -> None:
        errors = errors_of("feet/x: something")
        self.assertEqual(1, len(errors))
        self.assertIn("'feet'", errors[0])

    def test_empty_scope(self) -> None:
        self.assert_fails("feat/: missing scope")

    def test_no_space_after_colon(self) -> None:
        self.assert_fails("feat/x:no space")

    def test_empty_subject(self) -> None:
        self.assert_fails("feat/x: ")

    def test_header_too_short(self) -> None:
        self.assert_fails("fix/a: b")

    def test_header_too_long(self) -> None:
        self.assert_fails(header_of_length(161))

    def test_body_line_too_long(self) -> None:
        self.assert_fails("feat/x: header ok\n\n" + "b" * 121)

    def test_no_blank_line_after_header(self) -> None:
        self.assert_fails("feat/x: header ok\nbody right away")

    def test_empty_message(self) -> None:
        self.assert_fails("")

    def test_only_comments(self) -> None:
        self.assert_fails("# comment\n# another\n")

    def test_errors_are_collected(self) -> None:
        self.assertGreater(len(errors_of("feet/x: something\nbody\n" + "b" * 121)), 2)


class IgnoredMessages(unittest.TestCase):
    def test_skipped(self) -> None:
        for message in (
            "Merge branch 'x'",
            'Revert "feat/x: y"',
            "fixup! feat/x: y",
            "squash! a",
            "amend! a",
        ):
            with self.subTest(message=message):
                self.assertEqual([], errors_of(message))


if __name__ == "__main__":
    unittest.main()
