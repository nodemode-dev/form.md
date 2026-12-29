package meeting

import (
	"encoding/binary"
	"errors"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/nodemode-ai/form.md/internal/speech"
)

const (
	frame    = speech.Rate / 5
	silence  = 120
	maxHours = 4
	maxAudio = maxHours * 3600 * speech.Rate
	maxPiece = 60 * speech.Rate * 2
)

var channelName = regexp.MustCompile(`^[a-z0-9]{1,24}$`)

type piece struct {
	at, n int64
	name  string
}

func (s *Service) folder(id, channel string) string {
	return filepath.Join(s.DataDir, "meetings", id, channel)
}

func (s *Service) pieces(id, channel string) ([]piece, int64, error) {
	list, err := os.ReadDir(s.folder(id, channel))
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	var out []piece
	for _, f := range list {
		a, b, ok := strings.Cut(strings.TrimSuffix(f.Name(), ".pcm"), "-")
		if !ok || !strings.HasSuffix(f.Name(), ".pcm") {
			continue
		}
		at, err1 := strconv.ParseInt(a, 10, 64)
		n, err2 := strconv.ParseInt(b, 10, 64)
		if err1 == nil && err2 == nil {
			out = append(out, piece{at, n, f.Name()})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].at < out[j].at })
	var end int64
	for _, p := range out {
		end = max(end, p.at+p.n)
	}
	return out, end, nil
}

func (s *Service) keep(id, channel string, at int64, pcm []int16) error {
	dir := s.folder(id, channel)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw := make([]byte, len(pcm)*2)
	for i, v := range pcm {
		binary.LittleEndian.PutUint16(raw[i*2:], uint16(v))
	}
	return s.Store.Key.WriteFile(filepath.Join(dir, strconv.FormatInt(at, 10)+"-"+strconv.Itoa(len(pcm))+".pcm"), raw, 0o600)
}

func (s *Service) audio(id, channel string, from, to int64) ([]int16, error) {
	list, _, err := s.pieces(id, channel)
	if err != nil {
		return nil, err
	}
	out := make([]int16, max(0, to-from))
	for _, p := range list {
		if p.at+p.n <= from || p.at >= to {
			continue
		}
		raw, err := s.Store.Key.ReadFile(filepath.Join(s.folder(id, channel), p.name))
		if err != nil {
			return nil, err
		}
		for i := int64(0); i+1 < int64(len(raw)); i += 2 {
			if at := p.at + i/2 - from; at >= 0 && at < int64(len(out)) {
				out[at] = int16(binary.LittleEndian.Uint16(raw[i:]))
			}
		}
	}
	return out, nil
}

func (s *Service) dropAudio(id string) {
	if err := os.RemoveAll(filepath.Join(s.DataDir, "meetings", id)); err != nil {
		s.Log.Warn("meeting: audio", "meeting", id, "err", err)
	}
}

func loudness(pcm []int16) float64 {
	if len(pcm) == 0 {
		return 0
	}
	var sum float64
	for _, v := range pcm {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(pcm)))
}

func quiet(pcm []int16) bool {
	for i := 0; i < len(pcm); i += frame {
		if loudness(pcm[i:min(len(pcm), i+frame)]) > silence {
			return false
		}
	}
	return true
}

func cutAt(pcm []int16, from int) int {
	best, at := math.MaxFloat64, len(pcm)
	for i := from; i+frame <= len(pcm); i += frame / 2 {
		if l := loudness(pcm[i : i+frame]); l <= best {
			best, at = l, i+frame/2
		}
	}
	return at
}

func loudest(pcm []int16, size int) []int16 {
	if len(pcm) <= size {
		return pcm
	}
	best, at := -1.0, 0
	for i := 0; i+size <= len(pcm); i += size / 3 {
		if l := loudness(pcm[i : i+size]); l > best {
			best, at = l, i
		}
	}
	return pcm[at : at+size]
}
