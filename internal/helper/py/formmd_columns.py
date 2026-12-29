from collections import Counter
from unicodedata import normalize

STEP = 2.0
NARROWEST = 10.0


def _side(item, mid):
    if item[0] == "line":
        x0, x1 = item[3]["x0"], item[3]["x1"]
    else:
        block, x0 = item[3], item[2]
        if block.get("type") == "table":
            wide = sum(block.get("columns") or [])
        else:
            wide = sum(float(r.get("width") or 0) for r in block.get("content") or [] if isinstance(r, dict))
        x1 = x0 + wide
    if x1 <= mid + 6:
        return "left"
    return "right" if x0 >= mid - 6 else "wide"


def find_gutter(groups, page_width):
    if len(groups) < 10:
        return None
    spans = [(min(c["x0"] for c in g), max(c["x1"] for c in g), min(c["top"] for c in g), max(c["bottom"] for c in g), g) for g in groups]
    lo, hi = page_width * 0.3, page_width * 0.7
    best, start = None, None
    for k in range(int((hi - lo) / STEP) + 2):
        x = lo + k * STEP
        crossing = sum(1 for *_, g in spans if any(c["x0"] < x + STEP and c["x1"] > x for c in g)) if x < hi else len(spans)
        if crossing <= 0.3 * len(spans):
            start = x if start is None else start
        elif start is not None:
            if x - start >= NARROWEST and (best is None or x - start > best[1] - best[0]):
                best = (start, x)
            start = None
    if best is None:
        return None
    count, left, right = Counter(), [], []
    for x0, x1, top, bottom, g in spans:
        l, r = any(c["x1"] <= best[0] + STEP for c in g), any(c["x0"] >= best[1] - STEP for c in g)
        if l and r:
            count["both"] += 1
        elif l:
            left.append((top, bottom))
        elif r:
            right.append((top, bottom))
    if count["both"] >= 6:
        return best
    if len(left) < 5 or len(right) < 5:
        return None
    a, b = max(min(t for t, _ in left), min(t for t, _ in right)), min(max(e for _, e in left), max(e for _, e in right))
    beside = min(sum(1 for t, e in side if t >= a - 2 and e <= b + 2) for side in (left, right))
    return best if beside >= 4 else None


def _trim(group):
    group = sorted(group, key=lambda c: c["x0"])
    while group and group[-1]["text"].isspace():
        group.pop()
    for c in group:
        if any("\ufb00" <= x <= "\ufb06" for x in c["text"]):
            c["text"] = normalize("NFKC", c["text"])
    return group


def split_groups(groups, gutter):
    return [g for g in map(_trim, _split(groups, gutter)) if g]


def _split(groups, gutter):
    if not gutter:
        return groups
    out = []
    for g in groups:
        middle = sum(gutter) / 2
        inked = [c for c in g if c["text"].strip()]
        if any(c["x0"] < gutter[1] - STEP and c["x1"] > gutter[0] + STEP for c in inked):
            out.append(g)
            continue
        sides = ([c for c in g if (c["x0"] + c["x1"]) / 2 < middle], [c for c in g if (c["x0"] + c["x1"]) / 2 >= middle])
        out.extend(side for side in sides if any(c["text"].strip() for c in side))
    return out


def _spacing(lines):
    gaps = []
    for a, b in zip(lines, lines[1:]):
        tall = a["bottom"] - a["top"]
        gap = b["top"] - a["bottom"]
        if abs(tall - (b["bottom"] - b["top"])) < 1 and -0.2 * tall < gap < 1.5 * tall:
            gaps.append(gap)
    gaps.sort()
    for v in gaps:
        if sum(1 for g in gaps if v <= g <= v + 1) >= max(3, 0.2 * len(gaps)):
            return v
    return None


class Page:
    mid = None
    bounds = {}
    spacing = None


def order_items(items, gutter):
    out = _order(items, gutter)
    lines = [i[3] for i in out if i[0] == "line"]
    Page.mid, Page.spacing, Page.bounds = gutter, _spacing(lines), {}
    if gutter is not None:
        for side in ("left", "right"):
            mine = [i[3] for i in out if i[0] == "line" and _side(i, gutter) == side]
            if mine:
                Page.bounds[side] = (min(ln["x0"] for ln in mine), max(ln["x1"] for ln in mine))
    return out


def _order(items, gutter):
    plain = sorted(items, key=lambda i: (round(i[1], 0), i[2]))
    if gutter is None:
        return plain
    out, held = [], {"left": [], "right": []}

    def turn():
        for side in held.values():
            out.extend(sorted(side, key=lambda i: i[1]))
            side.clear()

    for item in plain:
        side = _side(item, gutter)
        if side == "wide":
            turn()
            out.append(item)
        else:
            held[side].append(item)
    turn()
    return out


def use():
    from app.services.printing import pdfimport
    from app.services.printing.reader import BULLET_RE, END_RE, NUMBER_RE, line_stats

    class Importer(pdfimport.Importer):
        seen = None
        side = "wide"
        whole = (0.0, 0.0, 0.0)

        def feed(self, ln, prev):
            if self.seen != self.page:
                self.seen, self.side, self.whole = self.page, "wide", (self.left, self.right, self.width)
            side = "wide" if Page.mid is None else _side(("line", ln["top"], ln["x0"], ln), Page.mid)
            if side != self.side:
                self.flush()
                self.jump = prev is not None and {side, self.side} == {"left", "right"}
                self.side, prev = side, None
                self.left, self.right, self.width = self.whole
                if side in Page.bounds:
                    self.left, self.right = Page.bounds[side]
                    self.width = self.left + self.right
            if prev is not None and self.ends(ln, prev):
                self.flush()
            self.buffer.append(ln)

        def ends(self, ln, prev):
            size, bold = line_stats(ln)
            before, was_bold = line_stats(prev)
            lead = max(before, size, 1)
            gap, shift = ln["top"] - prev["bottom"], ln["x0"] - prev["x0"]
            if ln["top"] < prev["top"] - 2:
                self.jump = True
                return True
            most = 0.55 * lead if Page.spacing is None else max(Page.spacing, 0) + 0.3 * lead
            if gap > most or abs(size - before) > 0.9 or (bold != was_bold and (self.levels.get(size) or self.levels.get(before))):
                return True
            short, stopped = prev["x1"] < self.right - 0.18 * (self.right - self.left), bool(END_RE.search(prev["text"]))
            if BULLET_RE.match(ln["text"]) or (NUMBER_RE.match(ln["text"]) and shift <= 8 and (short or stopped)):
                return True
            if shift > 8 and prev["x1"] < self.right - 40:
                return True
            return short and stopped

    pdfimport.Importer = Importer
    pdfimport.split_groups = split_groups
    pdfimport.find_gutter = find_gutter
    pdfimport.order_items = order_items
