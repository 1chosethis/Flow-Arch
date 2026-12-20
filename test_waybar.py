import unittest
import tempfile
from pathlib import Path
from waybar import change, patch

class Waybar(unittest.TestCase):
    def test_restore(self):
        for original in ['{"modules-right": []}', '{\n//keep\n"modules-right":["clock",/* c */],\n"clock":{"format":"https://a/b"},}', '{"modules-right":["a","b"]}']:
            with tempfile.TemporaryDirectory() as directory:
                folder=Path(directory)
                path=folder/"config.jsonc"
                path.write_text(original)
                change(folder,"pin")
                self.assertIn("flow --panel",path.read_text())
                with self.assertRaises(ValueError):
                    change(folder,"pin")
                change(folder,"unpin")
                self.assertEqual(path.read_text(),original)
    def test_changed(self):
        with tempfile.TemporaryDirectory() as directory:
            folder=Path(directory)
            path=folder/"config"
            path.write_text('{"modules-right":["a"]}')
            change(folder,"pin")
            new=path.read_text()+' // user change'
            path.write_text(new)
            with self.assertRaises(ValueError):
                change(folder,"unpin")
            self.assertEqual(path.read_text(),new)
    def test_refuse(self):
        for s in ['[]','{}','[{"modules-right":[]}]','{"modules-right":["custom/flow"]}', '{"modules-right":["a"],"modules-right":[]}']:
            with self.assertRaises(ValueError):
                patch(s)
