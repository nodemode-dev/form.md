package meeting

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/policy"
	"github.com/nodemode-ai/form.md/internal/store"
)

type service struct {
	ID       string
	Name     string
	AuthURL  string
	TokenURL string
	API      string
	Scope    string
	Extra    url.Values
	Basic    bool
	Hosts    []string
}

var services = map[string]*service{
	"zoom": {
		ID: "zoom", Name: "Zoom", AuthURL: "https://zoom.us/oauth/authorize", TokenURL: "https://zoom.us/oauth/token", API: "https://api.zoom.us/v2", Basic: true,
		Scope: "cloud_recording:read:list_user_recordings cloud_recording:read:list_recording_files", Hosts: []string{"zoom.us"},
	},
	"meet": {
		ID: "meet", Name: "Google Meet", AuthURL: "https://accounts.google.com/o/oauth2/v2/auth", TokenURL: "https://oauth2.googleapis.com/token", API: "https://meet.googleapis.com/v2",
		Scope: "openid email https://www.googleapis.com/auth/meetings.space.readonly", Extra: url.Values{"access_type": {"offline"}, "prompt": {"consent"}}, Hosts: []string{"googleapis.com"},
	},
	"teams": {
		ID: "teams", Name: "Microsoft Teams", AuthURL: "https://login.microsoftonline.com/organizations/oauth2/v2.0/authorize", TokenURL: "https://login.microsoftonline.com/organizations/oauth2/v2.0/token", API: "https://graph.microsoft.com/v1.0",
		Scope: "openid email offline_access https://graph.microsoft.com/OnlineMeetings.Read https://graph.microsoft.com/OnlineMeetingTranscript.Read.All https://graph.microsoft.com/Calendars.Read", Hosts: []string{"graph.microsoft.com"},
	},
}

type pending struct {
	service, user, verifier, redirect string
	at                                time.Time
}

type access struct {
	token string
	until time.Time
}

type Connector struct {
	mu      sync.Mutex
	pending map[string]pending
	access  map[string]access
}

type ServiceInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Ready   bool   `json:"ready"`
	Linked  bool   `json:"linked"`
	Account string `json:"account"`
}

type Past struct {
	Ref     string `json:"ref"`
	Title   string `json:"title"`
	Started int64  `json:"started"`
	Minutes int    `json:"minutes"`
}

func away(name, text string) error {
	return httpx.Fail(http.StatusBadGateway, "service_failed", name+" "+text)
}

func random(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func (s *Service) secret(v *service) (string, string) {
	return s.Settings.Get("meeting." + v.ID + ".client_id"), s.Settings.Get("meeting." + v.ID + ".client_secret")
}

func (s *Service) Services(ctx context.Context, p *policy.Principal) ([]ServiceInfo, error) {
	rows, err := s.Store.R.QueryContext(ctx, "SELECT service, account FROM meeting_links WHERE user_id = ?", p.UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	linked := map[string]string{}
	for rows.Next() {
		var id, account string
		if err := rows.Scan(&id, &account); err != nil {
			return nil, err
		}
		linked[id] = account
	}
	var out []ServiceInfo
	for _, id := range []string{"zoom", "meet", "teams"} {
		v := services[id]
		a, b := s.secret(v)
		account, ok := linked[id]
		out = append(out, ServiceInfo{ID: id, Name: v.Name, Ready: a != "" && b != "", Linked: ok, Account: account})
	}
	return out, rows.Err()
}

func (s *Service) Begin(p *policy.Principal, id, redirect string) (string, error) {
	v := services[id]
	if v == nil {
		return "", errGone
	}
	client, key := s.secret(v)
	if client == "" || key == "" {
		return "", httpx.Fail(http.StatusConflict, "service_setup", "an admin of this server has to add the "+v.Name+" app first")
	}
	state, verifier := random(24), random(32)
	sum := sha256.Sum256([]byte(verifier))
	c := &s.connector
	c.mu.Lock()
	for k, x := range c.pending {
		if time.Since(x.at) > 15*time.Minute {
			delete(c.pending, k)
		}
	}
	c.pending[state] = pending{service: id, user: p.UserID, verifier: verifier, redirect: redirect, at: time.Now()}
	c.mu.Unlock()
	q := url.Values{"client_id": {client}, "redirect_uri": {redirect}, "response_type": {"code"}, "state": {state}, "code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"}, "scope": {v.Scope}}
	for k, x := range v.Extra {
		q[k] = x
	}
	return v.AuthURL + "?" + q.Encode(), nil
}

type tokens struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
	Expires int    `json:"expires_in"`
	ID      string `json:"id_token"`
}

func (s *Service) token(ctx context.Context, v *service, form url.Values) (*tokens, error) {
	client, key := s.secret(v)
	if !v.Basic {
		form.Set("client_id", client)
		form.Set("client_secret", key)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, v.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if v.Basic {
		req.SetBasicAuth(client, key)
	}
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, away(v.Name, "cannot be reached")
	}
	defer resp.Body.Close()
	var t tokens
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&t); err != nil || resp.StatusCode != http.StatusOK || t.Access == "" {
		if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized {
			return nil, httpx.Fail(http.StatusConflict, "service_refused", v.Name+" no longer accepts this connection; connect again")
		}
		return nil, away(v.Name, fmt.Sprintf("answered the sign-in with %d", resp.StatusCode))
	}
	return &t, nil
}

func (s *Service) Finish(ctx context.Context, p *policy.Principal, state, code string) (string, error) {
	c := &s.connector
	c.mu.Lock()
	x, ok := c.pending[state]
	delete(c.pending, state)
	c.mu.Unlock()
	if p == nil && s.Desktop {
		p = &policy.Principal{UserID: x.user}
	}
	if !ok || p == nil || x.user != p.UserID || time.Since(x.at) > 15*time.Minute {
		return "", bad("expired", "this sign-in ran out; start again in form.md")
	}
	v := services[x.service]
	t, err := s.token(ctx, v, url.Values{"grant_type": {"authorization_code"}, "code": {code}, "redirect_uri": {x.redirect}, "code_verifier": {x.verifier}})
	if err != nil {
		return "", err
	}
	if t.Refresh == "" {
		return "", away(v.Name, "gave no lasting permission; remove form.md in your account there and connect again")
	}
	_, err = s.Store.W.ExecContext(ctx, "INSERT INTO meeting_links (user_id, service, refresh, account, created_at) VALUES (?, ?, ?, ?, ?) ON CONFLICT (user_id, service) DO UPDATE SET refresh = excluded.refresh, account = excluded.account", p.UserID, v.ID, s.Box.Seal(t.Refresh), clip(emailOf(t.ID), 200), store.NowMS())
	s.remember(p.UserID, v, t)
	return v.Name, err
}

func emailOf(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	var c struct {
		Email string `json:"email"`
		Name  string `json:"preferred_username"`
	}
	if json.Unmarshal(raw, &c) != nil {
		return ""
	}
	if c.Email != "" {
		return c.Email
	}
	return c.Name
}

func (s *Service) remember(user string, v *service, t *tokens) {
	c := &s.connector
	c.mu.Lock()
	c.access[user+" "+v.ID] = access{t.Access, time.Now().Add(time.Duration(t.Expires)*time.Second - time.Minute)}
	c.mu.Unlock()
}

func (s *Service) Unlink(ctx context.Context, p *policy.Principal, id string) error {
	c := &s.connector
	c.mu.Lock()
	delete(c.access, p.UserID+" "+id)
	c.mu.Unlock()
	_, err := s.Store.W.ExecContext(ctx, "DELETE FROM meeting_links WHERE user_id = ? AND service = ?", p.UserID, id)
	return err
}

func (s *Service) bearer(ctx context.Context, user string, v *service) (string, error) {
	c := &s.connector
	c.mu.Lock()
	a, ok := c.access[user+" "+v.ID]
	c.mu.Unlock()
	if ok && time.Now().Before(a.until) {
		return a.token, nil
	}
	s.renew.Lock()
	defer s.renew.Unlock()
	c.mu.Lock()
	a, ok = c.access[user+" "+v.ID]
	c.mu.Unlock()
	if ok && time.Now().Before(a.until) {
		return a.token, nil
	}
	var sealed string
	err := s.Store.R.QueryRowContext(ctx, "SELECT refresh FROM meeting_links WHERE user_id = ? AND service = ?", user, v.ID).Scan(&sealed)
	if errors.Is(err, sql.ErrNoRows) {
		return "", httpx.Fail(http.StatusConflict, "service_unlinked", "connect your "+v.Name+" account first")
	}
	if err != nil {
		return "", err
	}
	refresh, err := s.Box.Unseal(sealed)
	if err != nil {
		return "", httpx.Fail(http.StatusConflict, "service_refused", "the connection to "+v.Name+" can no longer be read; connect again")
	}
	t, err := s.token(ctx, v, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}})
	if err != nil {
		return "", err
	}
	if t.Refresh != "" && t.Refresh != refresh {
		if _, err := s.Store.W.ExecContext(context.WithoutCancel(ctx), "UPDATE meeting_links SET refresh = ? WHERE user_id = ? AND service = ?", s.Box.Seal(t.Refresh), user, v.ID); err != nil {
			return "", err
		}
	}
	s.remember(user, v, t)
	return t.Access, nil
}

func (v *service) owns(u *url.URL) bool {
	api, _ := url.Parse(v.API)
	if api != nil && u.Host == api.Host && u.Scheme == api.Scheme {
		return true
	}
	for _, h := range v.Hosts {
		if u.Scheme == "https" && (u.Hostname() == h || strings.HasSuffix(u.Hostname(), "."+h)) {
			return true
		}
	}
	return false
}

type remote struct {
	status int
	code   string
	body   []byte
}

func (s *Service) fetch(ctx context.Context, user string, v *service, raw, accept string) (*remote, error) {
	if strings.HasPrefix(raw, "/") {
		raw = v.API + raw
	}
	u, err := url.Parse(raw)
	if err != nil || !v.owns(u) {
		return nil, away(v.Name, "pointed to an address that is not its own")
	}
	token, err := s.bearer(ctx, user, v)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, away(v.Name, "cannot be reached")
	}
	defer resp.Body.Close()
	out := &remote{status: resp.StatusCode}
	if out.body, err = io.ReadAll(io.LimitReader(resp.Body, 32<<20)); err != nil {
		return nil, away(v.Name, "stopped in the middle of its answer")
	}
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error struct {
				Code  any `json:"code"`
				Inner struct {
					Code string `json:"code"`
				} `json:"innerError"`
			} `json:"error"`
		}
		if json.Unmarshal(out.body, &e) == nil {
			out.code = fmt.Sprint(e.Error.Code) + " " + e.Error.Inner.Code + " " + string(out.body[:min(len(out.body), 600)])
		}
	}
	return out, nil
}

func (s *Service) list(ctx context.Context, user string, v *service, path string, into any) error {
	r, err := s.fetch(ctx, user, v, path, "application/json")
	if err != nil {
		return err
	}
	switch {
	case r.status == http.StatusOK:
		if json.Unmarshal(r.body, into) != nil {
			return away(v.Name, "gave an answer that could not be read")
		}
		return nil
	case strings.Contains(r.code, "GraphAccessToTranscriptsDisabled"):
		return httpx.Fail(http.StatusConflict, "admin_off", "your organisation has turned off access to Teams transcripts for apps; a Teams admin can allow it")
	case r.status == http.StatusUnauthorized || r.status == http.StatusForbidden:
		return httpx.Fail(http.StatusConflict, "service_denied", v.Name+" does not let this account read that; it may belong to someone else, or the app may lack a permission")
	case r.status == http.StatusNotFound:
		return httpx.Fail(http.StatusNotFound, "not_found", v.Name+" does not know that meeting")
	}
	return away(v.Name, fmt.Sprintf("answered %d", r.status))
}

func (s *Service) Recent(ctx context.Context, p *policy.Principal, id string) ([]Past, error) {
	v := services[id]
	if v == nil {
		return nil, errGone
	}
	now := time.Now().UTC()
	out := []Past{}
	switch id {
	case "zoom":
		var got struct {
			Meetings []struct {
				UUID     string    `json:"uuid"`
				Topic    string    `json:"topic"`
				Start    time.Time `json:"start_time"`
				Duration int       `json:"duration"`
				Files    []struct {
					Type string `json:"file_type"`
				} `json:"recording_files"`
			} `json:"meetings"`
		}
		q := url.Values{"page_size": {"100"}, "from": {now.AddDate(0, 0, -30).Format("2006-01-02")}, "to": {now.AddDate(0, 0, 1).Format("2006-01-02")}}
		if err := s.list(ctx, p.UserID, v, "/users/me/recordings?"+q.Encode(), &got); err != nil {
			return nil, err
		}
		for _, m := range got.Meetings {
			for _, f := range m.Files {
				if f.Type == "TRANSCRIPT" {
					out = append(out, Past{m.UUID, m.Topic, m.Start.UnixMilli(), m.Duration})
					break
				}
			}
		}
	case "meet":
		var got struct {
			Records []struct {
				Name  string    `json:"name"`
				Start time.Time `json:"startTime"`
				End   time.Time `json:"endTime"`
			} `json:"conferenceRecords"`
		}
		if err := s.list(ctx, p.UserID, v, "/conferenceRecords?pageSize=50", &got); err != nil {
			return nil, err
		}
		for _, r := range got.Records {
			if r.End.IsZero() || now.Sub(r.End) > 30*24*time.Hour {
				continue
			}
			out = append(out, Past{r.Name, "", r.Start.UnixMilli(), int(r.End.Sub(r.Start).Minutes())})
		}
	case "teams":
		var got struct {
			Value []struct {
				Subject string `json:"subject"`
				Start   struct {
					At string `json:"dateTime"`
				} `json:"start"`
				End struct {
					At string `json:"dateTime"`
				} `json:"end"`
				Meeting *struct {
					Join string `json:"joinUrl"`
				} `json:"onlineMeeting"`
			} `json:"value"`
		}
		q := url.Values{"startDateTime": {now.AddDate(0, 0, -14).Format(time.RFC3339)}, "endDateTime": {now.Format(time.RFC3339)}, "$select": {"subject,start,end,onlineMeeting"}, "$orderby": {"start/dateTime desc"}, "$top": {"50"}}
		if err := s.list(ctx, p.UserID, v, "/me/calendarView?"+q.Encode(), &got); err != nil {
			return nil, err
		}
		for _, e := range got.Value {
			if e.Meeting == nil || e.Meeting.Join == "" {
				continue
			}
			a, _ := time.Parse("2006-01-02T15:04:05", strings.SplitN(e.Start.At, ".", 2)[0])
			b, _ := time.Parse("2006-01-02T15:04:05", strings.SplitN(e.End.At, ".", 2)[0])
			out = append(out, Past{e.Meeting.Join, e.Subject, a.UnixMilli(), int(b.Sub(a).Minutes())})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Started > out[j].Started })
	return out, nil
}

var errNoTranscript = httpx.Fail(http.StatusConflict, "no_transcript", "there is no transcript for that meeting; transcription has to be on in the call itself")

func (s *Service) Official(ctx context.Context, p *policy.Principal, id, ref string) ([]Official, error) {
	v := services[id]
	if v == nil {
		return nil, errGone
	}
	switch id {
	case "zoom":
		return s.fromZoom(ctx, p.UserID, v, ref)
	case "meet":
		return s.fromMeet(ctx, p.UserID, v, ref)
	}
	return s.fromTeams(ctx, p.UserID, v, ref)
}

func (s *Service) fromZoom(ctx context.Context, user string, v *service, ref string) ([]Official, error) {
	if ref == "" || len(ref) > 200 {
		return nil, bad("bad_meeting", "choose a meeting")
	}
	var got struct {
		Files []struct {
			Type  string    `json:"file_type"`
			URL   string    `json:"download_url"`
			Start time.Time `json:"recording_start"`
		} `json:"recording_files"`
	}
	name := url.QueryEscape(ref)
	if strings.HasPrefix(ref, "/") || strings.Contains(ref, "//") {
		name = url.QueryEscape(name)
	}
	if err := s.list(ctx, user, v, "/meetings/"+name+"/recordings", &got); err != nil {
		return nil, err
	}
	var out []Official
	var first time.Time
	for _, f := range got.Files {
		if f.Type != "TRANSCRIPT" {
			continue
		}
		if first.IsZero() || f.Start.Before(first) {
			first = f.Start
		}
	}
	for _, f := range got.Files {
		if f.Type != "TRANSCRIPT" {
			continue
		}
		r, err := s.fetch(ctx, user, v, f.URL, "")
		if err != nil {
			return nil, err
		}
		if r.status != http.StatusOK {
			return nil, away(v.Name, fmt.Sprintf("answered the download with %d", r.status))
		}
		by := f.Start.Sub(first).Milliseconds()
		for _, o := range ParseTranscript(r.body) {
			o.Start, o.End = o.Start+by, o.End+by
			out = append(out, o)
		}
	}
	if len(out) == 0 {
		return nil, errNoTranscript
	}
	return out, nil
}

func (s *Service) fromMeet(ctx context.Context, user string, v *service, ref string) ([]Official, error) {
	if !strings.HasPrefix(ref, "conferenceRecords/") || strings.Count(ref, "/") != 1 || strings.ContainsAny(ref, "?#%.") {
		return nil, bad("bad_meeting", "choose a meeting")
	}
	names := map[string]string{}
	type person struct {
		Name string `json:"displayName"`
	}
	for next := ""; ; {
		var got struct {
			People []struct {
				Name      string  `json:"name"`
				Signed    *person `json:"signedinUser"`
				Anonymous *person `json:"anonymousUser"`
				Phone     *person `json:"phoneUser"`
			} `json:"participants"`
			Next string `json:"nextPageToken"`
		}
		if err := s.list(ctx, user, v, "/"+ref+"/participants?pageSize=250&pageToken="+url.QueryEscape(next), &got); err != nil {
			return nil, err
		}
		for _, x := range got.People {
			for _, who := range []*person{x.Signed, x.Anonymous, x.Phone} {
				if who != nil {
					names[x.Name] = who.Name
				}
			}
		}
		if next = got.Next; next == "" {
			break
		}
	}
	var found struct {
		List []struct {
			Name string `json:"name"`
		} `json:"transcripts"`
	}
	if err := s.list(ctx, user, v, "/"+ref+"/transcripts?pageSize=100", &found); err != nil {
		return nil, err
	}
	var out []Official
	var first time.Time
	for _, x := range found.List {
		if !strings.HasPrefix(x.Name, ref+"/transcripts/") {
			continue
		}
		for next := ""; len(out) < maxOfficial; {
			var got struct {
				Entries []struct {
					Who   string    `json:"participant"`
					Text  string    `json:"text"`
					Start time.Time `json:"startTime"`
					End   time.Time `json:"endTime"`
				} `json:"transcriptEntries"`
				Next string `json:"nextPageToken"`
			}
			if err := s.list(ctx, user, v, "/"+x.Name+"/entries?pageSize=100&pageToken="+url.QueryEscape(next), &got); err != nil {
				return nil, err
			}
			for _, e := range got.Entries {
				if first.IsZero() {
					first = e.Start
				}
				out = append(out, Official{Start: e.Start.Sub(first).Milliseconds(), End: e.End.Sub(first).Milliseconds(), Name: clip(names[e.Who], maxName), Text: clip(e.Text, maxText)})
			}
			if next = got.Next; next == "" {
				break
			}
		}
	}
	if len(out) == 0 {
		return nil, errNoTranscript
	}
	return out, nil
}

func (s *Service) fromTeams(ctx context.Context, user string, v *service, ref string) ([]Official, error) {
	if u, err := url.Parse(ref); err != nil || u.Scheme != "https" || len(ref) > 2000 {
		return nil, bad("bad_meeting", "choose a meeting")
	}
	var found struct {
		Value []struct {
			ID string `json:"id"`
		} `json:"value"`
	}
	q := url.Values{"$filter": {"JoinWebUrl eq '" + strings.ReplaceAll(ref, "'", "''") + "'"}}
	if err := s.list(ctx, user, v, "/me/onlineMeetings?"+q.Encode(), &found); err != nil {
		return nil, err
	}
	if len(found.Value) == 0 {
		return nil, httpx.Fail(http.StatusNotFound, "not_found", "Microsoft Teams does not know that meeting")
	}
	base := "/me/onlineMeetings/" + url.PathEscape(found.Value[0].ID) + "/transcripts"
	var got struct {
		Value []struct {
			ID string    `json:"id"`
			At time.Time `json:"createdDateTime"`
		} `json:"value"`
	}
	if err := s.list(ctx, user, v, base, &got); err != nil {
		return nil, err
	}
	if len(got.Value) == 0 {
		return nil, errNoTranscript
	}
	sort.Slice(got.Value, func(i, j int) bool { return got.Value[i].At.After(got.Value[j].At) })
	r, err := s.fetch(ctx, user, v, base+"/"+url.PathEscape(got.Value[0].ID)+"/content?$format=text/vtt", "")
	if err != nil {
		return nil, err
	}
	if strings.Contains(r.code, "SpeakerAttributionNotAllowed") {
		return nil, httpx.Fail(http.StatusConflict, "admin_names_off", "your organisation has turned off speaker names in Teams transcripts for apps; a Teams admin can allow it")
	}
	if r.status != http.StatusOK {
		return nil, away(v.Name, fmt.Sprintf("answered the transcript with %d", r.status))
	}
	out := ParseTranscript(r.body)
	if len(out) == 0 {
		return nil, errNoTranscript
	}
	return out, nil
}

func closePage(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><meta name="color-scheme" content="dark light"><title>form.md</title><p>%s</p>`, html.EscapeString(text))
}
