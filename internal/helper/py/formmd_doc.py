import struct

FIRST = 0xF0000
JPEG, PNG, DIB, TIFF, JPEG_CMYK = 0xF01D, 0xF01E, 0xF01F, 0xF029, 0xF02A
TWO_IDS = {0x46B, 0x6E3, 0x6E1, 0x7A9, 0x6E5}
NEST = 64


def records(data, at=0, end=None, depth=0):
    end = len(data) if end is None else min(end, len(data))
    while at + 8 <= end:
        head, kind, size = struct.unpack_from("<HHI", data, at)
        start, stop = at + 8, min(at + 8 + size, end)
        yield kind, head >> 4, start, stop
        if head & 0xF == 0xF and depth < NEST:
            yield from records(data, start, stop, depth + 1)
        at = stop


def bitmap(data):
    if len(data) < 40:
        return None
    size, _, _, _, bits, packing = struct.unpack_from("<IiiHHI", data)
    colours = struct.unpack_from("<I", data, 32)[0] or (1 << bits if bits <= 8 else 0)
    offset = 14 + size + colours * 4 + (12 if packing == 3 and size == 40 else 0)
    return b"BM" + struct.pack("<IHHI", 14 + len(data), 0, 0, offset) + data


def blip(data, kind, inst, start, stop):
    if kind not in (JPEG, PNG, DIB, TIFF, JPEG_CMYK):
        return None
    body = data[start + (33 if inst in TWO_IDS else 17):stop]
    return bitmap(body) if kind == DIB else body or None


def first_blip(data, at, end=None):
    for kind, inst, start, stop in records(data, at, end):
        if kind == 0xF007:
            inner = start + 36 + (data[start + 33] if start + 33 < stop else 0)
            got = first_blip(data, inner, stop) if inner < stop else None
        else:
            got = blip(data, kind, inst, start, stop)
        if got:
            return got
    return None


def in_line(reader, at):
    data = reader.data_stream
    if at < 0 or at + 68 > len(data):
        return None
    size, header, mapping = struct.unpack_from("<IHh", data, at)
    wide, high, across, down = struct.unpack_from("<hhHH", data, at + 28)
    start, end = at + header, at + size
    if mapping == 0x66 and start < len(data):
        start += 1 + data[start]
    got = first_blip(data, start, end)
    return got and (got, wide * (across or 1000) / 20000, high * (down or 1000) / 20000)


def floating(reader):
    at, size = reader.pair(50)
    table = reader.table[at:at + size]
    if len(table) < 8:
        return {}
    group = 8 + struct.unpack_from("<I", table, 4)[0]
    store = []
    for kind, _, start, stop in records(table, 0, group):
        if kind == 0xF007 and stop - start >= 36:
            store.append((start, stop, struct.unpack_from("<I", table, start + 28)[0]))
    pictures, at = {}, group
    while at + 9 <= len(table):
        end = at + 9 + struct.unpack_from("<I", table, at + 5)[0]
        shape = 0
        for kind, count, start, stop in records(table, at + 1, end):
            if kind == 0xF00A and stop - start >= 4:
                shape = struct.unpack_from("<I", table, start)[0]
            elif kind == 0xF00B and shape:
                for k in range(min(count, (stop - start) // 6)):
                    name, value = struct.unpack_from("<HI", table, start + k * 6)
                    if name & 0x3FFF == 0x104 and 0 < value <= len(store):
                        a, z, delay = store[value - 1]
                        got = first_blip(table, a - 8, z) or (first_blip(reader.wd, delay, delay + 8 + picture_size(reader.wd, delay)) if 0 < delay < len(reader.wd) else None)
                        if got:
                            pictures[shape] = got
        at = end
    found = {}
    cps, items = reader.plc(40, 26)
    for cp, item in zip(cps, items):
        shape, left, top, right, bottom = struct.unpack_from("<Iiiii", item)
        if shape in pictures:
            found[cp] = (pictures[shape], (right - left) / 20, (bottom - top) / 20)
    return found


def picture_size(data, at):
    return struct.unpack_from("<I", data, at + 4)[0] if at + 8 <= len(data) else 0


def pictures_of(reader, sprms):
    total = reader.ccp["text"]
    text = reader.text[:total]
    found = {}
    if "\x01" in text and reader.data_stream:
        for start, end, group in reader.char_runs():
            if start >= total or "\x01" not in text[start:end]:
                continue
            at = next((struct.unpack_from("<i", value)[0] for op, value in sprms(group) if op == 0x6A03 and len(value) >= 4), None)
            got = in_line(reader, at) if at is not None else None
            if got:
                found[start + text[start:end].index("\x01")] = got
    if "\x08" in text:
        found.update({cp: got for cp, got in floating(reader).items() if cp < total and text[cp] == "\x08"})
    return found


def place(value, runs, placed):
    if isinstance(value, dict):
        content = value.get("content")
        if isinstance(content, list):
            value["content"] = split(content, runs, placed)
        for inner in value.values():
            place(inner, runs, placed)
    elif isinstance(value, list):
        for inner in value:
            place(inner, runs, placed)


def split(content, runs, placed):
    out = []
    for run in content:
        text = run.get("text") if run.get("type") == "text" else None
        if not text or not any(c in runs for c in text):
            out.append(run)
            continue
        buffer = ""
        for c in text:
            if c not in runs:
                buffer += c
                continue
            if buffer:
                out.append({**run, "text": buffer})
            out.append(dict(runs[c]))
            placed.add(c)
            buffer = ""
        if buffer:
            out.append({**run, "text": buffer})
    return out


def use():
    from app.services.exchange import doc_in

    build, left_out, read_text = doc_in.Reader.build_blocks, doc_in.left_out, doc_in.Reader.read_text

    def sane(self):
        if sum(self.ccp.values()) > len(self.wd):
            raise doc_in.common.Unsupported(f"{self.name}: the document is damaged.")
        read_text(self)

    def build_blocks(self, b, text, *rest):
        self.kept = {"\x01": 0, "\x08": 0}
        try:
            found = pictures_of(self, doc_in.sprms)
        except (struct.error, IndexError, ValueError):
            found = {}
        letters, runs, kinds = list(text), {}, {}
        widest = b.body_width()
        for k, (cp, (data, width, height)) in enumerate(sorted(found.items())):
            if width > widest > 0:
                width, height = widest, height * widest / width
            run = b.image(data, width if width > 1 else None, height if height > 1 else None)
            if run:
                mark = chr(FIRST + k)
                kinds[mark], runs[mark], letters[cp] = letters[cp], run, mark
        blocks = build(self, b, "".join(letters), *rest)
        placed = set()
        place(blocks, runs, placed)
        for mark in placed:
            self.kept[kinds[mark]] += 1
        return blocks

    def counted(reader):
        out, kept = left_out(reader), getattr(reader, "kept", {})
        out["picture"] = max(0, out["picture"] - kept.get("\x01", 0))
        out["shape"] = max(0, out["shape"] - kept.get("\x08", 0))
        return out

    doc_in.Reader.build_blocks, doc_in.left_out, doc_in.Reader.read_text = build_blocks, counted, sane
