"""Aplica el SQL generado sobre la copia en el Postgres local (docs/LOCAL.md) y mira las filas resultantes.

    python -m unittest discover -s sanejament
"""
import csv
import json
import pathlib
import subprocess
import sys
import tempfile
import unittest

ROOT = pathlib.Path(__file__).resolve().parent.parent
DB = "sanejar_test"


def psql(*args, db=DB, sql=None, check=True):
    cmd = ["docker", "compose", "-f", "compose.dev.yml", "exec", "-T", "db",
           "psql", "-U", "postgres", "-d", db, "-v", "ON_ERROR_STOP=1", "-qAt", *args]
    return subprocess.run(cmd, cwd=ROOT, input=sql, capture_output=True, encoding="utf-8", check=check)


def rows():
    out = psql("-c", "select coalesce(json_agg(b order by id), '[]') from books b").stdout
    return {b["id"]: b for b in json.loads(out)}


def verify():
    subprocess.run(["docker", "compose", "-f", "compose.dev.yml", "cp", "biblioteca.csv", "db:/tmp/biblioteca.csv"],
                   cwd=ROOT, check=True, capture_output=True)
    out = psql(sql=(ROOT / "sanejament/verificar.sql").read_text(encoding="utf-8")).stdout
    return {name: int(n) for name, n in (line.split("|") for line in out.splitlines())}


class Sanejament(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        tmp = tempfile.TemporaryDirectory()
        cls.addClassCleanup(tmp.cleanup)
        cls.out = pathlib.Path(tmp.name)
        subprocess.run([sys.executable, str(ROOT / "sanejament/generar.py"), "--out", tmp.name], check=True, cwd=ROOT)
        cls.sql = (cls.out / "sanejament.sql").read_text(encoding="utf-8")

    def setUp(self):
        psql("-c", f"drop database if exists {DB} with (force)", "-c", f"create database {DB}", db="postgres")
        self.addCleanup(psql, "-c", f"drop database {DB} with (force)", db="postgres")
        psql("-f", "/docker-entrypoint-initdb.d/load.sql")
        self.before = rows()

    def test_apply_cleans_the_catalogue(self):
        psql(sql=self.sql)
        after = rows()
        self.assertEqual(len(after), 952)
        self.assertEqual(after[751]["notes"], "El llibres primer i segon estan repetits al prestatge 12")
        self.assertEqual(after[751]["habitacio"], "Marc habitació")
        self.assertEqual(after[944]["titol"], "Francesc Cambó")
        self.assertEqual([after[945][f] for f in ("habitacio", "prestatge", "posicio")], ["", "", ""])
        self.assertEqual(after[46]["editorial"], "Castalia didáctica")
        self.assertNotIn("Gemma/Pol ", {b["habitacio"] for b in after.values()})
        self.assertEqual({k: v for k, v in verify().items() if v}, {})

    def test_verification_detects_dirty_data(self):
        failed = {k for k, v in verify().items() if v}
        self.assertEqual(failed, {"espais sobrants", "idioma fora de llista", "tipus fora de llista",
                                  "ubicacions 0", "prestatge en dues habitacions", "notes diferents del CSV"})

    def test_review_lists_only_changes_and_matches_the_result(self):
        with open(self.out / "revisio.csv", encoding="utf-8-sig", newline="") as f:
            review = list(csv.DictReader(f, delimiter=";"))
        psql(sql=self.sql)
        after = rows()
        changed = {(i, f) for i, b in self.before.items() for f in b if b[f] != after[i][f]}
        self.assertEqual({(int(r["id"]), r["camp"]) for r in review}, changed)
        for r in review:
            i, f = int(r["id"]), r["camp"]
            self.assertEqual((r["abans"], r["després"]), (f"«{self.before[i][f]}»", f"«{after[i][f]}»"))

    def test_aborts_if_an_affected_book_changed_after_the_snapshot(self):
        psql("-c", "update books set autor = 'editat després' where id = 751")
        edited = rows()
        result = psql(sql=self.sql, check=False)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("751", result.stderr)
        self.assertEqual(rows(), edited)


if __name__ == "__main__":
    unittest.main()
