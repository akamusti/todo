import contextlib
import io
import tempfile
import unittest
from pathlib import Path

from todo import App, Store, Task, main, visible_tasks


class StoreTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.path = Path(self.tmp.name) / "todos.json"

    def tearDown(self):
        self.tmp.cleanup()

    def test_save_load_roundtrip(self):
        s = Store(self.path)
        s.tasks = [Task("süt al", done=True, priority=3), Task("koş")]
        s.save()
        s2 = Store(self.path)
        self.assertEqual([t.text for t in s2.tasks], ["süt al", "koş"])
        self.assertTrue(s2.tasks[0].done)
        self.assertEqual(s2.tasks[0].priority, 3)

    def test_filter(self):
        tasks = [Task("a"), Task("b", done=True), Task("abc")]
        self.assertEqual(len(visible_tasks(tasks, 0)), 3)
        self.assertEqual(len(visible_tasks(tasks, 1)), 2)
        self.assertEqual(len(visible_tasks(tasks, 2)), 1)
        self.assertEqual(len(visible_tasks(tasks, 0, "ab")), 1)


class AppTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.store = Store(Path(self.tmp.name) / "t.json")
        self.store.tasks = [Task("bir"), Task("iki"), Task("üç")]
        self.app = App(self.store)

    def tearDown(self):
        self.tmp.cleanup()

    def key(self, ch):
        self.app.handle_key(ch)

    def type_text(self, s):
        for c in s:
            self.app.handle_key(c)

    def test_jk_and_count(self):
        self.key("j"); self.assertEqual(self.app.cursor, 1)
        self.key("k"); self.assertEqual(self.app.cursor, 0)
        self.key("2"); self.key("j")
        self.assertEqual(self.app.cursor, 2)

    def test_gg_and_G(self):
        self.key("G"); self.assertEqual(self.app.cursor, 2)
        self.key("g"); self.key("g"); self.assertEqual(self.app.cursor, 0)

    def test_space_toggle(self):
        self.key(" ")
        self.assertTrue(self.store.tasks[0].done)
        self.key("x")
        self.assertFalse(self.store.tasks[0].done)

    def test_dd_and_undo(self):
        self.key("d"); self.key("d")
        self.assertEqual(len(self.store.tasks), 2)
        self.key("u")
        self.assertEqual(len(self.store.tasks), 3)

    def test_add_below_with_o(self):
        self.key("o")
        self.type_text("yeni")
        self.key("\n" if False else chr(10))
        self.assertEqual([t.text for t in self.store.tasks], ["bir", "yeni", "iki", "üç"])

    def test_edit_with_e(self):
        self.key("e")
        self.key(chr(21))  # Ctrl-U temizle
        self.type_text("değişti")
        self.key(chr(10))
        self.assertEqual(self.store.tasks[0].text, "değişti")

    def test_priority(self):
        self.key("p"); self.assertEqual(self.store.tasks[0].priority, 1)
        self.key("p"); self.key("p"); self.key("p")
        self.assertEqual(self.store.tasks[0].priority, 0)

    def test_move_with_K(self):
        self.key("j")  # ikinci görev
        self.key("K")  # yukarı taşı
        self.assertEqual(self.store.tasks[0].text, "iki")

    def test_escape_cancels_add(self):
        self.key("i")
        self.type_text("iptal")
        self.key(chr(27))
        self.assertEqual(len(self.store.tasks), 3)


class CliTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.file = str(Path(self.tmp.name) / "t.json")
        store = Store(Path(self.file))
        store.tasks = [Task("bir"), Task("iki")]
        store.save()

    def tearDown(self):
        self.tmp.cleanup()

    def run_main(self, *argv):
        out, err = io.StringIO(), io.StringIO()
        with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
            code = main(["--file", self.file, *argv])
        return code, out.getvalue(), err.getvalue()

    def texts(self):
        return [(t.text, t.done) for t in Store(Path(self.file)).tasks]

    def test_add(self):
        code, out, _ = self.run_main("add", "süt", "al")
        self.assertEqual(code, 0)
        self.assertEqual(self.texts()[-1], ("süt al", False))

    def test_done_undone_rm_edit(self):
        self.run_main("done", "1")
        self.assertEqual(self.texts()[0], ("bir", True))
        self.run_main("undone", "1")
        self.assertFalse(self.texts()[0][1])
        self.run_main("edit", "2", "değişti")
        self.assertEqual(self.texts()[1][0], "değişti")
        self.run_main("rm", "1")
        self.assertEqual([t for t, _ in self.texts()], ["değişti"])

    def test_invalid_number(self):
        code, _, err = self.run_main("done", "99")
        self.assertEqual(code, 2)
        self.assertIn("geçersiz", err)

    def test_list_numbered(self):
        _, out, _ = self.run_main("list")
        self.assertIn("1. [ ]  bir", out)
        self.assertIn("2. [ ]  iki", out)


if __name__ == "__main__":
    unittest.main()
