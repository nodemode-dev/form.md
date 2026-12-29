package meeting

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/xml"
	"html"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/ids"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
)

const maxOfficial = 20000

type Official struct {
	Start int64
	End   int64
	Name  string
	Text  string
}

var (
	cueTime   = regexp.MustCompile(`^(?:(\d+):)?(\d{1,2}):(\d{2})[.,](\d{1,3})\s*-->\s*(?:(\d+):)?(\d{1,2}):(\d{2})[.,](\d{1,3})`)
	voiceTag  = regexp.MustCompile(`(?s)<v(?:\.[^ >]*)?\s+([^>]+)>(.*?)(?:</v>|$)`)
	anyTag    = regexp.MustCompile(`<[^>]+>`)
	namedText = regexp.MustCompile(`^([^:\n]{1,60}):\s+(\S.*)$`)
	savedHead = regexp.MustCompile(`^\[(.{1,80})\]\s+(\d{1,2}):(\d{2}):(\d{2})\s*$`)
	wordHead  = regexp.MustCompile(`^(.{1,80}?)\s{1,}(?:(\d+):)?(\d{1,2}):(\d{2})\s*$`)
	aloneTime = regexp.MustCompile(`^(\d{1,2}):(\d{2}):(\d{2})\s*$`)
)

func ms(h, m, s, f string) int64 {
	n := func(v string) int64 { x, _ := strconv.ParseInt("0"+v, 10, 64); return x }
	for len(f) > 0 && len(f) < 3 {
		f += "0"
	}
	return ((n(h)*60+n(m))*60+n(s))*1000 + n(f)
}

func docxText(data []byte) (string, bool) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", false
	}
	for _, f := range z.File {
		if f.Name != "word/document.xml" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return "", false
		}
		defer r.Close()
		var b strings.Builder
		d := xml.NewDecoder(io.LimitReader(r, 64<<20))
		in := false
		for {
			tok, err := d.Token()
			if err != nil {
				break
			}
			switch x := tok.(type) {
			case xml.StartElement:
				switch x.Name.Local {
				case "t":
					in = true
				case "br", "cr":
					b.WriteByte('\n')
				case "tab":
					b.WriteByte(' ')
				}
			case xml.EndElement:
				switch x.Name.Local {
				case "t":
					in = false
				case "p":
					b.WriteByte('\n')
				}
			case xml.CharData:
				if in {
					b.Write(x)
				}
			}
		}
		return b.String(), true
	}
	return "", false
}

func ParseTranscript(data []byte) []Official {
	if bytes.HasPrefix(data, []byte("PK")) {
		text, ok := docxText(data)
		if !ok {
			return nil
		}
		data = []byte(text)
	}
	if !utf8.Valid(data) {
		return nil
	}
	text := strings.ReplaceAll(strings.TrimPrefix(string(data), "\uFEFF"), "\r\n", "\n")
	rows := strings.Split(text, "\n")
	var out []Official
	if strings.Contains(text, "-->") {
		out = cues(rows)
	} else {
		out = headed(rows)
	}
	for i := range out {
		out[i].Name, out[i].Text = clip(html.UnescapeString(out[i].Name), maxName), clip(html.UnescapeString(out[i].Text), maxText)
	}
	out = slices.DeleteFunc(out, func(o Official) bool { return o.Text == "" })
	if len(out) > maxOfficial {
		out = out[:maxOfficial]
	}
	return out
}

func cues(rows []string) []Official {
	var out []Official
	for i := 0; i < len(rows); i++ {
		m := cueTime.FindStringSubmatch(strings.TrimSpace(rows[i]))
		if m == nil {
			continue
		}
		var body []string
		for i+1 < len(rows) && strings.TrimSpace(rows[i+1]) != "" && !strings.Contains(rows[i+1], "-->") {
			i++
			body = append(body, rows[i])
		}
		o := Official{Start: ms(m[1], m[2], m[3], m[4]), End: ms(m[5], m[6], m[7], m[8])}
		all := strings.Join(body, "\n")
		if v := voiceTag.FindAllStringSubmatch(all, -1); v != nil {
			for _, x := range v {
				o.Name, o.Text = x[1], anyTag.ReplaceAllString(x[2], "")
				out = append(out, o)
			}
			continue
		}
		o.Text = anyTag.ReplaceAllString(strings.Join(body, " "), "")
		if n := namedText.FindStringSubmatch(o.Text); n != nil {
			o.Name, o.Text = n[1], n[2]
		}
		out = append(out, o)
	}
	return out
}

func headed(rows []string) []Official {
	var out []Official
	first, clockTime := int64(-1), false
	at, chunk := int64(0), false
	for _, raw := range rows {
		row := strings.TrimSpace(raw)
		if row == "" {
			continue
		}
		if m := savedHead.FindStringSubmatch(row); m != nil {
			t := ms(m[2], m[3], m[4], "")
			if first < 0 {
				first, clockTime = t, true
			}
			out = append(out, Official{Start: t - first, Name: m[1]})
			continue
		}
		if m := aloneTime.FindStringSubmatch(row); m != nil {
			at, chunk = ms(m[1], m[2], m[3], ""), true
			continue
		}
		if m := wordHead.FindStringSubmatch(row); m != nil && !chunk && !strings.Contains(m[1], ": ") {
			t := ms(m[2], m[3], m[4], "")
			if n := len(out); n == 0 || t >= out[n-1].Start {
				out = append(out, Official{Start: t, Name: m[1]})
				continue
			}
		}
		if chunk {
			if m := namedText.FindStringSubmatch(row); m != nil {
				if n := len(out); n > 0 && out[n-1].Start >= at {
					at = out[n-1].Start + int64(len(strings.Fields(out[n-1].Text)))*400
				}
				out = append(out, Official{Start: at, Name: m[1], Text: m[2]})
				continue
			}
		}
		if n := len(out); n > 0 {
			out[n-1].Text = strings.TrimSpace(out[n-1].Text + " " + row)
		}
	}
	_ = clockTime
	for i := range out {
		length := int64(len(strings.Fields(out[i].Text)))*400 + 500
		out[i].End = out[i].Start + length
		if i+1 < len(out) && out[i+1].Start > out[i].Start {
			out[i].End = min(out[i].End, out[i+1].Start)
		}
	}
	return out
}

func shift(lines []Line, list []Official) (int64, bool) {
	var found []int64
	for _, l := range lines {
		if len(wordsOf(l.Text)) < 4 {
			continue
		}
		best, at := 0.0, int64(0)
		for _, o := range list {
			if len(wordsOf(o.Text)) < 4 {
				continue
			}
			if score := min(within(l.Text, o.Text), 1) + within(o.Text, l.Text); score > best {
				best, at = score, l.Start-o.Start
			}
		}
		if best >= 1.2 {
			found = append(found, at)
		}
	}
	if len(found) == 0 {
		return 0, false
	}
	slices.Sort(found)
	size, start := 0, 0
	for i, j := 0, 0; i < len(found); i++ {
		for found[i]-found[j] > 5000 {
			j++
		}
		if i-j+1 > size {
			size, start = i-j+1, j
		}
	}
	if size*3 < len(found) && size < 3 {
		return 0, false
	}
	return found[start+size/2], true
}

func (s *Service) Apply(ctx context.Context, p *policy.Principal, id string, list []Official, from string) (*View, error) {
	m, err := s.open(ctx, p, id, true)
	if err != nil {
		return nil, err
	}
	if m.State != StateDone && m.State != StateFailed {
		return nil, httpx.Fail(http.StatusConflict, "meeting_open", "wait until the transcript is ready")
	}
	if len(list) == 0 {
		return nil, bad("no_transcript", "that file does not hold a transcript form.md can read")
	}
	lines, err := s.lines(ctx, s.Store.R, id, 0)
	if err != nil {
		return nil, err
	}
	by := int64(0)
	if len(lines) > 0 {
		var ok bool
		if by, ok = shift(lines, list); !ok {
			return nil, httpx.Fail(http.StatusConflict, "other_meeting", "the words in that transcript do not match this meeting, so nothing was changed")
		}
		if !slices.ContainsFunc(list, func(o Official) bool { return o.Name != "" }) {
			return nil, bad("no_names", "that transcript does not say who spoke, so there is nothing to add")
		}
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		rev, err := bump(ctx, tx, id, true)
		if err != nil {
			return err
		}
		have, err := s.speakers(ctx, tx, id)
		if err != nil {
			return err
		}
		names := map[string]string{}
		for _, x := range have {
			if x.Name != "" {
				names[strings.ToLower(x.Name)] = x.ID
			}
		}
		who := func(name string) (string, error) {
			if name == "" {
				return "", nil
			}
			key := strings.ToLower(name)
			if names[key] != "" {
				return names[key], nil
			}
			x, err := addSpeaker(ctx, tx, id, "official")
			if err != nil {
				return "", err
			}
			names[key] = x
			_, err = tx.ExecContext(ctx, "UPDATE meeting_speakers SET name = ? WHERE id = ?", name, x)
			return x, err
		}
		if len(lines) == 0 {
			for _, o := range list {
				x, err := who(o.Name)
				if err != nil {
					return err
				}
				if err := insertLine(ctx, tx, id, Line{ID: ids.New(), channel: "official", Speaker: x, Start: o.Start, End: max(o.End, o.Start+1), Text: o.Text}, rev); err != nil {
					return err
				}
			}
		} else if err := s.renameBy(ctx, tx, rev, lines, list, have, by, who); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "DELETE FROM meeting_speakers WHERE meeting_id = ? AND name = '' AND id NOT IN (SELECT speaker_id FROM meeting_lines WHERE meeting_id = ? AND gone = 0)", id, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	n := 0
	for _, o := range list {
		n += len([]rune(o.Text))
	}
	s.Note(ctx, id, "service", from, "fetch", "", n)
	s.announce(ctx, m.PageID)
	return s.View(ctx, p, id, 0)
}

func (s *Service) renameBy(ctx context.Context, tx *sql.Tx, rev int64, lines []Line, list []Official, have []Speaker, by int64, who func(string) (string, error)) error {
	kept := map[string]bool{}
	for _, x := range have {
		if x.Name != "" {
			kept[x.ID] = true
		}
	}
	votes := map[string]map[string]float64{}
	own := map[string]string{}
	for _, l := range lines {
		sum := map[string]float64{}
		best, name := 0.0, ""
		for _, o := range list {
			if o.Name == "" {
				continue
			}
			v := overlap(float64(l.Start), float64(l.End), float64(o.Start+by), float64(o.End+by))
			if v <= 0 {
				continue
			}
			v *= 0.25 + within(l.Text, o.Text)
			if sum[o.Name] += v; sum[o.Name] > best {
				best, name = sum[o.Name], o.Name
			}
		}
		if name == "" {
			continue
		}
		own[l.ID] = name
		if votes[l.Speaker] == nil {
			votes[l.Speaker] = map[string]float64{}
		}
		votes[l.Speaker][name] += best
	}
	for _, l := range lines {
		if l.Edited || kept[l.Speaker] {
			continue
		}
		name := own[l.ID]
		if name == "" {
			best := 0.0
			for n, v := range votes[l.Speaker] {
				if v > best || (v == best && n < name) {
					best, name = v, n
				}
			}
		}
		if name == "" {
			continue
		}
		to, err := who(name)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE meeting_lines SET speaker_id = ?, rev = ? WHERE id = ?", to, rev, l.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Empty(ctx context.Context, p *policy.Principal, pageID, blockID, source string, started int64) (string, error) {
	if _, err := s.Pages.CanWrite(ctx, p, pageID); err != nil {
		return "", err
	}
	if blockID == "" || len(blockID) > 64 || !sources[source] {
		return "", bad("bad_meeting", "name the block and the source")
	}
	now := store.NowMS()
	if started <= 0 || started > now {
		started = now
	}
	id := ids.New()
	_, err := s.Store.W.ExecContext(ctx, `INSERT INTO meetings (id, page_id, block_id, source, state, started_at, has_audio, created_by, created_at) VALUES (?, ?, ?, ?, 'done', ?, 0, ?, ?)`, id, pageID, blockID, source, started, p.UserID, now)
	return id, err
}
