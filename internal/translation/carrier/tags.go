package carrier

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var tagIn = regexp.MustCompile(`\{(\d{1,4})\}`)

type tagMap struct {
	atoms map[int]int
	opens map[int]int
	shuts map[int]int
	pairs map[int][]int
	order []int
}

func webLink(h string) bool {
	h = strings.ToLower(h)
	return strings.HasPrefix(h, "http://") || strings.HasPrefix(h, "https://") || strings.HasPrefix(h, "mailto:")
}

func seen(marks map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range marks {
		if k != "link" || webLink(v) {
			out[k] = v
		}
	}
	return out
}

func markKey(marks map[string]string) string {
	list := make([]string, 0, len(marks))
	for k, v := range marks {
		if k == "link" {
			k += "=" + strings.TrimSuffix(v, "/")
		}
		list = append(list, k)
	}
	sort.Strings(list)
	return strings.Join(list, " ")
}

func (s Slot) look() string {
	if h := s.Marks["link"]; h != "" && !webLink(h) {
		return s.Look + "\x00" + h
	}
	return s.Look
}

func (u *Unit) usual() map[string]int {
	size := map[string]map[string]int{}
	at := map[string]map[string]int{}
	for i, s := range u.Slots {
		if s.Atom != "" {
			continue
		}
		k, l := markKey(seen(s.Marks)), s.look()
		if size[k] == nil {
			size[k], at[k] = map[string]int{}, map[string]int{}
		}
		if _, ok := at[k][l]; !ok {
			at[k][l] = i
		}
		size[k][l] += len(s.Text)
	}
	out := map[string]int{}
	for k, looks := range size {
		best := -1
		for l, n := range looks {
			i := at[k][l]
			if best < 0 || n > size[k][u.Slots[best].look()] || n == size[k][u.Slots[best].look()] && i < best {
				best = i
			}
		}
		out[k] = best
	}
	return out
}

func (u *Unit) Runs() ([]Run, *tagMap) {
	m := &tagMap{atoms: map[int]int{}, opens: map[int]int{}, shuts: map[int]int{}, pairs: map[int][]int{}}
	next := 1
	for _, s := range u.Slots {
		for _, x := range tagIn.FindAllStringSubmatch(s.Text, -1) {
			next = max(next, number(x[1])+1)
		}
	}
	usual := u.usual()
	var out []Run
	open := 0
	mark := func(marks map[string]string) int {
		n := next
		next++
		m.order = append(m.order, n)
		out = append(out, Run{Text: "{" + strconv.Itoa(n) + "}", Marks: marks})
		return n
	}
	var last Slot
	shut := func() {
		if open > 0 {
			m.shuts[mark(seen(last.Marks))] = open
			open = 0
		}
	}
	for i, s := range u.Slots {
		if s.Atom != "" {
			shut()
			if s.Atom == Break {
				out = append(out, Run{Break: true})
			} else {
				m.atoms[mark(nil)] = i
			}
			continue
		}
		marks := seen(s.Marks)
		odd := u.Slots[usual[markKey(marks)]].look() != s.look() && strings.TrimSpace(s.Text) != ""
		if open > 0 && (!odd || last.look() != s.look()) {
			shut()
		}
		if odd && open == 0 {
			open = mark(marks)
			m.opens[open] = i
		}
		if open > 0 {
			m.pairs[open] = append(m.pairs[open], i)
		}
		out = append(out, Run{Text: s.Text, Marks: marks})
		last = s
	}
	shut()
	return out, m
}

func (u *Unit) Pieces(runs []Run) (out []Piece, lost int) {
	_, m := u.Runs()
	usual := u.usual()
	var breaks []int
	for i, s := range u.Slots {
		if s.Atom == Break {
			breaks = append(breaks, i)
		}
	}
	placed := map[int]bool{}
	in, line := 0, 0
	pick := func(marks map[string]string) int {
		want := markKey(marks)
		best, score := -1, -1<<30
		try := func(i int) {
			have := seen(u.Slots[i].Marks)
			n := 0
			for k := range have {
				if marks[k] != "" {
					n += 2
				} else {
					n--
				}
			}
			if have["link"] != "" && marks["link"] == "" {
				n -= 10
			}
			if n > score {
				best, score = i, n
			}
		}
		if in > 0 {
			for _, i := range m.pairs[in] {
				if markKey(seen(u.Slots[i].Marks)) == want {
					return i
				}
			}
			for _, i := range m.pairs[in] {
				try(i)
			}
		} else {
			if i, ok := usual[want]; ok {
				return i
			}
			for i, s := range u.Slots {
				if s.Atom == "" {
					try(i)
				}
			}
		}
		lost++
		return best
	}
	put := func(text string, marks map[string]string) {
		if text == "" {
			return
		}
		i := pick(marks)
		if i < 0 {
			return
		}
		if n := len(out) - 1; n >= 0 && out[n].Slot == i {
			out[n].Text += text
			return
		}
		out = append(out, Piece{Text: text, Slot: i})
	}
	for _, r := range runs {
		if r.Break {
			if len(breaks) == 0 {
				put(" ", nil)
				continue
			}
			out = append(out, Piece{Slot: breaks[min(line, len(breaks)-1)]})
			line++
			continue
		}
		last := 0
		for _, x := range tagIn.FindAllStringSubmatchIndex(r.Text, -1) {
			n := number(r.Text[x[2]:x[3]])
			atom, isAtom := m.atoms[n]
			_, opens := m.opens[n]
			pair, shuts := m.shuts[n]
			if !isAtom && !opens && !shuts {
				continue
			}
			put(r.Text[last:x[0]], r.Marks)
			last = x[1]
			switch {
			case isAtom && !placed[atom]:
				placed[atom] = true
				out = append(out, Piece{Slot: atom})
			case opens:
				in = n
			case shuts && in == pair:
				in = 0
			}
		}
		put(r.Text[last:], r.Marks)
	}
	for _, n := range m.order {
		if i, ok := m.atoms[n]; ok && !placed[i] {
			out = append(out, Piece{Slot: i})
			lost++
		}
	}
	return out, lost
}

func (u *Unit) Shown(pieces []Piece) (runs []Run, left []string) {
	for _, p := range pieces {
		s := u.Slots[p.Slot]
		switch s.Atom {
		case "":
			runs = append(runs, Run{Text: p.Text, Marks: seen(s.Marks)})
		case Break:
			runs = append(runs, Run{Break: true})
		case "tab":
			runs = append(runs, Run{Text: "\t"})
		case "picture", "note", "formula", "comment", "shape", "field", "deleted":
			left = append(left, s.Atom)
		default:
			runs = append(runs, Run{Text: s.Atom})
		}
	}
	return runs, left
}
