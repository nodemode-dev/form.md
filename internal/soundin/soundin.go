package soundin

import (
	"context"
	"errors"
	"sync"
	"time"
)

const (
	Mic  = "mic"
	Call = "call"

	Rate = 16000

	bytesASecond = Rate * 2
	pace         = 250 * time.Millisecond
	late         = 600 * time.Millisecond
	keep         = 200 * time.Millisecond
)

var ErrNone = errors.New("the sound of this computer cannot be recorded here")

type sink struct {
	mu   sync.Mutex
	buf  []byte
	wake chan struct{}
}

func (s *sink) Write(b []byte) (int, error) {
	s.mu.Lock()
	s.buf = append(s.buf, b...)
	s.mu.Unlock()
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return len(b), nil
}

func (s *sink) take() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.buf) &^ 1
	out := s.buf[:n:n]
	s.buf = append([]byte(nil), s.buf[n:]...)
	return out
}

func sizeOf(d time.Duration) int64 {
	return int64(d) * bytesASecond / int64(time.Second) &^ 1
}

func Listen(ctx context.Context, kind string, put func([]byte) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	in := &sink{wake: make(chan struct{}, 1)}
	began, failed := make(chan struct{}), make(chan error, 1)
	var once sync.Once
	go func() { failed <- open(ctx, kind, in, func() { once.Do(func() { close(began) }) }) }()
	select {
	case <-began:
	case err := <-failed:
		return errors.Join(ErrNone, err)
	case <-ctx.Done():
		return ctx.Err()
	}
	start, sent := time.Now(), int64(0)
	in.take()
	if err := put(nil); err != nil {
		return err
	}
	tick := time.NewTicker(pace)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-failed:
			return err
		case <-in.wake:
		case <-tick.C:
		}
		b := in.take()
		due := sizeOf(time.Since(start))
		if gap := due - sent - int64(len(b)); gap > sizeOf(late) {
			b = append(make([]byte, gap-sizeOf(keep)), b...)
		}
		if len(b) == 0 {
			continue
		}
		if err := put(b); err != nil {
			return err
		}
		sent += int64(len(b))
	}
}
