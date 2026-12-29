package meeting

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/form.md/internal/auth"
	"github.com/nodemode-ai/form.md/internal/events"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/ids"
	"github.com/nodemode-ai/form.md/internal/page"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/secrets"
	"github.com/nodemode-ai/form.md/internal/settings"
	"github.com/nodemode-ai/form.md/internal/speech"
	"github.com/nodemode-ai/form.md/internal/store"
)

const (
	StateLive      = "live"
	StateFinishing = "finishing"
	StateDone      = "done"
	StateFailed    = "failed"

	KindOne   = "one"
	KindSplit = "split"

	AgentsOff   = "off"
	AgentsAfter = "after"
	AgentsLive  = "live"

	maxText     = 8000
	maxName     = 80
	maxChannels = 40
	modelKey    = "speech.model"
)

type Deps struct {
	Store    *store.Store
	Auth     *auth.Service
	Pages    *page.Service
	Hub      *events.Hub
	Settings *settings.Service
	Speech   *speech.Engine
	Ask      Asker
	Box      *secrets.Box
	Client   *http.Client
	Desktop  bool
	DataDir  string
	Log      *slog.Logger
}

type Service struct {
	Deps
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	mu       sync.Mutex
	closed   bool
	sessions map[string]*session

	connector Connector
	renew     sync.Mutex
}

type Meeting struct {
	ID        string `json:"id"`
	PageID    string `json:"page_id"`
	BlockID   string `json:"block_id"`
	Source    string `json:"source"`
	State     string `json:"state"`
	StartedAt int64  `json:"started_at"`
	Lang      string `json:"lang"`
	People    int    `json:"people"`
	KeepAudio bool   `json:"keep_audio"`
	HasAudio  bool   `json:"has_audio"`
	Agents    string `json:"agents"`
	Error     string `json:"error,omitempty"`
	Rev       int64  `json:"rev"`
	CreatedBy string `json:"created_by"`
	CanEdit   bool   `json:"can_edit"`
	Progress  int    `json:"progress,omitempty"`
	baseRev   int64
}

type Speaker struct {
	ID     string `json:"id"`
	N      int    `json:"n"`
	Name   string `json:"name"`
	Origin string `json:"origin,omitempty"`
}

type Line struct {
	ID      string `json:"id"`
	Speaker string `json:"speaker"`
	Start   int64  `json:"start"`
	End     int64  `json:"end"`
	Text    string `json:"text"`
	Edited  bool   `json:"edited,omitempty"`
	Gone    bool   `json:"gone,omitempty"`
	channel string
}

type Channel struct {
	Channel string `json:"channel"`
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	speaker string
	heard   int64
}

type View struct {
	Meeting  *Meeting  `json:"meeting"`
	Speakers []Speaker `json:"speakers"`
	Lines    []Line    `json:"lines"`
	Whole    bool      `json:"whole"`
}

var (
	errGone   = httpx.Fail(http.StatusNotFound, "not_found", "not found")
	errClosed = httpx.Fail(http.StatusConflict, "meeting_closed", "this recording has ended")
	errAgents = httpx.Fail(http.StatusForbidden, "agents_off", "agents may not read this meeting; a person who can edit the page allows it in the meeting's menu")
)

func bad(code, text string) error { return httpx.Fail(http.StatusBadRequest, code, text) }

func New(d Deps) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	return &Service{Deps: d, ctx: ctx, cancel: cancel, sessions: map[string]*session{}, connector: Connector{pending: map[string]pending{}, access: map[string]access{}}}
}

func (s *Service) Stop() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.cancel()
	s.wg.Wait()
	s.Speech.Stop()
}

func (s *Service) background(fn func()) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		fn()
	}()
	return true
}

func (s *Service) Run(ctx context.Context) {
	rows, err := s.Store.R.QueryContext(ctx, "SELECT id FROM meetings WHERE state = 'finishing'")
	if err != nil {
		return
	}
	var list []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			list = append(list, id)
		}
	}
	rows.Close()
	for _, id := range list {
		s.finish(id)
	}
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		s.sweep(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (s *Service) sweep(ctx context.Context) {
	dirs, _ := os.ReadDir(filepath.Join(s.DataDir, "meetings"))
	for _, d := range dirs {
		var keep bool
		err := s.Store.R.QueryRowContext(ctx, "SELECT keep_audio OR state != 'done' FROM meetings WHERE id = ?", d.Name()).Scan(&keep)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && !keep) {
			s.dropAudio(d.Name())
		}
	}
	cut := store.NowMS() - int64((maxHours+1)*3600*1000)
	rows, err := s.Store.R.QueryContext(ctx, "SELECT id FROM meetings WHERE state = 'live' AND started_at < ?", cut)
	if err != nil {
		return
	}
	var old []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			old = append(old, id)
		}
	}
	rows.Close()
	for _, id := range old {
		if s.setState(ctx, id, StateFinishing, "") == nil {
			s.finish(id)
		}
	}
}

const columns = "id, page_id, block_id, source, state, started_at, lang, people, keep_audio, has_audio, agents, error, rev, base_rev, created_by"

func scan(row interface{ Scan(...any) error }) (*Meeting, error) {
	m := &Meeting{}
	err := row.Scan(&m.ID, &m.PageID, &m.BlockID, &m.Source, &m.State, &m.StartedAt, &m.Lang, &m.People, &m.KeepAudio, &m.HasAudio, &m.Agents, &m.Error, &m.Rev, &m.baseRev, &m.CreatedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errGone
	}
	return m, err
}

func (s *Service) load(ctx context.Context, id string) (*Meeting, error) {
	return scan(s.Store.R.QueryRowContext(ctx, "SELECT "+columns+" FROM meetings WHERE id = ?", id))
}

func (s *Service) open(ctx context.Context, p *policy.Principal, id string, write bool) (*Meeting, error) {
	m, err := s.load(ctx, id)
	if err != nil {
		return nil, err
	}
	level, _, err := s.Pages.Level(ctx, p, m.PageID)
	if err != nil {
		return nil, err
	}
	if level < page.LevelView {
		return nil, errGone
	}
	if p.IsAgent() {
		if m.Agents == AgentsOff || (m.Agents == AgentsAfter && m.State != StateDone) {
			return nil, errAgents
		}
	}
	m.CanEdit = level >= page.LevelContent
	if write {
		if _, err := s.Pages.CanWrite(ctx, p, m.PageID); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func (s *Service) announce(ctx context.Context, pageID string) {
	if ws, aud, err := s.Pages.AudienceOf(ctx, pageID); err == nil {
		s.Hub.PageNote(ws, aud, "meeting", pageID)
	}
}

type CreateInput struct {
	PageID    string    `json:"page_id"`
	BlockID   string    `json:"block_id"`
	Source    string    `json:"source"`
	Lang      string    `json:"lang"`
	People    int       `json:"people"`
	KeepAudio bool      `json:"keep_audio"`
	StartedAt int64     `json:"started_at"`
	Channels  []Channel `json:"channels"`
}

var sources = map[string]bool{"room": true, "call": true, "zoom": true, "meet": true, "teams": true, "file": true}

func (s *Service) Create(ctx context.Context, p *policy.Principal, in CreateInput) (*View, error) {
	if _, err := s.Pages.CanWrite(ctx, p, in.PageID); err != nil {
		return nil, err
	}
	if !s.Speech.Ready() {
		return nil, speech.ErrMissing
	}
	if in.BlockID == "" || len(in.BlockID) > 64 || !sources[in.Source] || len(in.Channels) == 0 || len(in.Channels) > maxChannels || in.People < 0 || in.People > 30 {
		return nil, bad("bad_meeting", "name the block, the source and what is recorded")
	}
	now := store.NowMS()
	if in.StartedAt <= 0 || in.StartedAt > now+60000 {
		in.StartedAt = now
	}
	m := &Meeting{ID: ids.New()}
	seen := map[string]bool{}
	err := s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO meetings (id, page_id, block_id, source, state, started_at, lang, people, keep_audio, created_by, created_at) VALUES (?, ?, ?, ?, 'live', ?, ?, ?, ?, ?, ?)`,
			m.ID, in.PageID, in.BlockID, in.Source, in.StartedAt, speech.Language(in.Lang), in.People, in.KeepAudio, p.UserID, now); err != nil {
			return err
		}
		for i, c := range in.Channels {
			if !channelName.MatchString(c.Channel) || seen[c.Channel] || (c.Kind != KindOne && c.Kind != KindSplit) {
				return bad("bad_meeting", "a channel is not named properly")
			}
			seen[c.Channel] = true
			speaker := ""
			if c.Kind == KindOne {
				speaker = ids.New()
				if _, err := tx.ExecContext(ctx, "INSERT INTO meeting_speakers (id, meeting_id, n, name, origin) VALUES (?, ?, ?, ?, 'channel')", speaker, m.ID, i+1, clip(c.Name, maxName)); err != nil {
					return err
				}
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO meeting_channels (meeting_id, channel, kind, speaker_id) VALUES (?, ?, ?, ?)", m.ID, c.Channel, c.Kind, speaker); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.announce(ctx, in.PageID)
	return s.View(ctx, p, m.ID, 0)
}

func clip(v string, n int) string {
	v = strings.Join(strings.Fields(strings.ToValidUTF8(v, "")), " ")
	if r := []rune(v); len(r) > n {
		return string(r[:n])
	}
	return v
}

func (s *Service) Find(ctx context.Context, p *policy.Principal, pageID, blockID string) (*View, error) {
	level, _, err := s.Pages.Level(ctx, p, pageID)
	if err != nil {
		return nil, err
	}
	if level < page.LevelView {
		return nil, errGone
	}
	var id string
	err = s.Store.R.QueryRowContext(ctx, "SELECT id FROM meetings WHERE page_id = ? AND block_id = ? ORDER BY created_at DESC LIMIT 1", pageID, blockID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return &View{Speakers: []Speaker{}, Lines: []Line{}, Whole: true}, nil
	}
	if err != nil {
		return nil, err
	}
	return s.View(ctx, p, id, 0)
}

func (s *Service) speakers(ctx context.Context, q store.Querier, id string) ([]Speaker, error) {
	rows, err := q.QueryContext(ctx, "SELECT id, n, name, origin FROM meeting_speakers WHERE meeting_id = ? ORDER BY n", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Speaker{}
	for rows.Next() {
		var x Speaker
		if err := rows.Scan(&x.ID, &x.N, &x.Name, &x.Origin); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *Service) lines(ctx context.Context, q store.Querier, id string, since int64) ([]Line, error) {
	where := "gone = 0"
	args := []any{id}
	if since > 0 {
		where = "rev > ?"
		args = append(args, since)
	}
	rows, err := q.QueryContext(ctx, "SELECT id, speaker_id, start_ms, end_ms, text, edited, gone, channel FROM meeting_lines WHERE meeting_id = ? AND "+where+" ORDER BY start_ms, id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Line{}
	for rows.Next() {
		var x Line
		if err := rows.Scan(&x.ID, &x.Speaker, &x.Start, &x.End, &x.Text, &x.Edited, &x.Gone, &x.channel); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *Service) View(ctx context.Context, p *policy.Principal, id string, since int64) (*View, error) {
	m, err := s.open(ctx, p, id, false)
	if err != nil {
		return nil, err
	}
	if since < m.baseRev || since > m.Rev {
		since = 0
	}
	out := &View{Meeting: m, Whole: since == 0}
	if out.Speakers, err = s.speakers(ctx, s.Store.R, id); err != nil {
		return nil, err
	}
	if out.Lines, err = s.lines(ctx, s.Store.R, id, since); err != nil {
		return nil, err
	}
	s.mu.Lock()
	if x := s.sessions[id]; x != nil {
		m.Progress = x.progress
	}
	s.mu.Unlock()
	if p.IsAgent() {
		n := 0
		for _, l := range out.Lines {
			n += len([]rune(l.Text))
		}
		if n > 0 {
			s.Note(ctx, id, "agent", agentName(p), "transcript", "", n)
		}
	}
	return out, nil
}

func agentName(p *policy.Principal) string {
	name := p.AgentName
	if name == "" {
		name = p.ClientName
	}
	if name == "" {
		name = "API"
	}
	if p.Name != "" {
		name += " (" + p.Name + ")"
	}
	return name
}

func (s *Service) Note(ctx context.Context, id, kind, name, what, place string, amount int) {
	ctx = context.WithoutCancel(ctx)
	if _, err := s.Store.W.ExecContext(ctx, "INSERT INTO meeting_access (id, meeting_id, at, kind, name, what, place, amount) VALUES (?, ?, ?, ?, ?, ?, ?, ?)", ids.New(), id, store.NowMS(), kind, clip(name, 200), what, clip(place, 200), amount); err != nil {
		s.Log.Warn("meeting: access note", "meeting", id, "err", err)
	}
}

type Seen struct {
	At     int64  `json:"at"`
	Kind   string `json:"kind"`
	Name   string `json:"name"`
	What   string `json:"what"`
	Place  string `json:"place"`
	Amount int    `json:"amount"`
	Times  int    `json:"times"`
}

func (s *Service) Access(ctx context.Context, p *policy.Principal, id string) ([]Seen, error) {
	if _, err := s.open(ctx, p, id, false); err != nil {
		return nil, err
	}
	rows, err := s.Store.R.QueryContext(ctx, "SELECT max(at), kind, name, what, place, sum(amount), count(*) FROM meeting_access WHERE meeting_id = ? GROUP BY kind, name, what, place ORDER BY 1 DESC LIMIT 200", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Seen{}
	for rows.Next() {
		var x Seen
		if err := rows.Scan(&x.At, &x.Kind, &x.Name, &x.What, &x.Place, &x.Amount, &x.Times); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func bump(ctx context.Context, tx *sql.Tx, id string, whole bool) (int64, error) {
	var rev int64
	err := tx.QueryRowContext(ctx, "UPDATE meetings SET rev = rev + 1, base_rev = CASE WHEN ? THEN rev + 1 ELSE base_rev END WHERE id = ? RETURNING rev", whole, id).Scan(&rev)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, errGone
	}
	return rev, err
}

func (s *Service) setState(ctx context.Context, id, state, problem string) error {
	return s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := bump(ctx, tx, id, false); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "UPDATE meetings SET state = ?, error = ? WHERE id = ?", state, problem, id)
		return err
	})
}

type Change struct {
	Lang      *string `json:"lang"`
	KeepAudio *bool   `json:"keep_audio"`
	Agents    *string `json:"agents"`
}

func (s *Service) Update(ctx context.Context, p *policy.Principal, id string, in Change) (*View, error) {
	if p.IsAgent() {
		return nil, httpx.Fail(http.StatusForbidden, "session_only", "only a person changes a meeting's settings")
	}
	m, err := s.open(ctx, p, id, true)
	if err != nil {
		return nil, err
	}
	if in.Agents != nil && *in.Agents != AgentsOff && *in.Agents != AgentsAfter && *in.Agents != AgentsLive {
		return nil, bad("bad_meeting", "agents is off, after or live")
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := bump(ctx, tx, id, false); err != nil {
			return err
		}
		if in.Lang != nil {
			if _, err := tx.ExecContext(ctx, "UPDATE meetings SET lang = ? WHERE id = ?", speech.Language(*in.Lang), id); err != nil {
				return err
			}
		}
		if in.Agents != nil {
			if _, err := tx.ExecContext(ctx, "UPDATE meetings SET agents = ? WHERE id = ?", *in.Agents, id); err != nil {
				return err
			}
		}
		if in.KeepAudio != nil {
			if _, err := tx.ExecContext(ctx, "UPDATE meetings SET keep_audio = ?, has_audio = CASE WHEN ? OR state != 'done' THEN has_audio ELSE 0 END WHERE id = ?", *in.KeepAudio, *in.KeepAudio, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if in.KeepAudio != nil && !*in.KeepAudio && m.State == StateDone {
		s.dropAudio(id)
	}
	s.announce(ctx, m.PageID)
	return s.View(ctx, p, id, 0)
}

func (s *Service) Delete(ctx context.Context, p *policy.Principal, id string) error {
	m, err := s.open(ctx, p, id, true)
	if err != nil {
		return err
	}
	s.end(id)
	if _, err := s.Store.W.ExecContext(ctx, "DELETE FROM meetings WHERE id = ?", id); err != nil {
		return err
	}
	s.dropAudio(id)
	s.announce(ctx, m.PageID)
	return nil
}

type SpeakerChange struct {
	Name *string `json:"name"`
	Into string  `json:"into"`
}

func (s *Service) EditSpeaker(ctx context.Context, p *policy.Principal, id, speaker string, in SpeakerChange) (*View, error) {
	m, err := s.open(ctx, p, id, true)
	if err != nil {
		return nil, err
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		rev, err := bump(ctx, tx, id, false)
		if err != nil {
			return err
		}
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM meeting_speakers WHERE meeting_id = ? AND id IN (?, ?)", id, speaker, in.Into).Scan(&n); err != nil {
			return err
		}
		if n == 0 || (in.Into != "" && (n != 2 || in.Into == speaker)) {
			return errGone
		}
		if in.Into != "" {
			if _, err := tx.ExecContext(ctx, "UPDATE meeting_lines SET speaker_id = ?, rev = ? WHERE meeting_id = ? AND speaker_id = ?", in.Into, rev, id, speaker); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE meeting_channels SET speaker_id = ? WHERE meeting_id = ? AND speaker_id = ?", in.Into, id, speaker); err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, "DELETE FROM meeting_speakers WHERE id = ?", speaker)
			return err
		}
		if in.Name == nil {
			return bad("bad_speaker", "give the speaker a name")
		}
		_, err = tx.ExecContext(ctx, "UPDATE meeting_speakers SET name = ?, origin = 'person' WHERE id = ?", clip(*in.Name, maxName), speaker)
		return err
	})
	if err != nil {
		return nil, err
	}
	if in.Into != "" {
		s.merged(id, speaker, in.Into)
	}
	s.announce(ctx, m.PageID)
	return s.View(ctx, p, id, 0)
}

type LineChange struct {
	Text    *string `json:"text"`
	Speaker *string `json:"speaker"`
	Delete  bool    `json:"delete"`
}

func (s *Service) EditLine(ctx context.Context, p *policy.Principal, id, line string, in LineChange) (*View, error) {
	m, err := s.open(ctx, p, id, true)
	if err != nil {
		return nil, err
	}
	err = s.Store.Tx(ctx, func(tx *sql.Tx) error {
		rev, err := bump(ctx, tx, id, false)
		if err != nil {
			return err
		}
		if in.Speaker != nil {
			to := *in.Speaker
			if to == "new" {
				if to, err = addSpeaker(ctx, tx, id, "person"); err != nil {
					return err
				}
			} else {
				var n int
				if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM meeting_speakers WHERE meeting_id = ? AND id = ?", id, to).Scan(&n); err != nil || n == 0 {
					return errGone
				}
			}
			if _, err := tx.ExecContext(ctx, "UPDATE meeting_lines SET speaker_id = ? WHERE id = ? AND meeting_id = ?", to, line, id); err != nil {
				return err
			}
		}
		if in.Text != nil {
			text := clip(*in.Text, maxText)
			if text == "" {
				in.Delete = true
			} else if _, err := tx.ExecContext(ctx, "UPDATE meeting_lines SET text = ? WHERE id = ? AND meeting_id = ?", text, line, id); err != nil {
				return err
			}
		}
		res, err := tx.ExecContext(ctx, "UPDATE meeting_lines SET edited = 1, gone = ?, rev = ? WHERE id = ? AND meeting_id = ? AND gone = 0", in.Delete, rev, line, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return errGone
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.announce(ctx, m.PageID)
	return s.View(ctx, p, id, 0)
}

func addSpeaker(ctx context.Context, tx *sql.Tx, id, origin string) (string, error) {
	x := ids.New()
	_, err := tx.ExecContext(ctx, "INSERT INTO meeting_speakers (id, meeting_id, n, origin) SELECT ?, ?, coalesce(max(n), 0) + 1, ? FROM meeting_speakers WHERE meeting_id = ?", x, id, origin, id)
	return x, err
}
