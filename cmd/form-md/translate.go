package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const translateHelp = `form-md cli translate: translation jobs on the form.md server

  jobs [workspace_id=ID] [page_id=ID] [mine=1]     the jobs you can see
  job JOB                                          one job with its languages and progress
  create page=ID src=en targets=fr,de [title=...]  start a job for a page (pages=ID,ID for several)
  new FILE targets=fr,de [src=en] [workspace_id=ID]
                                                   start a job from a Word, Markdown or XLIFF file
  segments JOB LANG [state=new] [q=text] [from=0] [count=100]
  set JOB LANG SEGMENT target=... [state=draft]    write one segment
  pretranslate JOB LANG [memory=true] [machine=true]
  check JOB LANG                                   empty segments, lost placeholders, numbers, terms
  analyse JOB LANG [left=1]                        words by how well the memory covers them
  phrase text=... src=en tgt=de workspace_id=ID    words inside earlier translations
  state JOB LANG translating|review|approved       move a language on
  export JOB LANG FILE                             write an XLIFF file
  import JOB LANG FILE                             read an XLIFF file back
  worker                                           whether machine translation is installed

LANG is a language code such as fr or pt-BR.`

var errUsage = errors.New("see form-md cli translate help")

func cliFile(method, path, name string, data []byte, fields map[string]string) ([]byte, error) {
	base, token, err := cliWhere()
	if err != nil {
		return nil, err
	}
	var body bytes.Buffer
	kind := ""
	if method == http.MethodPost {
		w := multipart.NewWriter(&body)
		for k, v := range fields {
			_ = w.WriteField(k, v)
		}
		part, err := w.CreateFormFile("file", filepath.Base(name))
		if err != nil {
			return nil, err
		}
		_, _ = part.Write(data)
		_ = w.Close()
		kind = w.FormDataContentType()
	}
	req, err := http.NewRequest(method, base+path, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if kind != "" {
		req.Header.Set("Content-Type", kind)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode >= 300 {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Error.Message != "" {
			return nil, errors.New(e.Error.Message)
		}
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return raw, nil
}

func words(pairs []string) (map[string]string, error) {
	out := map[string]string{}
	for _, kv := range pairs {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return nil, fmt.Errorf("%q is not key=value", kv)
		}
		out[k] = v
	}
	return out, nil
}

func query(in map[string]string) string {
	q := url.Values{}
	for k, v := range in {
		q.Set(k, v)
	}
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}

func listOf(s string) []string {
	out := []string{}
	for _, x := range strings.Split(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

func cliTranslate(args []string) (any, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	need := map[string]int{"jobs": 0, "job": 1, "create": 0, "new": 1, "segments": 2, "set": 3, "pretranslate": 2, "check": 2, "analyse": 2, "phrase": 0, "state": 3, "export": 3, "import": 3, "worker": 0}
	n, known := need[args[0]]
	if !known || len(args) < n+1 {
		return nil, errUsage
	}
	at, rest := args[1:n+1], args[n+1:]
	opts, err := words(rest)
	if err != nil {
		return nil, err
	}
	const root = "/api/translation/jobs"
	target := ""
	if n >= 2 {
		target = root + "/" + url.PathEscape(at[0]) + "/targets/" + url.PathEscape(at[1])
	}
	switch args[0] {
	case "jobs":
		return cliCall("GET", root+query(opts), nil)
	case "job":
		return cliCall("GET", root+"/"+url.PathEscape(at[0]), nil)
	case "create":
		body := map[string]any{"src": opts["src"], "targets": listOf(opts["targets"]), "title": opts["title"], "note": opts["note"], "pages": listOf(opts["page"] + "," + opts["pages"])}
		return cliCall("POST", root, body)
	case "new", "import":
		file, path := at[n-1], root+"/import"
		if args[0] == "import" {
			path = target + "/xliff"
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		raw, err := cliFile("POST", path, file, data, opts)
		if err != nil {
			return nil, err
		}
		var out any
		err = json.Unmarshal(raw, &out)
		return out, err
	case "segments":
		return cliCall("GET", target+"/segments"+query(opts), nil)
	case "set":
		body := map[string]any{}
		for k, v := range opts {
			body[k] = v
		}
		return cliCall("PATCH", target+"/segments/"+url.PathEscape(at[2]), body)
	case "pretranslate":
		body := map[string]any{}
		for k, v := range opts {
			body[k] = v == "true" || v == "1"
		}
		return cliCall("POST", target+"/pretranslate", body)
	case "check":
		return cliCall("POST", target+"/check", map[string]any{})
	case "analyse":
		return cliCall("GET", target+"/analysis"+query(opts), nil)
	case "phrase":
		return cliCall("GET", "/api/translation/memory/phrase"+query(opts), nil)
	case "state":
		return cliCall("PATCH", target, map[string]any{"state": at[2], "note": opts["note"]})
	case "export":
		raw, err := cliFile("GET", target+"/xliff", "", nil, nil)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(at[2], raw, 0o600); err != nil {
			return nil, err
		}
		return map[string]any{"file": at[2], "bytes": len(raw)}, nil
	}
	return cliCall("GET", "/api/translation/worker", nil)
}
