"""Genera el archivo de revisión y el SQL de saneamiento a partir de la copia JSON y el CSV del seed.

    python sanejament/generar.py            # escribe en backups/ (fuera de git)
"""
import argparse
import csv
import json
import pathlib

ROOT = pathlib.Path(__file__).resolve().parent.parent
FIELDS = "titol autor prestatge posicio habitacio tipus editorial idioma notes".split()
IDIOMA = {"Japonés": "Japonès", "llatí": "Llatí", "indeterminat": ""}
TIPUS = {"Ciència Ficció": "Ciència-ficció", "Curs D'Italià": "Didàctic", "Epigràmes": "Epigrames",
         "Epistola": "Epístola", "Religiós": "Religió"}


def go_title(s):
    """strings.Title de Go, que es lo que el seed aplicó a tipus, editorial y notes."""
    out, start = [], True
    for c in s:
        out.append(c.title() if start else c)
        if c.isascii():
            start = not (c.isalnum() or c == "_")
        else:
            start = not (c.isalpha() or c.isdigit()) and c.isspace()
    return "".join(out)


def mapped(value, mapping):
    parts = (mapping.get(p.strip(), p.strip()) for p in value.split(";"))
    return ";".join(p for p in parts if p)


def clean(books, seed):
    after = []
    for book in books:
        new = dict(book)
        if book["id"] <= len(seed):
            original = dict(zip(FIELDS, seed[book["id"] - 1]))
            for field in ("notes", "editorial"):
                text = original[field]
                if book[field] == go_title(text):
                    if field == "editorial" and text == text.lower():
                        text = text[:1].upper() + text[1:]
                    new[field] = text
        for field in FIELDS:
            new[field] = new[field].strip()
        new["idioma"] = mapped(new["idioma"], IDIOMA)
        new["tipus"] = mapped(new["tipus"], TIPUS)
        if new["titol"] == "FRANCESC CAMBÓ":
            new["titol"] = "Francesc Cambó"
        if new["habitacio"] == new["prestatge"] == new["posicio"] == "0":
            new["habitacio"] = new["prestatge"] = new["posicio"] = ""
        after.append(new)

    # El libro 751 es el único del Prestatge 42 en otra Habitació.
    rooms = {b["habitacio"] for b in after if b["prestatge"] == "42" and b["id"] != 751}
    (room,) = rooms
    for new in after:
        if new["id"] == 751:
            new["habitacio"] = room
    return after


def literal(value):
    return str(value) if isinstance(value, int) else "'" + value.replace("'", "''") + "'"


def script(changes):
    columns = ", ".join(["id", *FIELDS])
    snapshot = ",\n".join("(" + ", ".join(literal(old[f]) for f in ["id", *FIELDS]) + ")" for old, _ in changes)
    updates = "\n".join(
        "UPDATE books SET " + ", ".join(f"{f} = {literal(new[f])}" for f in FIELDS if old[f] != new[f])
        + f" WHERE id = {old['id']};"
        for old, new in changes)
    return f"""-- Saneamiento de {len(changes)} libros. Generado por sanejament/generar.py; no editar.
\\set ON_ERROR_STOP on
SET client_encoding = 'UTF8';
BEGIN;
LOCK TABLE books IN SHARE ROW EXCLUSIVE MODE;

CREATE TEMP TABLE copia (LIKE books) ON COMMIT DROP;
INSERT INTO copia ({columns}) VALUES
{snapshot};

DO $$
DECLARE canviats text;
BEGIN
    SELECT string_agg(c.id::text, ', ' ORDER BY c.id) INTO canviats
    FROM copia c LEFT JOIN books b ON b.id = c.id
    WHERE b IS DISTINCT FROM c;
    IF canviats IS NOT NULL THEN
        RAISE EXCEPTION 'No se ha aplicado nada. Libros distintos de la copia, ids: %', canviats;
    END IF;
END $$;

{updates}
COMMIT;
"""


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", type=pathlib.Path, default=ROOT / "backups")
    out = parser.parse_args().out

    snapshot = max((ROOT / "backups").glob("books-*.json"))
    books = sorted(json.loads(snapshot.read_text(encoding="utf-8")), key=lambda b: b["id"])
    with open(ROOT / "biblioteca.csv", encoding="utf-8", newline="") as f:
        seed = list(csv.reader(f))
    changes = [(old, new) for old, new in zip(books, clean(books, seed)) if old != new]

    (out / "sanejament.sql").write_text(script(changes), encoding="utf-8", newline="\n")
    # « » hacen visibles los espacios; ';' y BOM para que Excel lo abra bien.
    with open(out / "revisio.csv", "w", encoding="utf-8-sig", newline="") as f:
        review = csv.writer(f, delimiter=";")
        review.writerow(["id", "titol", "camp", "abans", "després"])
        for old, new in changes:
            review.writerows([old["id"], old["titol"], field, f"«{old[field]}»", f"«{new[field]}»"]
                             for field in FIELDS if old[field] != new[field])
    print(f"{len(changes)} libros cambian. Revisión: {out / 'revisio.csv'}  SQL: {out / 'sanejament.sql'}")


if __name__ == "__main__":
    main()
