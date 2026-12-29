package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"unicode/utf8"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/meeting"
)

const maxTranscript = 60000

func (s *Server) registerMeetings() {
	s.add(&Tool{Name: "meeting_list", Title: "List meetings",
		Description: "Recorded meetings on the pages this credential can see, newest first: the page and block each belongs to, when it started, how long it is, its state and its speakers. readable is false, with why, when the people of that page have not allowed agents to read it; only a person can change that, in the meeting's menu.",
		Props:       map[string]any{"workspace_id": str("Only this workspace"), "page_id": str("Only meetings on this page"), "limit": intp("Up to 100, default 30")},
		Run:         s.meetingList})
	s.add(&Tool{Name: "meeting_transcript", Title: "Read a meeting's transcript",
		Description: "What was said in one meeting, line by line with speaker and time. A running meeting can be read when the page allows agents during it: pass from_seconds with the next_seconds of the last call to get only what is new. Each read is noted in the meeting's Who saw this list. Write notes with the page tools, on the meeting's page.",
		Props:       map[string]any{"meeting_id": str("Meeting id, from meeting_list"), "from_seconds": intp("Only from this second of the meeting"), "to_seconds": intp("Only up to this second")},
		Required:    []string{"meeting_id"}, Run: s.meetingTranscript})
}

func (s *Server) meetingList(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		WorkspaceID string `json:"workspace_id"`
		PageID      string `json:"page_id"`
		Limit       int    `json:"limit"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	list, err := s.Meetings.List(ctx, x.p, in.WorkspaceID, in.PageID, in.Limit)
	if err != nil {
		return nil, "", err
	}
	return map[string]any{"meetings": list}, fmt.Sprintf("%d meetings", len(list)), nil
}

func (s *Server) meetingTranscript(ctx context.Context, x *exec, raw json.RawMessage) (any, string, error) {
	var in struct {
		ID   string `json:"meeting_id"`
		From int64  `json:"from_seconds"`
		To   int64  `json:"to_seconds"`
	}
	if err := decode(raw, &in); err != nil {
		return nil, "", err
	}
	if in.From < 0 || in.To < 0 || (in.To > 0 && in.To <= in.From) {
		return nil, "", httpx.Fail(400, "bad_range", "to_seconds must be after from_seconds")
	}
	all, err := s.Meetings.View(ctx, x.p, in.ID, 0)
	if err != nil {
		return nil, "", err
	}
	v := all.Between(in.From*1000, in.To*1000)
	next, size, cut := in.From, 0, false
	for i, l := range v.Lines {
		if size += utf8.RuneCountInString(l.Text) + 20; size > maxTranscript && i > 0 {
			v.Lines, cut = v.Lines[:i], true
			break
		}
		next = (l.End + 999) / 1000
	}
	out := map[string]any{"meeting_id": in.ID, "page_id": v.Meeting.PageID, "block_id": v.Meeting.BlockID, "state": v.Meeting.State, "lines": len(v.Lines), "next_seconds": next, "more": cut}
	text := "Nothing was said in this part"
	if len(v.Lines) > 0 {
		text = x.frame("transcript", meeting.Text(v, 0))
	}
	return out, text, nil
}
