package cloudsync

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/crypt"
	"golang.org/x/crypto/scrypt"
)

const (
	metaName     = "form-md-sync.json"
	headsDir     = "heads"
	snapshotsDir = "snapshots"
	snapshotExt  = ".fmsync"
	lineageMax   = 64
	keepOthers   = 3
)

var (
	ErrPassphrase = errors.New("the passphrase does not open this sync folder")
	ErrNotFolder  = errors.New("this folder does not hold a form.md sync")
	ErrWaiting    = errors.New("the newest snapshot has not finished arriving in this folder yet")
)

type meta struct {
	Format    int    `json:"format"`
	Salt      string `json:"salt"`
	Check     string `json:"check"`
	CreatedAt int64  `json:"created_at"`
	CreatedBy string `json:"created_by"`
}

type Head struct {
	Format    int      `json:"format"`
	Device    string   `json:"device"`
	Name      string   `json:"name"`
	ID        string   `json:"id"`
	Gen       int64    `json:"gen"`
	Parent    string   `json:"parent"`
	Lineage   []string `json:"lineage"`
	Replaced  string   `json:"replaced,omitempty"`
	Snapshot  string   `json:"snapshot"`
	Size      int64    `json:"size"`
	SHA256    string   `json:"sha256"`
	CreatedAt int64    `json:"created_at"`
	Version   string   `json:"version"`
}

func (h *Head) descends(id string) bool {
	if id == "" {
		return false
	}
	if h.ID == id || h.Parent == id {
		return true
	}
	for _, l := range h.Lineage {
		if l == id {
			return true
		}
	}
	return false
}

func derive(passphrase string, salt []byte) ([]byte, error) {
	return scrypt.Key([]byte(passphrase), salt, 1<<15, 8, 1, 32)
}

func checkOf(key []byte) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte("form.md cloud sync v1"))
	return hex.EncodeToString(m.Sum(nil))
}

func readMeta(folder string) (*meta, error) {
	p := filepath.Join(folder, metaName)
	if !ready(p) {
		return nil, ErrNotFolder
	}
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var m meta
	if err := json.Unmarshal(raw, &m); err != nil || m.Format != 1 || m.Salt == "" || m.Check == "" {
		return nil, fmt.Errorf("%s is not a form.md sync file", p)
	}
	return &m, nil
}

func createMeta(folder, passphrase, device string) ([]byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key, err := derive(passphrase, salt)
	if err != nil {
		return nil, err
	}
	for _, d := range []string{folder, filepath.Join(folder, headsDir), filepath.Join(folder, snapshotsDir)} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
	}
	raw, _ := json.MarshalIndent(meta{Format: 1, Salt: base64.StdEncoding.EncodeToString(salt), Check: checkOf(key), CreatedAt: time.Now().Unix(), CreatedBy: device}, "", "  ")
	return key, writeAtomic(filepath.Join(folder, metaName), raw)
}

func openMeta(folder, passphrase string) ([]byte, error) {
	m, err := readMeta(folder)
	if err != nil {
		return nil, err
	}
	salt, err := base64.StdEncoding.DecodeString(m.Salt)
	if err != nil {
		return nil, err
	}
	key, err := derive(passphrase, salt)
	if err != nil {
		return nil, err
	}
	if !hmac.Equal([]byte(checkOf(key)), []byte(m.Check)) {
		return nil, ErrPassphrase
	}
	return key, nil
}

func keyMatches(folder string, key []byte) error {
	m, err := readMeta(folder)
	if err != nil {
		return err
	}
	if !hmac.Equal([]byte(checkOf(key)), []byte(m.Check)) {
		return errors.New("the sync folder was set up again with another passphrase: turn sync off and on to join it")
	}
	return nil
}

func sealKey(key []byte) (*crypt.Key, error) {
	return crypt.Parse([]byte(hex.EncodeToString(key)))
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".part-" + randomHex(4)
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if serr := f.Sync(); err == nil {
		err = serr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func readHeads(folder string) ([]*Head, bool) {
	dir := filepath.Join(folder, headsDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, true
	}
	complete := true
	var out []*Head
	for _, e := range entries {
		n := e.Name()
		if strings.HasPrefix(n, ".") && strings.HasSuffix(n, ".json.icloud") {
			ready(filepath.Join(dir, strings.TrimSuffix(strings.TrimPrefix(n, "."), ".icloud")))
			complete = false
			continue
		}
		if e.IsDir() || !strings.HasSuffix(n, ".json") || strings.Contains(n, ".part-") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			complete = false
			continue
		}
		var h Head
		if json.Unmarshal(raw, &h) != nil || h.Format != 1 || h.ID == "" || h.Device+".json" != n {
			continue
		}
		out = append(out, &h)
	}
	return out, complete
}

func newer(a, b *Head) bool {
	if a.Gen != b.Gen {
		return a.Gen > b.Gen
	}
	if a.CreatedAt != b.CreatedAt {
		return a.CreatedAt > b.CreatedAt
	}
	return a.Device > b.Device
}

func latest(heads []*Head) *Head {
	var top *Head
	for _, h := range heads {
		if top == nil || newer(h, top) {
			top = h
		}
	}
	return top
}

func snapshotPath(folder string, h *Head) string {
	return filepath.Join(folder, snapshotsDir, filepath.Base(h.Snapshot))
}

func arrived(folder string, h *Head) bool {
	p := snapshotPath(folder, h)
	if !ready(p) {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && st.Size() == h.Size
}

func writeSnapshot(folder, id string, key *crypt.Key, plain string) (name string, size int64, sum string, err error) {
	in, err := os.Open(plain)
	if err != nil {
		return "", 0, "", err
	}
	defer in.Close()
	name = id + snapshotExt
	final := filepath.Join(folder, snapshotsDir, name)
	tmp := final + ".part-" + randomHex(4)
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", 0, "", err
	}
	h := sha256.New()
	counted := &counter{w: io.MultiWriter(out, h)}
	enc := key.Writer(counted)
	_, err = io.Copy(enc, in)
	if cerr := enc.Close(); err == nil {
		err = cerr
	}
	if serr := out.Sync(); err == nil {
		err = serr
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, final)
	}
	if err != nil {
		os.Remove(tmp)
		return "", 0, "", err
	}
	return name, counted.n, hex.EncodeToString(h.Sum(nil)), nil
}

type counter struct {
	w io.Writer
	n int64
}

func (c *counter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

func openSnapshot(folder string, h *Head, key *crypt.Key, dst string) error {
	p := snapshotPath(folder, h)
	if !arrived(folder, h) {
		return ErrWaiting
	}
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	sum := sha256.New()
	_, err = io.Copy(sum, f)
	f.Close()
	if err != nil {
		return err
	}
	if hex.EncodeToString(sum.Sum(nil)) != h.SHA256 {
		return ErrWaiting
	}
	src, err := key.Open(p)
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, src)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if errors.Is(err, crypt.ErrCorrupt) {
		return ErrPassphrase
	}
	return err
}

func writeHead(folder string, h *Head) error {
	raw, _ := json.MarshalIndent(h, "", "  ")
	return writeAtomic(filepath.Join(folder, headsDir, h.Device+".json"), raw)
}

func prune(folder, device string, heads []*Head) {
	keep := map[string]bool{}
	for _, h := range heads {
		keep[filepath.Base(h.Snapshot)] = true
	}
	dir := filepath.Join(folder, snapshotsDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var own []string
	for _, e := range entries {
		n := e.Name()
		if strings.Contains(n, ".part-") {
			if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 24*time.Hour && strings.Contains(n, "-"+device[:8]+"-") {
				os.Remove(filepath.Join(dir, n))
			}
			continue
		}
		if strings.HasSuffix(n, snapshotExt) && strings.Contains(n, "-"+device[:8]+"-") && !keep[n] {
			own = append(own, n)
		}
	}
	sort.Strings(own)
	for i := 0; i < len(own)-keepOthers; i++ {
		os.Remove(filepath.Join(dir, own[i]))
	}
}
