package carrier

import (
	"encoding/base64"
	"regexp"
	"strings"
)

var (
	mdSigns = regexp.MustCompile("([\\\\`*_\\[\\]<>|~])")
	mdStart = regexp.MustCompile(`^(\s*)([#+-]|\d+[.)])(\s)`)
	mdFence = regexp.MustCompile("`{3,}")
)

func runsMD(runs []Run, cell bool) string {
	var b strings.Builder
	for _, r := range runs {
		switch {
		case r.Break && cell:
			b.WriteString("<br>")
		case r.Break:
			b.WriteString("\\\n")
		case r.Math:
			b.WriteString("$" + r.Text + "$")
		case r.Marks["code"] != "" && !strings.Contains(r.Text, "`"):
			b.WriteString("`" + r.Text + "`")
		default:
			core := strings.TrimSpace(r.Text)
			if core == "" {
				b.WriteString(r.Text)
				continue
			}
			lead, tail := r.Text[:strings.Index(r.Text, core)], r.Text[strings.Index(r.Text, core)+len(core):]
			s := mdSigns.ReplaceAllString(core, `\$1`)
			for _, x := range []struct{ mark, sign string }{{"em", "*"}, {"strong", "**"}, {"strike", "~~"}} {
				if r.Marks[x.mark] != "" {
					s = x.sign + s + x.sign
				}
			}
			if h := r.Marks["link"]; h != "" {
				s = "[" + s + "](" + strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29", "<", "%3C", ">", "%3E").Replace(h) + ")"
			}
			b.WriteString(lead + s + tail)
		}
	}
	return b.String()
}

func (p Paper) md() []byte {
	var b strings.Builder
	var c counter
	last := Block{}
	for _, x := range p.Blocks {
		count := c.next(x)
		if b.Len() > 0 && !(last.Kind == Item && x.Kind == Item && (last.List == x.List || x.Level > last.Level)) {
			b.WriteByte('\n')
		}
		last = x
		line := mdStart.ReplaceAllString(runsMD(x.Runs, false), `$1\$2$3`)
		switch x.Kind {
		case NewDoc:
			b.WriteString("---")
		case Head:
			b.WriteString(strings.Repeat("#", max(1, min(6, x.Level))) + " " + strings.ReplaceAll(line, "\\\n", " "))
		case Quote:
			b.WriteString("> " + strings.ReplaceAll(line, "\n", "\n> "))
		case Code:
			text, fence := words(x.Runs), "```"
			for _, f := range mdFence.FindAllString(text, -1) {
				if len(f) >= len(fence) {
					fence = f + "`"
				}
			}
			b.WriteString(fence + "\n" + text + "\n" + fence)
		case Item:
			mark := map[string]string{"number": count + " ", "check": "- [ ] "}[x.List]
			if mark == "" {
				mark = "- "
			}
			if x.List == "check" && x.Checked {
				mark = "- [x] "
			}
			pad := strings.Repeat("    ", x.Level)
			b.WriteString(pad + mark + strings.ReplaceAll(line, "\n", "\n"+pad+"  "))
		case Rule:
			b.WriteString("---")
		case Figure:
			b.WriteString("![" + mdSigns.ReplaceAllString(x.Picture.Alt, `\$1`) + "](data:" + x.Picture.Type + ";base64," + base64.StdEncoding.EncodeToString(x.Picture.Data) + ")")
		case Table:
			columns := 1
			for _, r := range x.Rows {
				n := 0
				for _, c := range r {
					n += max(1, c.Span)
				}
				columns = max(columns, n)
			}
			for i, r := range x.Rows {
				used := 0
				for _, c := range r {
					b.WriteString("| " + runsMD(c.Runs, true) + " " + strings.Repeat("| ", max(0, c.Span-1)))
					used += max(1, c.Span)
				}
				b.WriteString(strings.Repeat("| ", columns-used) + "|\n")
				if i == 0 {
					b.WriteString(strings.Repeat("| --- ", columns) + "|\n")
				}
			}
			continue
		default:
			b.WriteString(line)
		}
		b.WriteByte('\n')
	}
	return []byte(b.String())
}
