import json
import logging
import sys
import warnings
from pathlib import Path

warnings.filterwarnings("ignore")
logging.disable(logging.CRITICAL)

EAST = {"ja": "noto-sans-jp", "ko": "noto-sans-kr", "zh": "noto-sans-sc", "zh-hant": "noto-sans-tc", "zh-tw": "noto-sans-tc", "zh-hk": "noto-sans-tc", "zh-mo": "noto-sans-tc"}
SUBSET = {"noto-sans-jp": "japanese", "noto-sans-kr": "korean", "noto-sans-sc": "chinese-simplified", "noto-sans-tc": "chinese-traditional"}
FACES = {"regular": 400, "bold": 700, "italic": 400, "boldItalic": 700}


class Refused(Exception):
    pass


def east(lang):
    parts = lang.lower().split("-")
    return EAST.get("-".join(parts[:2])) or EAST.get(parts[0])


def chain_of(folder, subset, weights):
    import io

    from reportlab.pdfbase import pdfmetrics
    from reportlab.pdfbase.ttfonts import TTFont

    from app.services.printing import fonts

    for weight in weights:
        name = f"{folder}-{weight}"
        found = [p for r in fonts.font_roots() for p in [r / folder / "files" / f"{folder}-{subset}-{weight}-normal.woff"] if p.is_file()]
        if not found:
            raise Refused("The fonts for this language are missing. Remove file conversion in Settings and install it again.")
        font = TTFont(name, io.BytesIO(fonts.woff_to_ttf(found[0].read_bytes())))
        font.face.name = name.encode("latin-1")
        pdfmetrics.registerFont(font)
    thin, thick = f"{folder}-{weights[0]}", f"{folder}-{weights[-1]}"
    for name in {thin, thick}:
        pdfmetrics.registerFontFamily(name, normal=thin, bold=thick, italic=thin, boldItalic=thick)
    return {face: thick if weight == 700 else thin for face, weight in FACES.items()}


def add_fonts(folder):
    from reportlab.lib import styles

    from app.services.printing import fonts, references, writer

    chains = [chain_of(folder, SUBSET[folder], (400, 700))] if folder else []
    chains += [chain_of(name, "symbols", (400,)) for name in ("noto-sans-symbols-2", "noto-sans-symbols")]
    plain = fonts.family

    def family(name):
        got = plain(name)
        if chains[0] not in got.fallbacks:
            got.fallbacks = [*got.fallbacks, *chains]
            got.bundled = True
        return got

    fonts.family = family
    if not folder:
        return

    class Style(styles.ParagraphStyle):
        def __init__(self, name, parent=None, **kw):
            kw.setdefault("wordWrap", "CJK")
            super().__init__(name, parent, **kw)

    writer.ParagraphStyle = references.ParagraphStyle = Style


def load(source, name):
    from app.services import exchange, printing

    data = source.read_bytes()
    notes = []
    if name.lower().endswith(".pdf"):
        import formmd_columns

        formmd_columns.use()
        doc, media, info = printing.pdf_to_document(data, name)
        notes = [str(x) for x in info.get("notes") or []]
        if not text_in(doc):
            raise Refused("This PDF holds only pictures of pages, with no text in it. Make the text searchable with a scanning program first.")
        return doc, media, notes
    doc, media = exchange.read(name, data, notes)
    return doc, media, notes


def letters(value):
    if isinstance(value, dict):
        if isinstance(value.get("text"), str):
            yield from (c for c in value["text"] if c.isalpha())
        for v in value.values():
            yield from letters(v)
    elif isinstance(value, list):
        for v in value:
            yield from letters(v)


def check_letters(doc):
    from collections import Counter

    from app.services.printing import fonts

    seen = Counter(letters(doc))
    known = fonts.family("Inter")
    missing = sum(n for c, n in seen.items() if known.covers(c) is None)
    if missing * 20 > sum(seen.values()):
        raise Refused("A PDF in this writing system cannot be made here. Save the file as Word, open it and print it to PDF.")


def text_in(value):
    if isinstance(value, dict):
        return bool(isinstance(value.get("text"), str) and value["text"].strip()) or any(text_in(v) for v in value.values())
    return isinstance(value, list) and any(text_in(v) for v in value)


def main():
    source, name, target, form, lang = Path(sys.argv[1]), sys.argv[2], Path(sys.argv[3]), sys.argv[4], sys.argv[5]
    from app.services import exchange, package, printing
    from app.services.exchange import Unsupported
    from app.services.model import InvalidDocument

    try:
        doc, media, notes = load(source, name)
        if lang:
            doc.setdefault("meta", {})["language"] = lang
        if form == "ftxt":
            data = package.pack(doc, media)
        elif form == "pdf":
            add_fonts(east(lang) if lang else None)
            check_letters(doc)
            data, info = printing.render_pdf(doc, media)
            notes += [str(x) for x in info.get("warnings") or []]
        else:
            data = exchange.export(doc, media, form)[0]
        target.write_bytes(data)
        out = {"ok": True, "notes": list(dict.fromkeys(notes))[:20]}
    except (Refused, Unsupported, InvalidDocument, ValueError) as err:
        out = {"ok": False, "error": str(err)[:500]}
    sys.stdout.write(json.dumps(out) + "\n")


if __name__ == "__main__":
    main()
