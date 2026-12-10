#!/usr/bin/env python3
"""Convertit la table Ciqual (xlsx ANSES) en un fichier compact pour coach.

Usage : python3 -I scripts/ciqual_import.py <Table Ciqual.xlsx> <sortie.json>

Source : table de composition nutritionnelle Ciqual, ANSES, licence
Etalab 2.0 (doi:10.57745/RDMHWY). Bibliothèque standard seulement.
"""
import json
import re
import sys
import zipfile
import xml.etree.ElementTree as ET

NS = {"m": "http://schemas.openxmlformats.org/spreadsheetml/2006/main"}


def col_index(ref):
    letters = re.match(r"[A-Z]+", ref).group(0)
    n = 0
    for c in letters:
        n = n * 26 + ord(c) - 64
    return n - 1


def read_rows(path, sheet="xl/worksheets/sheet1.xml"):
    z = zipfile.ZipFile(path)
    shared = []
    if "xl/sharedStrings.xml" in z.namelist():
        root = ET.fromstring(z.read("xl/sharedStrings.xml"))
        for si in root.findall("m:si", NS):
            shared.append("".join(t.text or "" for t in si.iter("{%s}t" % NS["m"])))
    root = ET.fromstring(z.read(sheet))
    for row in root.iter("{%s}row" % NS["m"]):
        cells = {}
        for c in row.findall("m:c", NS):
            v = c.find("m:v", NS)
            if c.get("t") == "inlineStr":
                txt = "".join(t.text or "" for t in c.iter("{%s}t" % NS["m"]))
            elif v is None:
                continue
            elif c.get("t") == "s":
                txt = shared[int(v.text)]
            else:
                txt = v.text
            cells[col_index(c.get("r"))] = txt
        if cells:
            yield [cells.get(i, "") for i in range(max(cells) + 1)]


COLS = {
    "kcal": "Energie, Règlement UE N° 1169 2011 (kcal 100 g)",
    "prot": "Protéines, N x facteur de Jones (g 100 g)",
    "glu": "Glucides (g 100 g)",
    "suc": "Sucres (g 100 g)",
    "lip": "Lipides (g 100 g)",
    "fib": "Fibres alimentaires (g 100 g)",
}


def num(raw):
    """Valeur Ciqual → float, ou None si absente.

    « traces » et « < x » valent 0 : la teneur est sous le seuil de
    quantification, ce qui est négligeable à l'échelle d'un repas."""
    t = (raw or "").strip().replace(",", ".")
    if t in ("", "-"):
        return None
    if t.lower() == "traces" or t.startswith("<"):
        return 0.0
    try:
        return round(float(t), 2)
    except ValueError:
        return None


def convert(src, dst):
    rows = read_rows(src)
    head = [h.replace("\n", " ").strip() for h in next(rows)]
    idx = {k: head.index(v) for k, v in COLS.items()}
    i_code, i_nom, i_grp = head.index("alim_code"), head.index("alim_nom_fr"), head.index("alim_grp_nom_fr")
    foods = []
    for r in rows:
        r = r + [""] * (len(head) - len(r))
        code, nom = r[i_code].strip(), " ".join(r[i_nom].split())
        if not code or not nom:
            continue
        f = {"c": code, "n": nom, "g": " ".join(r[i_grp].split())}
        for k, i in idx.items():
            v = num(r[i])
            if v is not None:
                f[k] = v
        foods.append(f)
    foods.sort(key=lambda f: f["n"].lower())
    out = {
        "source": "Table de composition nutritionnelle Ciqual 2025, ANSES",
        "licence": "Licence Ouverte Etalab 2.0",
        "doi": "10.57745/RDMHWY",
        "unite": "pour 100 g",
        "foods": foods,
    }
    with open(dst, "w", encoding="utf-8") as fh:
        json.dump(out, fh, ensure_ascii=False, separators=(",", ":"))
    return len(foods)


if __name__ == "__main__":
    if len(sys.argv) != 3:
        sys.exit(__doc__)
    print(convert(sys.argv[1], sys.argv[2]), "aliments")
