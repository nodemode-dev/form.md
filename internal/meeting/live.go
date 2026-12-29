package meeting

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/form.md/internal/ids"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/speech"
)

const (
	pieceMin    = 8 * speech.Rate
	pieceSearch = 4 * speech.Rate
	pieceMax    = 28 * speech.Rate
	lookBack    = 120 * speech.Rate
	lookEvery   = 40 * speech.Rate
	block       = 40 * 60 * speech.Rate
	blockShare  = 2 * 60 * speech.Rate
)

type track struct {
	Channel
	end    int64
	looked int64
	turns  []said
}

type session struct {
	mu       sync.Mutex
	id       string
	page     string
	lang     string
	tracks   map[string]*track
	wake     chan struct{}
	ctx      context.Context
	cancel   context.CancelFunc
	stopped  bool
	progress int
}

func (s *Service) channels(ctx context.Context, id string) ([]Channel, error) {
	rows, err := s.Store.R.QueryContext(ctx, "SELECT channel, kind, speaker_id, heard FROM meeting_channels WHERE meeting_id = ? ORDER BY channel", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Channel
	for rows.Next() {
		var c Channel
		if err := rows.Scan(&c.Channel, &c.Kind, &c.speaker, &c.heard); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Service) session(ctx context.Context, m *Meeting) (*session, error) {
	s.mu.Lock()
	x := s.sessions[m.ID]
	s.mu.Unlock()
	if x != nil {
		return x, nil
	}
	list, err := s.channels(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	x = &session{id: m.ID, page: m.PageID, lang: m.Lang, tracks: map[string]*track{}, wake: make(chan struct{}, 1)}
	for _, c := range list {
		_, end, err := s.pieces(m.ID, c.Channel)
		if err != nil {
			return nil, err
		}
		x.tracks[c.Channel] = &track{Channel: c, end: end, looked: c.heard}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if have := s.sessions[m.ID]; have != nil {
		return have, nil
	}
	if s.closed {
		return nil, errClosed
	}
	x.ctx, x.cancel = context.WithCancel(s.ctx)
	s.sessions[m.ID] = x
	return x, nil
}

func (s *Service) end(id string) {
	s.mu.Lock()
	x := s.sessions[id]
	delete(s.sessions, id)
	s.mu.Unlock()
	if x != nil {
		x.cancel()
	}
}

func (s *Service) merged(id, from, to string) {
	s.mu.Lock()
	x := s.sessions[id]
	s.mu.Unlock()
	if x == nil {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	for _, t := range x.tracks {
		if t.speaker == from {
			t.speaker = to
		}
		for i := range t.turns {
			if t.turns[i].speaker == from {
				t.turns[i].speaker = to
			}
		}
	}
}

func (s *Service) Audio(ctx context.Context, p *policy.Principal, id, channel string, at int64, pcm []int16) (int64, error) {
	m, err := s.open(ctx, p, id, true)
	if err != nil {
		return 0, err
	}
	if m.State != StateLive || m.CreatedBy != p.UserID {
		return 0, errClosed
	}
	x, err := s.session(ctx, m)
	if err != nil {
		return 0, err
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	t := x.tracks[channel]
	if t == nil {
		return 0, bad("bad_meeting", "that channel is not part of this recording")
	}
	if at < 0 || at > maxAudio || at+int64(len(pcm)) > maxAudio {
		return t.end, bad("too_long", "a recording can be up to four hours long")
	}
	if at < t.end {
		skip := t.end - at
		if skip >= int64(len(pcm)) {
			return t.end, nil
		}
		pcm, at = pcm[skip:], t.end
	}
	if len(pcm) > 0 {
		if err := s.keep(id, channel, at, pcm); err != nil {
			return t.end, err
		}
		t.end = at + int64(len(pcm))
	}
	s.poke(x)
	return t.end, nil
}

func (s *Service) poke(x *session) {
	select {
	case x.wake <- struct{}{}:
		s.background(func() { s.work(x) })
	default:
	}
}

func (s *Service) work(x *session) {
	for x.ctx.Err() == nil {
		busy := false
		x.mu.Lock()
		names := make([]string, 0, len(x.tracks))
		for n := range x.tracks {
			names = append(names, n)
		}
		flush := x.stopped
		x.mu.Unlock()
		for _, n := range names {
			more, err := s.listen(x, x.tracks[n], flush)
			if err != nil {
				if x.ctx.Err() == nil {
					s.Log.Warn("meeting: live", "meeting", x.id, "err", err)
					select {
					case <-x.ctx.Done():
					case <-time.After(2 * time.Second):
					}
				}
				continue
			}
			busy = busy || more
		}
		if !busy {
			break
		}
	}
	<-x.wake
	x.mu.Lock()
	again := false
	for _, t := range x.tracks {
		again = again || t.end-t.heard >= pieceMin+pieceSearch
	}
	x.mu.Unlock()
	if again && x.ctx.Err() == nil {
		s.poke(x)
	}
}

func (s *Service) listen(x *session, t *track, flush bool) (bool, error) {
	x.mu.Lock()
	from, end, lang, speaker := t.heard, t.end, x.lang, t.speaker
	x.mu.Unlock()
	have := end - from
	if have <= 0 || (!flush && have < pieceMin+pieceSearch) {
		return false, nil
	}
	pcm, err := s.audio(x.id, t.Channel.Channel, from, min(end, from+pieceMax))
	if err != nil {
		return false, err
	}
	if !flush || have > pieceMax {
		pcm = pcm[:cutAt(pcm, max(pieceMin, len(pcm)-pieceSearch*2))]
	}
	var spans []speech.Span
	if !quiet(pcm) {
		if spans, err = s.Speech.Live(x.ctx, pcm, lang); err != nil {
			return false, err
		}
	}
	to := from + int64(len(pcm))
	offset := float64(from) / speech.Rate
	var put []Line
	for _, sp := range spans {
		put = append(put, Line{ID: ids.New(), channel: t.Channel.Channel, Speaker: speaker, Start: int64((offset + sp.Start) * 1000), End: int64((offset + sp.End) * 1000), Text: clip(sp.Text, maxText)})
	}
	if err := s.add(x, t, put, to); err != nil {
		return false, err
	}
	x.mu.Lock()
	t.heard = to
	look := t.Kind == KindSplit && !x.stopped && to-t.looked >= lookEvery
	x.mu.Unlock()
	if look {
		if err := s.look(x, t, to); err != nil && x.ctx.Err() == nil {
			s.Log.Warn("meeting: speakers", "meeting", x.id, "err", err)
		}
	}
	s.announce(x.ctx, x.page)
	return end-to >= pieceMin+pieceSearch || (flush && end > to), nil
}

func (s *Service) add(x *session, t *track, put []Line, heard int64) error {
	return s.Store.Tx(x.ctx, func(tx *sql.Tx) error {
		if len(put) > 0 {
			rev, err := bump(x.ctx, tx, x.id, false)
			if err != nil {
				return err
			}
			for _, l := range put {
				if err := insertLine(x.ctx, tx, x.id, l, rev); err != nil {
					return err
				}
			}
			if err := dropEchoes(x.ctx, tx, x.id, rev, put[0].Start-30000); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(x.ctx, "UPDATE meeting_channels SET heard = ? WHERE meeting_id = ? AND channel = ?", heard, x.id, t.Channel.Channel)
		return err
	})
}

func insertLine(ctx context.Context, tx *sql.Tx, id string, l Line, rev int64) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO meeting_lines (id, meeting_id, channel, speaker_id, start_ms, end_ms, text, rev) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", l.ID, id, l.channel, l.Speaker, l.Start, l.End, l.Text, rev)
	return err
}

func dropEchoes(ctx context.Context, tx *sql.Tx, id string, rev, from int64) error {
	rows, err := tx.QueryContext(ctx, "SELECT id, channel, start_ms, end_ms, text FROM meeting_lines WHERE meeting_id = ? AND gone = 0 AND edited = 0 AND channel IN ('me', 'call') AND end_ms >= ?", id, from)
	if err != nil {
		return err
	}
	var mine, theirs []Line
	for rows.Next() {
		var l Line
		if err := rows.Scan(&l.ID, &l.channel, &l.Start, &l.End, &l.Text); err != nil {
			rows.Close()
			return err
		}
		if l.channel == "me" {
			mine = append(mine, l)
		} else {
			theirs = append(theirs, l)
		}
	}
	rows.Close()
	for _, a := range mine {
		var near []string
		for _, b := range theirs {
			if b.Start < a.End+1500 && b.End > a.Start-1500 {
				near = append(near, b.Text)
			}
		}
		if len(wordsOf(a.Text)) >= 4 && within(a.Text, strings.Join(near, " ")) >= 0.8 {
			if _, err := tx.ExecContext(ctx, "UPDATE meeting_lines SET gone = 1, rev = ? WHERE id = ?", rev, a.ID); err != nil {
				return err
			}
		}
	}
	return rows.Err()
}

func (s *Service) fresh(ctx context.Context, id string) func() (string, error) {
	return func() (out string, err error) {
		err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
			if _, err := bump(ctx, tx, id, false); err != nil {
				return err
			}
			out, err = addSpeaker(ctx, tx, id, "heard")
			return err
		})
		return out, err
	}
}

func (s *Service) look(x *session, t *track, to int64) error {
	from := max(0, to-lookBack)
	pcm, err := s.audio(x.id, t.Channel.Channel, from, to)
	if err != nil {
		return err
	}
	turns, err := s.Speech.Speakers(x.ctx, pcm, 0)
	if err != nil {
		return err
	}
	offset := float64(from) / speech.Rate
	x.mu.Lock()
	known := append([]said(nil), t.turns...)
	x.mu.Unlock()
	now, err := stitch(turns, offset, known, s.fresh(x.ctx, x.id))
	if err != nil {
		return err
	}
	x.mu.Lock()
	seam := offset
	if t.looked > from {
		seam = float64(t.looked) / speech.Rate
	}
	var keep []said
	for _, k := range t.turns {
		if k.start < seam {
			k.end = min(k.end, seam)
			keep = append(keep, k)
		}
	}
	for _, k := range now {
		if k.end > seam {
			k.start = max(k.start, seam)
			keep = append(keep, k)
		}
	}
	t.turns, t.looked = keep, to
	x.mu.Unlock()
	return s.label(x.ctx, x.id, t.Channel.Channel, keep, int64(seam*1000)-30000)
}

func (s *Service) label(ctx context.Context, id, channel string, turns []said, from int64) error {
	return s.Store.Tx(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, "SELECT id, speaker_id, start_ms, end_ms FROM meeting_lines WHERE meeting_id = ? AND channel = ? AND edited = 0 AND gone = 0 AND end_ms >= ?", id, channel, from)
		if err != nil {
			return err
		}
		set := map[string]string{}
		for rows.Next() {
			var l Line
			if err := rows.Scan(&l.ID, &l.Speaker, &l.Start, &l.End); err != nil {
				rows.Close()
				return err
			}
			if who := speakerAt(turns, float64(l.Start)/1000, float64(l.End)/1000); who != "" && who != l.Speaker {
				set[l.ID] = who
			}
		}
		rows.Close()
		if len(set) == 0 {
			return rows.Err()
		}
		rev, err := bump(ctx, tx, id, false)
		if err != nil {
			return err
		}
		for line, who := range set {
			if _, err := tx.ExecContext(ctx, "UPDATE meeting_lines SET speaker_id = ?, rev = ? WHERE id = ?", who, rev, line); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) End(ctx context.Context, p *policy.Principal, id string) (*View, error) {
	m, err := s.open(ctx, p, id, true)
	if err != nil {
		return nil, err
	}
	if m.State == StateLive {
		if err := s.setState(ctx, id, StateFinishing, ""); err != nil {
			return nil, err
		}
		s.finish(id)
		s.announce(ctx, m.PageID)
	}
	return s.View(ctx, p, id, 0)
}

func (s *Service) Again(ctx context.Context, p *policy.Principal, id string, people int) (*View, error) {
	m, err := s.open(ctx, p, id, true)
	if err != nil {
		return nil, err
	}
	if people < 0 || people > 30 {
		return nil, bad("bad_meeting", "say how many people spoke, up to 30")
	}
	if !m.HasAudio || (m.State != StateDone && m.State != StateFailed) {
		return nil, bad("no_audio", "the sound of this meeting is no longer kept, so it cannot be listened to again")
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := bump(ctx, tx, id, false); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "UPDATE meetings SET people = ?, state = 'finishing', error = '' WHERE id = ?", people, id)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.finish(id)
	return s.View(ctx, p, id, 0)
}

func (s *Service) finish(id string) {
	s.background(func() {
		ctx := s.ctx
		m, err := s.load(ctx, id)
		if err != nil {
			return
		}
		x, err := s.session(ctx, m)
		if err == nil {
			err = s.complete(x, m)
		}
		if ctx.Err() != nil || (x != nil && x.ctx.Err() != nil) {
			return
		}
		s.end(id)
		state, problem := StateDone, ""
		if err != nil {
			s.Log.Warn("meeting: finish", "meeting", id, "err", err)
			state, problem = StateFailed, "The speech program could not finish. The lines heard during the meeting are kept."
			if errors.Is(err, speech.ErrMissing) {
				problem = "Speech recognition is not installed on this computer any more."
			}
		}
		if err := s.setState(ctx, id, state, problem); err != nil {
			return
		}
		if state == StateDone && !m.KeepAudio {
			if _, err := s.Store.W.ExecContext(ctx, "UPDATE meetings SET has_audio = 0 WHERE id = ? AND keep_audio = 0", id); err == nil {
				var kept bool
				if s.Store.R.QueryRowContext(ctx, "SELECT keep_audio FROM meetings WHERE id = ?", id).Scan(&kept) == nil && !kept {
					s.dropAudio(id)
				}
			}
		}
		s.announce(ctx, m.PageID)
	})
}

func (s *Service) step(x *session, percent int) {
	s.mu.Lock()
	changed := percent/5 != x.progress/5
	x.progress = min(99, max(1, percent))
	s.mu.Unlock()
	if changed {
		s.announce(x.ctx, x.page)
	}
}

func (s *Service) complete(x *session, m *Meeting) error {
	x.mu.Lock()
	x.stopped = true
	x.mu.Unlock()
	select {
	case x.wake <- struct{}{}:
	case <-x.ctx.Done():
		return x.ctx.Err()
	}
	defer func() { <-x.wake }()
	total, done := 0.0, 0.0
	for _, t := range x.tracks {
		for {
			more, err := s.listen(x, t, true)
			if err != nil {
				return err
			}
			if !more {
				break
			}
		}
		if t.Kind == KindSplit {
			total += float64(t.end)
		}
	}
	for _, t := range x.tracks {
		if t.Kind != KindSplit || t.end == 0 {
			continue
		}
		if err := s.settle(x, m, t, func(part float64) { s.step(x, int(100*(done+part*float64(t.end))/total)) }); err != nil {
			return err
		}
		done += float64(t.end)
	}
	return s.number(x)
}

func (s *Service) number(x *session) error {
	return s.Store.Tx(x.ctx, func(tx *sql.Tx) error {
		if _, err := bump(x.ctx, tx, x.id, false); err != nil {
			return err
		}
		_, err := tx.ExecContext(x.ctx, `UPDATE meeting_speakers SET n = o.n FROM (
			SELECT s.id AS id, row_number() OVER (ORDER BY coalesce(min(l.start_ms), 1 << 40), s.n) AS n
			FROM meeting_speakers s LEFT JOIN meeting_lines l ON l.speaker_id = s.id AND l.gone = 0 WHERE s.meeting_id = ? GROUP BY s.id) o WHERE o.id = meeting_speakers.id`, x.id)
		return err
	})
}

func (s *Service) settle(x *session, m *Meeting, t *track, step func(float64)) error {
	old, err := s.lines(x.ctx, s.Store.R, x.id, 0)
	if err != nil {
		return err
	}
	var known []said
	for _, l := range old {
		if l.channel == t.Channel.Channel && l.Speaker != "" {
			known = append(known, said{float64(l.Start) / 1000, float64(l.End) / 1000, l.Speaker})
		}
	}
	var all []said
	lang := m.Lang
	for from := int64(0); from < t.end; from += block - blockShare {
		to := min(t.end, from+block)
		pcm, err := s.audio(x.id, t.Channel.Channel, from, to)
		if err != nil {
			return err
		}
		if lang == "" {
			if lang, err = s.Speech.Detect(x.ctx, loudest(pcm, 30*speech.Rate)); err != nil {
				return err
			}
		}
		if !quiet(pcm) {
			turns, err := s.Speech.Speakers(x.ctx, pcm, m.People)
			if err != nil {
				return err
			}
			offset := float64(from) / speech.Rate
			base := known
			if from > 0 {
				base = all
			}
			now, err := stitch(turns, offset, base, s.fresh(x.ctx, x.id))
			if err != nil {
				return err
			}
			seam := offset
			if from > 0 {
				seam += float64(blockShare) / speech.Rate / 2
				kept := all[:0]
				for _, k := range all {
					if k.start < seam {
						kept = append(kept, k)
					}
				}
				all = kept
			}
			for _, k := range now {
				if k.start >= seam || from == 0 {
					all = append(all, k)
				}
			}
		}
		step(0.6 * float64(to) / float64(t.end))
		if to == t.end {
			break
		}
	}
	turns := join(all)
	var long, short []int
	clips := make([][]int16, len(turns))
	for i, k := range turns {
		from := int64(max(0, k.start-0.15) * speech.Rate)
		if clips[i], err = s.audio(x.id, t.Channel.Channel, from, min(t.end, int64((k.end+0.15)*speech.Rate))); err != nil {
			return err
		}
		if m.Lang == "" && k.end-k.start >= 5 {
			long = append(long, i)
		} else {
			short = append(short, i)
		}
	}
	words := make([]string, len(turns))
	count := 0
	for _, part := range []struct {
		list []int
		lang string
	}{{long, ""}, {short, lang}} {
		var set [][]int16
		for _, i := range part.list {
			set = append(set, clips[i])
		}
		before := count
		got, err := s.Speech.Words(x.ctx, set, part.lang, func(n int) {
			step(0.6 + 0.4*float64(before+n)/float64(max(1, len(turns))))
		})
		if err != nil {
			return err
		}
		for j, i := range part.list {
			words[i] = got[j].Text
		}
		count += len(part.list)
	}
	return s.replace(x, t, turns, words)
}

func (s *Service) replace(x *session, t *track, turns []said, words []string) error {
	return s.Store.Tx(x.ctx, func(tx *sql.Tx) error {
		rev, err := bump(x.ctx, tx, x.id, true)
		if err != nil {
			return err
		}
		rows, err := tx.QueryContext(x.ctx, "SELECT start_ms, end_ms FROM meeting_lines WHERE meeting_id = ? AND channel = ? AND edited = 1", x.id, t.Channel.Channel)
		if err != nil {
			return err
		}
		var kept []said
		for rows.Next() {
			var a, b int64
			if err := rows.Scan(&a, &b); err != nil {
				rows.Close()
				return err
			}
			kept = append(kept, said{float64(a) / 1000, float64(b) / 1000, "x"})
		}
		rows.Close()
		if _, err := tx.ExecContext(x.ctx, "DELETE FROM meeting_lines WHERE meeting_id = ? AND channel = ? AND edited = 0", x.id, t.Channel.Channel); err != nil {
			return err
		}
		for i, k := range turns {
			if words[i] == "" {
				continue
			}
			held := 0.0
			for _, e := range kept {
				held += overlap(k.start, k.end, e.start, e.end)
			}
			if held > (k.end-k.start)/2 {
				continue
			}
			l := Line{ID: ids.New(), channel: t.Channel.Channel, Speaker: k.speaker, Start: int64(math.Round(k.start * 1000)), End: int64(math.Round(k.end * 1000)), Text: clip(words[i], maxText)}
			if err := insertLine(x.ctx, tx, x.id, l, rev); err != nil {
				return err
			}
		}
		if err := dropEchoes(x.ctx, tx, x.id, rev, 0); err != nil {
			return err
		}
		_, err = tx.ExecContext(x.ctx, "DELETE FROM meeting_speakers WHERE meeting_id = ? AND origin = 'heard' AND name = '' AND id NOT IN (SELECT speaker_id FROM meeting_lines WHERE meeting_id = ?)", x.id, x.id)
		return err
	})
}
