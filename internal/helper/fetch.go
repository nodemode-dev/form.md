package helper

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
)

const (
	together = 6
	maxFile  = 1 << 30
)

type counted struct {
	r io.Reader
	m *Manager
	t *Task
}

func (c counted) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	c.m.mu.Lock()
	c.t.Done += int64(n)
	c.m.mu.Unlock()
	return n, err
}

func (m *Manager) fetch(ctx context.Context, b bundle, t *Task) error {
	ctx, cancel := context.WithTimeout(ctx, wait)
	defer cancel()
	part := m.at(b.dir + ".part")
	if err := os.RemoveAll(part); err != nil {
		return errRoom
	}
	if err := os.MkdirAll(part, 0o700); err != nil {
		return errRoom
	}
	defer os.RemoveAll(part)
	var wg sync.WaitGroup
	var once sync.Once
	var first error
	slots := make(chan struct{}, together)
	for _, a := range b.list {
		slots <- struct{}{}
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func() {
			defer func() { <-slots; wg.Done() }()
			if err := m.one(ctx, a, part, t); err != nil {
				once.Do(func() { first = err; cancel() })
			}
		}()
	}
	wg.Wait()
	if first != nil {
		return first
	}
	if err := ctx.Err(); err != nil {
		return errors.New("the download was stopped")
	}
	if err := os.WriteFile(filepath.Join(part, done), nil, 0o600); err != nil {
		return errRoom
	}
	if err := os.RemoveAll(m.at(b.dir)); err != nil {
		return errRoom
	}
	return os.Rename(part, m.at(b.dir))
}

var (
	errRoom   = errors.New("the files could not be written; check that there is enough room on this computer")
	errUnpack = errors.New("the download could not be unpacked")
)

func (m *Manager) one(ctx context.Context, a asset, dir string, t *Task) error {
	host := a.URL
	if u, err := url.Parse(a.URL); err == nil {
		host = u.Host
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.URL, nil)
	if err != nil {
		return err
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return fmt.Errorf("the download did not work; check that this computer can reach %s", host)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %d", host, resp.StatusCode)
	}
	tmp, err := os.CreateTemp(dir, "get-*")
	if err != nil {
		return errRoom
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, sum), io.LimitReader(counted{resp.Body, m, t}, a.Size+1))
	if err != nil {
		return errors.New("the download stopped before it was complete")
	}
	if n != a.Size || hex.EncodeToString(sum.Sum(nil)) != a.SHA256 {
		return errors.New("the download is not the file form.md knows, so it was thrown away")
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return err
	}
	switch {
	case a.To != "":
		return put(dir, a.To, tmp, 0o600)
	case strings.HasSuffix(a.URL, ".whl"):
		return wheel(tmp, n, filepath.Join(dir, "site"))
	}
	return python(tmp, dir)
}

func put(dir, name string, r io.Reader, mode os.FileMode) error {
	if !filepath.IsLocal(filepath.FromSlash(name)) {
		return errUnpack
	}
	to := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return errRoom
	}
	f, err := os.OpenFile(to, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return errRoom
	}
	_, err = io.Copy(f, io.LimitReader(r, maxFile))
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return errRoom
	}
	return nil
}

func wheel(f *os.File, size int64, dir string) error {
	z, err := zip.NewReader(f, size)
	if err != nil {
		return errUnpack
	}
	for _, x := range z.File {
		if x.FileInfo().IsDir() || strings.Contains(x.Name, ".data/") {
			continue
		}
		r, err := x.Open()
		if err != nil {
			return errUnpack
		}
		err = put(dir, x.Name, r, 0o600)
		r.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func python(f *os.File, dir string) error {
	g, err := gzip.NewReader(f)
	if err != nil {
		return errUnpack
	}
	tr := tar.NewReader(g)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return errUnpack
		}
		if skip(h.Name) {
			continue
		}
		switch h.Typeflag {
		case tar.TypeReg:
			mode := os.FileMode(0o600)
			if h.Mode&0o111 != 0 {
				mode = 0o700
			}
			if err := put(dir, h.Name, tr, mode); err != nil {
				return err
			}
		case tar.TypeSymlink:
			to := path.Join(path.Dir(h.Name), h.Linkname)
			if path.IsAbs(h.Linkname) || !filepath.IsLocal(filepath.FromSlash(h.Name)) || !filepath.IsLocal(filepath.FromSlash(to)) {
				return errUnpack
			}
			at := filepath.Join(dir, filepath.FromSlash(h.Name))
			if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
				return errRoom
			}
			if err := os.Symlink(filepath.FromSlash(h.Linkname), at); err != nil {
				return errRoom
			}
		}
	}
}
