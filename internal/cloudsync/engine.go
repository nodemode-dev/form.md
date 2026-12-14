package cloudsync

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/form.md/internal/crypt"
	"github.com/nodemode-ai/form.md/internal/ops"
	"github.com/nodemode-ai/form.md/internal/store"
)

const (
	stateName       = "cloud-sync.json"
	defaultInterval = 5
	firstCheck      = 20 * time.Second
	finalTimeout    = 90 * time.Second
)

type Mark struct {
	Device string `json:"device"`
	Name   string `json:"name"`
	At     int64  `json:"at"`
	Head   string `json:"head"`
}

type State struct {
	Folder      string `json:"folder"`
	Device      string `json:"device"`
	DeviceName  string `json:"device_name"`
	Key         string `json:"key"`
	IntervalMin int    `json:"interval_min"`
	SyncedID    string `json:"synced_id"`
	SyncedGen   int64  `json:"synced_gen"`
	Digest      string `json:"digest"`
	LastPush    int64  `json:"last_push"`
	LastPull    int64  `json:"last_pull"`
	LastCheck   int64  `json:"last_check"`
	LastError   string `json:"last_error"`
	Waiting     bool   `json:"waiting"`
	Conflict    *Mark  `json:"conflict"`
	Newer       *Mark  `json:"newer"`
	PullOnStart string `json:"pull_on_start"`
	Kept        string `json:"kept"`
}

type Device struct {
	Name   string `json:"name"`
	This   bool   `json:"this"`
	At     int64  `json:"at"`
	Latest bool   `json:"latest"`
}

type Status struct {
	Enabled     bool       `json:"enabled"`
	Folder      string     `json:"folder,omitempty"`
	DeviceName  string     `json:"device_name,omitempty"`
	IntervalMin int        `json:"interval_min,omitempty"`
	State       string     `json:"state"`
	LastPush    int64      `json:"last_push,omitempty"`
	LastPull    int64      `json:"last_pull,omitempty"`
	LastCheck   int64      `json:"last_check,omitempty"`
	LastError   string     `json:"last_error,omitempty"`
	Conflict    *Mark      `json:"conflict,omitempty"`
	Newer       *Mark      `json:"newer,omitempty"`
	PullOnStart bool       `json:"pull_on_start,omitempty"`
	Kept        string     `json:"kept,omitempty"`
	Devices     []Device   `json:"devices"`
	Providers   []Provider `json:"providers"`
	DataInCloud string     `json:"data_in_cloud,omitempty"`
	Encrypted   bool       `json:"encrypted"`
	Busy        bool       `json:"busy"`
}

var (
	ErrOff    = errors.New("cloud sync is off")
	ErrChoose = errors.New("this folder already holds a form.md workspace: choose which one to keep")
)

type Engine struct {
	DataDir string
	KeyFile string
	AtRest  *crypt.Key
	Version string
	Log     *slog.Logger
	Flush   func(context.Context)

	mu      sync.Mutex
	busy    bool
	db      *sql.DB
	version int64
	files   string
	last    string
}

func statePath(dataDir string) string { return filepath.Join(dataDir, stateName) }

func loadState(dataDir string, key *crypt.Key) (*State, error) {
	p := statePath(dataDir)
	var raw []byte
	var err error
	if key != nil {
		raw, err = key.ReadFile(p)
		if errors.Is(err, crypt.ErrNotSealed) {
			raw, err = os.ReadFile(p)
		}
	} else {
		raw, err = os.ReadFile(p)
	}
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var st State
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	if st.Folder == "" || len(st.Device) < 8 {
		return nil, nil
	}
	if st.IntervalMin <= 0 {
		st.IntervalMin = defaultInterval
	}
	return &st, nil
}

func saveState(dataDir string, key *crypt.Key, st *State) error {
	raw, _ := json.MarshalIndent(st, "", "  ")
	if key != nil {
		raw = key.Seal(raw)
	}
	return writeAtomic(statePath(dataDir), raw)
}

func (st *State) syncKey() (*crypt.Key, []byte, error) {
	b, err := hex.DecodeString(st.Key)
	if err != nil || len(b) != 32 {
		return nil, nil, errors.New("the saved sync key is damaged: turn sync off and on")
	}
	k, err := sealKey(b)
	return k, b, err
}

func markOf(h *Head) *Mark {
	return &Mark{Device: h.Device, Name: h.Name, At: h.CreatedAt, Head: h.ID}
}

func now() int64 { return time.Now().Unix() }

func (e *Engine) Status(ctx context.Context) Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.statusLocked()
}

func (e *Engine) statusLocked() Status {
	out := Status{State: "off", Providers: Providers(), DataInCloud: InCloudFolder(e.DataDir), Encrypted: e.AtRest != nil, Busy: e.busy, Devices: []Device{}}
	st, err := loadState(e.DataDir, e.AtRest)
	if err != nil {
		out.State, out.LastError = "error", err.Error()
		return out
	}
	if st == nil {
		return out
	}
	out.Enabled, out.Folder, out.DeviceName, out.IntervalMin = true, st.Folder, st.DeviceName, st.IntervalMin
	out.LastPush, out.LastPull, out.LastCheck, out.LastError = st.LastPush, st.LastPull, st.LastCheck, st.LastError
	out.Conflict, out.Newer, out.PullOnStart, out.Kept = st.Conflict, st.Newer, st.PullOnStart != "", st.Kept
	heads, _ := readHeads(st.Folder)
	top := latest(heads)
	for _, h := range heads {
		out.Devices = append(out.Devices, Device{Name: h.Name, This: h.Device == st.Device, At: h.CreatedAt, Latest: h == top})
	}
	switch {
	case st.PullOnStart != "":
		out.State = "restart"
	case st.Conflict != nil:
		out.State = "conflict"
	case st.Newer != nil:
		out.State = "newer"
	case st.LastError != "":
		out.State = "error"
	case st.Waiting:
		out.State = "waiting"
	default:
		out.State = "synced"
	}
	return out
}

func clean(folder string) (string, error) {
	folder = strings.TrimSpace(folder)
	if folder == "" {
		return "", errors.New("choose a folder")
	}
	if strings.HasPrefix(folder, "~") {
		home, _ := os.UserHomeDir()
		folder = filepath.Join(home, strings.TrimPrefix(strings.TrimPrefix(folder, "~"), string(filepath.Separator)))
	}
	return filepath.Abs(folder)
}

func (e *Engine) Enable(ctx context.Context, folder, passphrase, choice, name string, interval int) (Status, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	folder, err := clean(folder)
	if err != nil {
		return Status{}, err
	}
	data, _ := filepath.Abs(e.DataDir)
	if within(folder, data) || within(data, folder) {
		return Status{}, errors.New("the sync folder cannot be the data folder, inside it or around it: choose a folder of its own in Google Drive or iCloud Drive")
	}
	if len(passphrase) < 8 {
		return Status{}, errors.New("use a passphrase of at least 8 characters, and the same one on every device")
	}
	if old, _ := loadState(e.DataDir, e.AtRest); old != nil {
		return Status{}, errors.New("cloud sync is already on: turn it off first to change the folder")
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return Status{}, fmt.Errorf("the folder cannot be made: %w", err)
	}
	probe := filepath.Join(folder, ".form-md-write-check-"+randomHex(4))
	if err := os.WriteFile(probe, []byte("ok"), 0o600); err != nil {
		return Status{}, fmt.Errorf("form.md cannot write in that folder: %w", err)
	}
	os.Remove(probe)
	if name = strings.TrimSpace(name); name == "" {
		name, _ = os.Hostname()
	}
	if interval <= 0 || interval > 1440 {
		interval = defaultInterval
	}
	st := &State{Folder: folder, Device: randomHex(8), DeviceName: name, IntervalMin: interval}
	var key []byte
	if _, err := readMeta(folder); errors.Is(err, ErrNotFolder) {
		if key, err = createMeta(folder, passphrase, st.Device); err != nil {
			return Status{}, err
		}
		st.Key = hex.EncodeToString(key)
		if err := saveState(e.DataDir, e.AtRest, st); err != nil {
			return Status{}, err
		}
		e.Log.Info("cloud sync on: a new sync folder", "folder", folder)
		e.tickLocked(ctx, st, true)
		return e.statusLocked(), nil
	} else if err != nil {
		return Status{}, err
	}
	if key, err = openMeta(folder, passphrase); err != nil {
		return Status{}, err
	}
	st.Key = hex.EncodeToString(key)
	heads, _ := readHeads(folder)
	top := latest(heads)
	if top == nil {
		if err := saveState(e.DataDir, e.AtRest, st); err != nil {
			return Status{}, err
		}
		e.tickLocked(ctx, st, true)
		return e.statusLocked(), nil
	}
	switch choice {
	case "cloud":
		st.PullOnStart = top.ID
		st.Newer = markOf(top)
	case "this":
		if err := saveState(e.DataDir, e.AtRest, st); err != nil {
			return Status{}, err
		}
		if err := e.push(ctx, st, top, true); err != nil {
			st.LastError = err.Error()
		}
	default:
		return Status{}, ErrChoose
	}
	if err := saveState(e.DataDir, e.AtRest, st); err != nil {
		return Status{}, err
	}
	e.Log.Info("cloud sync on: joined a sync folder", "folder", folder, "kept", choice)
	return e.statusLocked(), nil
}

func (e *Engine) Disable() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.db != nil {
		e.db.Close()
		e.db = nil
	}
	err := os.Remove(statePath(e.DataDir))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	e.Log.Info("cloud sync off")
	return err
}

func (e *Engine) Now(ctx context.Context) (Status, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	st, err := loadState(e.DataDir, e.AtRest)
	if err != nil {
		return Status{}, err
	}
	if st == nil {
		return Status{}, ErrOff
	}
	e.tickLocked(ctx, st, true)
	return e.statusLocked(), nil
}

func (e *Engine) Resolve(ctx context.Context, keep string) (Status, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	st, err := loadState(e.DataDir, e.AtRest)
	if err != nil {
		return Status{}, err
	}
	if st == nil {
		return Status{}, ErrOff
	}
	heads, _ := readHeads(st.Folder)
	top := latest(heads)
	if top == nil {
		return Status{}, errors.New("the sync folder holds no snapshot yet")
	}
	switch keep {
	case "this":
		st.PullOnStart = ""
		if err := e.push(ctx, st, top, true); err != nil {
			st.LastError = err.Error()
		}
	case "cloud":
		st.PullOnStart, st.Newer, st.Conflict = top.ID, markOf(top), nil
	default:
		return Status{}, errors.New(`keep is "this" or "cloud"`)
	}
	if err := saveState(e.DataDir, e.AtRest, st); err != nil {
		return Status{}, err
	}
	return e.statusLocked(), nil
}

func (e *Engine) Run(ctx context.Context) {
	e.mu.Lock()
	left, _ := filepath.Glob(filepath.Join(e.DataDir, ".cloud-sync-*"))
	for _, p := range left {
		os.RemoveAll(p)
	}
	e.mu.Unlock()
	if hit := InCloudFolder(e.DataDir); hit != "" {
		e.Log.Warn("the data folder is inside a cloud-synced folder; a database there can be damaged when the cloud copies it half-written. Keep the data folder local and use Cloud sync in Admin settings instead", "data", e.DataDir, "cloud", hit)
	}
	wait := firstCheck
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		e.mu.Lock()
		st, err := loadState(e.DataDir, e.AtRest)
		wait = defaultInterval * time.Minute
		if err == nil && st != nil {
			e.tickLocked(ctx, st, false)
			wait = time.Duration(st.IntervalMin) * time.Minute
		}
		e.mu.Unlock()
	}
}

func (e *Engine) Final(ctx context.Context) {
	e.mu.Lock()
	defer e.mu.Unlock()
	defer func() {
		if e.db != nil {
			e.db.Close()
			e.db = nil
		}
	}()
	st, err := loadState(e.DataDir, e.AtRest)
	if err != nil || st == nil || st.PullOnStart != "" || st.Conflict != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finalTimeout)
	defer cancel()
	e.tickLocked(ctx, st, false)
}

func (e *Engine) flush(ctx context.Context) {
	if e.Flush != nil {
		e.Flush(ctx)
	}
}

func (e *Engine) localDigest(ctx context.Context) (string, error) {
	if e.db == nil {
		db, err := openRead(e.DataDir, e.AtRest)
		if err != nil {
			return "", err
		}
		db.SetMaxIdleConns(1)
		db.SetConnMaxLifetime(0)
		db.SetConnMaxIdleTime(0)
		e.db, e.last = db, ""
	}
	var v int64
	if err := e.db.QueryRowContext(ctx, "PRAGMA data_version").Scan(&v); err != nil {
		return "", err
	}
	var files strings.Builder
	_ = filesDigest(&files, e.DataDir)
	if e.last != "" && v == e.version && files.String() == e.files {
		return e.last, nil
	}
	d, err := digest(ctx, e.db, e.DataDir)
	if err != nil {
		return "", err
	}
	e.version, e.files, e.last = v, files.String(), d
	return d, nil
}

func (e *Engine) tickLocked(ctx context.Context, st *State, manual bool) {
	e.busy = true
	defer func() { e.busy = false }()
	err := e.tick(ctx, st)
	st.LastCheck = now()
	if err != nil {
		st.Waiting = errors.Is(err, ErrWaiting)
		if !st.Waiting {
			st.LastError = err.Error()
			e.Log.Warn("cloud sync", "err", err, "manual", manual)
		}
	} else {
		st.LastError, st.Waiting = "", false
	}
	if serr := saveState(e.DataDir, e.AtRest, st); serr != nil {
		e.Log.Warn("cloud sync state", "err", serr)
	}
}

func (e *Engine) tick(ctx context.Context, st *State) error {
	if st.PullOnStart != "" {
		return nil
	}
	_, key, err := st.syncKey()
	if err != nil {
		return err
	}
	if err := keyMatches(st.Folder, key); err != nil {
		return err
	}
	heads, complete := readHeads(st.Folder)
	top := latest(heads)
	e.flush(ctx)
	d, err := e.localDigest(ctx)
	if err != nil {
		return err
	}
	dirty := d != st.Digest
	st.Newer = nil
	switch {
	case top == nil:
		if !complete {
			return ErrWaiting
		}
		return e.push(ctx, st, nil, false)
	case top.ID == st.SyncedID || (top.Device == st.Device && st.Conflict == nil):
		st.SyncedID, st.SyncedGen, st.Conflict = top.ID, top.Gen, nil
		if dirty {
			return e.push(ctx, st, top, false)
		}
	case top.descends(st.SyncedID) && !dirty:
		if older(e.Version, top.Version) {
			return fmt.Errorf("%s saved this workspace with form.md %s: update form.md on this device to receive it", top.Name, top.Version)
		}
		st.Newer = markOf(top)
		if !arrived(st.Folder, top) {
			return ErrWaiting
		}
	default:
		if st.Conflict == nil || st.Conflict.Head != top.ID {
			e.Log.Warn("cloud sync: this device and another changed the workspace since they last agreed; choose which to keep in Admin settings, Cloud sync", "other", top.Name)
		}
		st.Conflict = markOf(top)
	}
	return nil
}

func (e *Engine) push(ctx context.Context, st *State, base *Head, replace bool) error {
	seal, _, err := st.syncKey()
	if err != nil {
		return err
	}
	e.flush(ctx)
	d, err := e.localDigest(ctx)
	if err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(e.DataDir, ".cloud-sync-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	plain := filepath.Join(tmp, "snapshot.tgz")
	if _, err := ops.Backup(ctx, e.DataDir, e.KeyFile, plain, func() bool { e.flush(ctx); return true }); err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	h := &Head{Format: 1, Device: st.Device, Name: st.DeviceName, Gen: 1, CreatedAt: time.Now().UnixMilli(), Version: e.Version}
	if base != nil {
		h.Gen, h.Parent = base.Gen+1, base.ID
		h.Lineage = append([]string{base.ID}, base.Lineage...)
		if len(h.Lineage) > lineageMax {
			h.Lineage = h.Lineage[:lineageMax]
		}
		if replace {
			h.Replaced = base.ID
		}
	}
	h.ID = fmt.Sprintf("%010d-%s-%s", h.Gen, st.Device[:8], randomHex(3))
	if err := os.MkdirAll(filepath.Join(st.Folder, snapshotsDir), 0o700); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(st.Folder, headsDir), 0o700); err != nil {
		return err
	}
	if h.Snapshot, h.Size, h.SHA256, err = writeSnapshot(st.Folder, h.ID, seal, plain); err != nil {
		return fmt.Errorf("writing to the sync folder: %w", err)
	}
	if err := writeHead(st.Folder, h); err != nil {
		return fmt.Errorf("writing to the sync folder: %w", err)
	}
	st.SyncedID, st.SyncedGen, st.Digest, st.LastPush = h.ID, h.Gen, d, now()
	st.Conflict, st.Newer = nil, nil
	heads, _ := readHeads(st.Folder)
	prune(st.Folder, st.Device, heads)
	e.Log.Info("cloud sync: pushed a snapshot", "gen", h.Gen, "bytes", h.Size)
	return nil
}

var backupSet = map[string]bool{
	store.FileName: true, store.FileName + "-wal": true, store.FileName + "-shm": true,
	"secret.key": true, crypt.MetaFile: true, "files": true, "acme": true, ops.LockFile: true,
}

func carryBack(old, dataDir string) {
	entries, err := os.ReadDir(old)
	if err != nil {
		return
	}
	for _, e := range entries {
		n := e.Name()
		if backupSet[n] || strings.HasPrefix(n, ".before-restore-") || strings.HasPrefix(n, ".form-md-restore-") {
			continue
		}
		dst := filepath.Join(dataDir, n)
		if _, err := os.Lstat(dst); err == nil {
			continue
		}
		_ = os.Rename(filepath.Join(old, n), dst)
	}
}

func versionParts(v string) [3]int {
	var out [3]int
	for i, p := range strings.SplitN(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".", 3) {
		n := 0
		for _, c := range p {
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int(c-'0')
		}
		out[i] = n
	}
	return out
}

func older(v, than string) bool {
	a, b := versionParts(v), versionParts(than)
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

func PullAtStart(ctx context.Context, dataDir, keyFile, version string, atRest *crypt.Key, log *slog.Logger) (bool, error) {
	st, err := loadState(dataDir, atRest)
	if err != nil || st == nil {
		return false, err
	}
	seal, key, err := st.syncKey()
	if err != nil {
		return false, err
	}
	if err := keyMatches(st.Folder, key); err != nil {
		return false, err
	}
	heads, _ := readHeads(st.Folder)
	top := latest(heads)
	if top == nil {
		return false, nil
	}
	forced := st.PullOnStart != ""
	keep := forced || (top.Replaced != "" && top.Replaced == st.SyncedID)
	if !forced {
		if top.ID == st.SyncedID || top.Device == st.Device || !top.descends(st.SyncedID) {
			return false, nil
		}
		db, err := openRead(dataDir, atRest)
		if err != nil {
			return false, err
		}
		d, err := digest(ctx, db, dataDir)
		db.Close()
		if err != nil {
			return false, err
		}
		if d != st.Digest {
			return false, nil
		}
	}
	if older(version, top.Version) {
		st.LastError = fmt.Sprintf("%s saved this workspace with form.md %s: update form.md on this device to receive it", top.Name, top.Version)
		log.Warn("cloud sync: " + st.LastError)
		return false, saveState(dataDir, atRest, st)
	}
	if !arrived(st.Folder, top) {
		log.Info("cloud sync: a newer snapshot is still arriving in the sync folder; starting with this device's copy", "from", top.Name)
		return false, nil
	}
	tmp, err := os.CreateTemp("", "form-md-sync-*.tgz")
	if err != nil {
		return false, err
	}
	plain := tmp.Name()
	tmp.Close()
	os.Remove(plain)
	defer os.Remove(plain)
	if err := openSnapshot(st.Folder, top, seal, plain); err != nil {
		return false, err
	}
	old, _, err := ops.Restore(ctx, dataDir, keyFile, plain)
	if err != nil {
		return false, fmt.Errorf("the snapshot from %s was not applied, this device's copy is unchanged: %w", top.Name, err)
	}
	if old != "" {
		carryBack(old, dataDir)
		if keep {
			st.Kept = old
		} else {
			os.RemoveAll(old)
		}
	}
	newKey, err := crypt.Load(dataDir, crypt.KeyPath(keyFile), true)
	if err != nil {
		return true, err
	}
	db, err := openRead(dataDir, newKey)
	if err != nil {
		return true, err
	}
	d, err := digest(ctx, db, dataDir)
	db.Close()
	if err != nil {
		return true, err
	}
	st.SyncedID, st.SyncedGen, st.Digest, st.LastPull = top.ID, top.Gen, d, now()
	st.PullOnStart, st.Conflict, st.Newer, st.LastError, st.Waiting = "", nil, nil, "", false
	if err := saveState(dataDir, newKey, st); err != nil {
		return true, err
	}
	log.Info("cloud sync: started with the newest snapshot", "from", top.Name, "gen", top.Gen, "kept_previous", st.Kept)
	return true, nil
}
