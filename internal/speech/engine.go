package speech

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/nowindow"
)

const (
	Rate       = 16000
	alike      = 0.9
	batch      = 40
	batchAudio = 10 * 60 * Rate
)

var ErrMissing = httpx.Fail(http.StatusConflict, "no_speech", "speech recognition is not installed on this computer")

type Engine struct {
	dir    string
	source string
	client *http.Client
	log    *slog.Logger
	turn   chan struct{}

	OnInstalled func(model string)
	Chosen      func() string

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.Mutex
	task   *Task
}

type Span struct {
	Start float64
	End   float64
	Text  string
}

type Turn struct {
	Start   float64
	End     float64
	Speaker int
}

type Heard struct {
	Text string `json:"text"`
	Lang string `json:"lang"`
}

func New(dataDir string, client *http.Client, log *slog.Logger) *Engine {
	ctx, cancel := context.WithCancel(context.Background())
	e := &Engine{dir: filepath.Join(dataDir, "speech"), source: releases, client: client, log: log, turn: make(chan struct{}, 1), ctx: ctx, cancel: cancel}
	_ = os.RemoveAll(filepath.Join(e.dir, "tmp"))
	return e
}

func (e *Engine) Stop() {
	e.cancel()
	e.wg.Wait()
}

func (e *Engine) chosen() string {
	if e.Chosen == nil {
		return ""
	}
	return e.Chosen()
}

func (e *Engine) exe(name string) string {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join("bin", name)
}

func threads() string {
	return strconv.Itoa(max(1, min(4, runtime.NumCPU()-1)))
}

func WAV(pcm []int16) []byte {
	var b bytes.Buffer
	b.Grow(44 + len(pcm)*2)
	n := uint32(len(pcm) * 2)
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, n+36)
	b.WriteString("WAVEfmt ")
	_ = binary.Write(&b, binary.LittleEndian, []uint32{16})
	_ = binary.Write(&b, binary.LittleEndian, []uint16{1, 1})
	_ = binary.Write(&b, binary.LittleEndian, []uint32{Rate, Rate * 2})
	_ = binary.Write(&b, binary.LittleEndian, []uint16{2, 16})
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, n)
	_ = binary.Write(&b, binary.LittleEndian, pcm)
	return b.Bytes()
}

func passed() []string {
	var out []string
	for _, k := range []string{"PATH", "HOME", "TMPDIR", "TMP", "TEMP", "SYSTEMROOT", "WINDIR", "USERPROFILE", "LANG"} {
		if v := os.Getenv(k); v != "" {
			out = append(out, k+"="+v)
		}
	}
	return out
}

func (e *Engine) run(ctx context.Context, clips [][]int16, tool string, args ...string) (string, error) {
	select {
	case e.turn <- struct{}{}:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	defer func() { <-e.turn }()
	if err := os.MkdirAll(filepath.Join(e.dir, "tmp"), 0o700); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(filepath.Join(e.dir, "tmp"), "run-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	total := 0
	for i, c := range clips {
		total += len(c)
		name := filepath.Join(tmp, strconv.Itoa(i)+".wav")
		if err := os.WriteFile(name, WAV(c), 0o600); err != nil {
			return "", err
		}
		args = append(args, filepath.Join("tmp", filepath.Base(tmp), strconv.Itoa(i)+".wav"))
	}
	limit := 2*time.Minute + time.Duration(total/Rate)*6*time.Second
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	cmd := nowindow.CommandContext(ctx, filepath.Join(e.dir, e.exe(tool)), args...)
	cmd.Dir, cmd.Env = e.dir, passed()
	var out, bad bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &bad
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		last := strings.TrimSpace(bad.String())
		e.log.Warn("speech: program", "tool", tool, "err", err, "said", last[max(0, len(last)-400):])
		return "", httpx.Fail(http.StatusBadGateway, "speech_failed", "the speech program stopped before it was done")
	}
	return out.String() + "\n" + bad.String(), nil
}

func (e *Engine) words(lang string) ([]string, error) {
	m := e.model()
	if !e.base() || m == "" {
		return nil, ErrMissing
	}
	args := []string{"--whisper-encoder=" + m + "-encoder.onnx", "--whisper-decoder=" + m + "-decoder.onnx", "--tokens=" + m + "-tokens.txt", "--whisper-tail-paddings=300", "--num-threads=" + threads()}
	if lang = Language(lang); lang != "" {
		args = append(args, "--whisper-language="+lang)
	}
	return args, nil
}

var languages = map[string]bool{}

func init() {
	for _, l := range strings.Fields("en zh de es ru ko fr ja pt tr pl ca nl ar sv it id hi fi vi he uk el ms cs ro da hu ta no th ur hr bg lt la mi ml cy sk te fa lv bn sr az sl kn et mk br eu is hy ne mn bs kk sq sw gl mr pa si km sn yo so af oc ka be tg sd gu am yi lo uz fo ht ps tk nn mt sa lb my bo tl mg as tt haw ln ha ba jw su") {
		languages[l] = true
	}
}

func Language(code string) string {
	l := strings.ToLower(strings.SplitN(code, "-", 2)[0])
	if l == "nb" {
		l = "no"
	}
	if languages[l] {
		return l
	}
	return ""
}

var spanLine = regexp.MustCompile(`(?m)^(\d+\.\d+) -- (\d+\.\d+): ?(.*)$`)

func (e *Engine) Live(ctx context.Context, pcm []int16, lang string) ([]Span, error) {
	args, err := e.words(lang)
	if err != nil {
		return nil, err
	}
	pcm = append(append(make([]int16, 0, len(pcm)+Rate), pcm...), make([]int16, Rate)...)
	out, err := e.run(ctx, [][]int16{pcm}, "sherpa-onnx-vad-with-offline-asr", append(args, "--silero-vad-model=vad.onnx", "--silero-vad-max-speech-duration=20")...)
	if err != nil {
		return nil, err
	}
	var list []Span
	for _, m := range spanLine.FindAllStringSubmatch(out, -1) {
		a, _ := strconv.ParseFloat(m[1], 64)
		b, _ := strconv.ParseFloat(m[2], 64)
		if text := Clean(m[3]); text != "" {
			list = append(list, Span{a, b, text})
		}
	}
	return list, nil
}

func (e *Engine) Words(ctx context.Context, clips [][]int16, lang string, step func(done int)) ([]Heard, error) {
	out := make([]Heard, 0, len(clips))
	for len(clips) > 0 {
		n, size := 0, 0
		for n < len(clips) && n < batch && (n == 0 || size+len(clips[n]) < batchAudio) {
			size += len(clips[n])
			n++
		}
		args, err := e.words(lang)
		if err != nil {
			return nil, err
		}
		text, err := e.run(ctx, clips[:n], "sherpa-onnx-offline", args...)
		if err != nil {
			return nil, err
		}
		got := 0
		for _, line := range strings.Split(text, "\n") {
			if line = strings.TrimSpace(line); !strings.HasPrefix(line, `{"lang"`) {
				continue
			}
			var h Heard
			if err := json.Unmarshal([]byte(line), &h); err != nil {
				h = Heard{}
			}
			h.Text = Clean(h.Text)
			out = append(out, h)
			got++
		}
		if got != n {
			return nil, httpx.Fail(http.StatusBadGateway, "speech_failed", "the speech program gave an answer that could not be read")
		}
		clips = clips[n:]
		if step != nil {
			step(len(out))
		}
	}
	return out, nil
}

var turnLine = regexp.MustCompile(`(?m)^(\d+\.\d+) -- (\d+\.\d+) speaker_(\d+)`)

func (e *Engine) Speakers(ctx context.Context, pcm []int16, count int) ([]Turn, error) {
	if !e.base() {
		return nil, ErrMissing
	}
	args := []string{"--segmentation.pyannote-model=turns.onnx", "--embedding.model=voices.onnx", "--segmentation.num-threads=" + threads(), "--embedding.num-threads=" + threads()}
	if count > 0 {
		args = append(args, "--clustering.num-clusters="+strconv.Itoa(count))
	} else {
		args = append(args, "--clustering.cluster-threshold="+strconv.FormatFloat(alike, 'f', -1, 64))
	}
	out, err := e.run(ctx, [][]int16{pcm}, "sherpa-onnx-offline-speaker-diarization", args...)
	if err != nil {
		return nil, err
	}
	var list []Turn
	for _, m := range turnLine.FindAllStringSubmatch(out, -1) {
		a, _ := strconv.ParseFloat(m[1], 64)
		b, _ := strconv.ParseFloat(m[2], 64)
		n, _ := strconv.Atoi(m[3])
		if b > a {
			list = append(list, Turn{a, b, n})
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Start < list[j].Start })
	return list, nil
}

var spokenIn = regexp.MustCompile(`(?m)^([a-z]{2,3})\s*$`)

func (e *Engine) Detect(ctx context.Context, pcm []int16) (string, error) {
	m := e.model()
	if !e.base() || m == "" {
		return "", ErrMissing
	}
	if len(pcm) > 30*Rate {
		pcm = pcm[:30*Rate]
	}
	out, err := e.run(ctx, [][]int16{pcm}, "sherpa-onnx-offline-language-identification", "--whisper-encoder="+m+"-encoder.onnx", "--whisper-decoder="+m+"-decoder.onnx", "--num-threads="+threads())
	if err != nil {
		return "", err
	}
	if got := spokenIn.FindStringSubmatch(out); got != nil {
		return Language(got[1]), nil
	}
	return "", nil
}

var noise = regexp.MustCompile(`\[[^\]]{1,40}\]|\((?:[A-Z][A-Z ]{2,30}|[a-z]+ing|[a-z]+ (?:[a-z]+ing|music|playing))\)|\x{266A}+`)

func Clean(text string) string {
	text = strings.Join(strings.Fields(noise.ReplaceAllString(text, " ")), " ")
	if strings.Trim(text, ".,!?-… ") == "" {
		return ""
	}
	return loop(text)
}

func loop(text string) string {
	w := strings.Fields(text)
	for size := 1; size <= 12; size++ {
		for i := 0; i+size*4 <= len(w); i++ {
			n := 1
			for i+(n+1)*size <= len(w) && strings.EqualFold(strings.Join(w[i:i+size], " "), strings.Join(w[i+n*size:i+(n+1)*size], " ")) {
				n++
			}
			if n >= 4 {
				return strings.Join(append(append([]string{}, w[:i+size]...), w[i+n*size:]...), " ")
			}
		}
	}
	return text
}

func Samples(r io.Reader, limit int64) ([]int16, error) {
	raw, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limit {
		return nil, errors.New("too long")
	}
	out := make([]int16, len(raw)/2)
	for i := range out {
		out[i] = int16(binary.LittleEndian.Uint16(raw[i*2:]))
	}
	return out, nil
}
