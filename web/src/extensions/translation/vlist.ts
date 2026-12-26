import { h } from "../../ui/dom";

export interface VListOptions<R extends HTMLElement> {
  scroller: HTMLElement;
  create(): R;
  update(row: R, item: number): void;
  estimate(item: number): number;
}

const OVERSCAN = 400;

export class VList<R extends HTMLElement> {
  readonly el = h("div", { class: "tr-rows", attrs: { role: "list" } });
  private order: number[] = [];
  private at = new Map<number, number>();
  private known = new Map<number, number>();
  private sums = new Float64Array(1);
  private mounted = new Map<number, R>();
  private spare: R[] = [];
  private itemOf = new WeakMap<Element, number>();
  private pinned = -1;
  private frame = 0;
  private width = 0;
  private readonly sizes: ResizeObserver;

  constructor(private readonly o: VListOptions<R>) {
    this.sizes = new ResizeObserver((entries) => {
      const own = entries.find((e) => e.target === this.el);
      if (own && own.contentRect.width && own.contentRect.width !== this.width) {
        this.width = own.contentRect.width;
        this.known.clear();
        this.rebuild();
        this.settle();
        return;
      }
      if (entries.some((e) => e.target !== this.el && this.changed(e))) this.settle();
    });
    this.sizes.observe(this.el);
    o.scroller.addEventListener("scroll", this.onScroll, { passive: true });
  }

  private changed(e: ResizeObserverEntry): boolean {
    const item = this.itemOf.get(e.target);
    const size = e.borderBoxSize[0]?.blockSize ?? 0;
    return item !== undefined && size > 0 && Math.abs(size - (this.known.get(item) ?? 0)) >= 1;
  }

  private readonly onScroll = (): void => {
    if (!this.frame) this.frame = requestAnimationFrame(() => this.render());
  };

  destroy(): void {
    cancelAnimationFrame(this.frame);
    this.sizes.disconnect();
    this.o.scroller.removeEventListener("scroll", this.onScroll);
  }

  items(): readonly number[] {
    return this.order;
  }

  position(item: number): number {
    return this.at.get(item) ?? -1;
  }

  row(item: number): R | undefined {
    return this.mounted.get(item);
  }

  setOrder(order: number[]): void {
    this.order = order;
    this.at.clear();
    order.forEach((item, i) => this.at.set(item, i));
    for (const [item, row] of [...this.mounted]) if (!this.at.has(item)) this.release(item, row);
    this.rebuild();
    this.patchAll();
    this.render();
  }

  pin(item: number): void {
    this.pinned = item;
  }

  patch(item: number): void {
    const row = this.mounted.get(item);
    if (row) this.o.update(row, item);
  }

  patchAll(): void {
    for (const [item, row] of this.mounted) this.o.update(row, item);
  }

  private height(item: number): number {
    return this.known.get(item) ?? this.o.estimate(item);
  }

  private rebuild(): void {
    const n = this.order.length;
    const sums = new Float64Array(n + 1);
    for (let i = 1; i <= n; i++) {
      sums[i] = (sums[i] as number) + this.height(this.order[i - 1] as number);
      const up = i + (i & -i);
      if (up <= n) sums[up] = (sums[up] as number) + (sums[i] as number);
    }
    this.sums = sums;
  }

  private shift(i: number, by: number): void {
    for (let k = i + 1; k < this.sums.length; k += k & -k) this.sums[k] = (this.sums[k] as number) + by;
  }

  private top(i: number): number {
    let out = 0;
    for (let k = i; k > 0; k -= k & -k) out += this.sums[k] as number;
    return out;
  }

  private find(y: number): number {
    const n = this.order.length;
    let i = 0;
    let left = y;
    for (let step = 1 << Math.floor(Math.log2(Math.max(1, n))); step > 0; step >>= 1) {
      const k = i + step;
      if (k <= n && (this.sums[k] as number) <= left) {
        i = k;
        left -= this.sums[k] as number;
      }
    }
    return Math.min(i, Math.max(0, n - 1));
  }

  private release(item: number, row: R): void {
    this.mounted.delete(item);
    this.itemOf.delete(row);
    if (this.spare.length < 24 && !row.contains(document.activeElement)) this.spare.push(row);
    else {
      this.sizes.unobserve(row);
      row.remove();
    }
  }

  private park(): void {
    for (const row of this.spare) if (!row.hidden) row.hidden = true;
  }

  private measure(items: Iterable<number>): number {
    const scroll = this.o.scroller.scrollTop;
    let moved = 0;
    for (const item of items) {
      const row = this.mounted.get(item);
      if (!row) continue;
      const next = row.offsetHeight;
      const before = this.height(item);
      if (!next) continue;
      this.known.set(item, next);
      if (Math.abs(next - before) < 0.5) continue;
      const i = this.at.get(item) as number;
      if (this.top(i) + before <= scroll) moved += next - before;
      this.shift(i, next - before);
    }
    return moved;
  }

  private place(): void {
    for (const [item, row] of this.mounted) {
      const y = `translateY(${this.top(this.at.get(item) as number)}px)`;
      if (row.style.transform !== y) row.style.transform = y;
    }
    const total = `${this.top(this.order.length)}px`;
    if (this.el.style.blockSize !== total) this.el.style.blockSize = total;
  }

  private settle(): void {
    const moved = this.measure([...this.mounted.keys()]);
    this.place();
    if (moved) this.o.scroller.scrollTop += moved;
    if (!this.frame) this.frame = requestAnimationFrame(() => this.render());
  }

  render(): void {
    cancelAnimationFrame(this.frame);
    this.frame = 0;
    const view = this.o.scroller.clientHeight;
    if (!view) return;
    const n = this.order.length;
    for (let pass = 0; pass < 3; pass++) {
      const y = this.o.scroller.scrollTop;
      const from = n ? this.find(Math.max(0, y - OVERSCAN)) : 0;
      const to = n ? this.find(y + view + OVERSCAN) : -1;
      for (const [item, row] of [...this.mounted]) {
        const i = this.at.get(item) as number;
        if ((i < from || i > to) && item !== this.pinned) this.release(item, row);
      }
      const fresh: number[] = [];
      for (let i = from; i <= to; i++) {
        const item = this.order[i] as number;
        if (this.mounted.has(item)) continue;
        const old = this.spare.pop();
        const row = old ?? this.o.create();
        this.mounted.set(item, row);
        this.itemOf.set(row, item);
        this.o.update(row, item);
        if (!old) {
          this.el.append(row);
          this.sizes.observe(row);
        } else if (old.hidden) old.hidden = false;
        fresh.push(item);
      }
      this.park();
      if (!fresh.length) {
        this.place();
        return;
      }
      const moved = this.measure(fresh);
      this.place();
      if (moved) this.o.scroller.scrollTop += moved;
    }
  }

  reveal(item: number, centre = false): void {
    const i = this.at.get(item);
    if (i === undefined) return;
    const box = this.o.scroller;
    for (let pass = 0; pass < 3; pass++) {
      const top = this.top(i);
      const bottom = top + this.height(item);
      const pad = Math.min(96, box.clientHeight / 5);
      let to = box.scrollTop;
      if (centre || bottom - top > box.clientHeight - 2 * pad) to = top - Math.max(pad, (box.clientHeight - (bottom - top)) / 2);
      else if (top - pad < box.scrollTop) to = top - pad;
      else if (bottom + pad > box.scrollTop + box.clientHeight) to = bottom + pad - box.clientHeight;
      to = Math.max(0, Math.round(to));
      if (Math.abs(to - box.scrollTop) > 1) box.scrollTop = to;
      this.render();
      if (this.top(i) === top) return;
    }
  }
}
