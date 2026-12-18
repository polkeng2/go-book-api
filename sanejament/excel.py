"""Excel del catálogo (una fila por libro, cabecera fija y filtros) desde una copia JSON de GET /books.

    python sanejament/excel.py backups/books-AAAA-MM-DD.json backups/biblioteca-AAAA-MM-DD.xlsx
"""
import json
import sys
import zipfile
from xml.sax.saxutils import escape

COLUMNS = "id titol autor prestatge posicio habitacio tipus editorial idioma notes".split()
NS = "http://schemas.openxmlformats.org"


def cell(value):
    if isinstance(value, int):
        return f"<c><v>{value}</v></c>"
    return f'<c t="inlineStr"><is><t xml:space="preserve">{escape(value)}</t></is></c>'


def write(books, path):
    rows = [COLUMNS] + [[b[c] for c in COLUMNS] for b in sorted(books, key=lambda b: b["id"])]
    area = f"A1:J{len(rows)}"
    sheet = (f'<worksheet xmlns="{NS}/spreadsheetml/2006/main">'
             '<sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" state="frozen"/></sheetView></sheetViews>'
             '<sheetData>' + "".join(f"<row>{''.join(map(cell, r))}</row>" for r in rows) +
             f'</sheetData><autoFilter ref="{area}"/></worksheet>')
    files = {
        "[Content_Types].xml":
            f'<Types xmlns="{NS}/package/2006/content-types">'
            '<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>'
            '<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>'
            '<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>'
            '</Types>',
        "_rels/.rels":
            f'<Relationships xmlns="{NS}/package/2006/relationships">'
            f'<Relationship Id="rId1" Type="{NS}/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>',
        "xl/workbook.xml":
            f'<workbook xmlns="{NS}/spreadsheetml/2006/main" xmlns:r="{NS}/officeDocument/2006/relationships">'
            '<sheets><sheet name="Llibres" sheetId="1" r:id="rId1"/></sheets></workbook>',
        "xl/_rels/workbook.xml.rels":
            f'<Relationships xmlns="{NS}/package/2006/relationships">'
            f'<Relationship Id="rId1" Type="{NS}/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>',
        "xl/worksheets/sheet1.xml": sheet,
    }
    with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as z:
        for name, xml in files.items():
            z.writestr(name, xml)


if __name__ == "__main__":
    source, target = sys.argv[1:]
    with open(source, encoding="utf-8") as f:
        write(json.load(f), target)
