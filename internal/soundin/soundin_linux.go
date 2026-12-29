package soundin

import (
	"context"
	"sync"
	"time"

	"github.com/jfreymuth/pulse"
	"github.com/jfreymuth/pulse/proto"
)

const (
	follow = 2 * time.Second
	recall = 30 * time.Second
)

var known struct {
	sync.Mutex
	at time.Time
	ok bool
}

func connect() (*pulse.Client, error) {
	return pulse.NewClient(pulse.ClientApplicationName("form.md"), pulse.ClientTimeout(5*time.Second))
}

func Available() map[string]bool {
	known.Lock()
	defer known.Unlock()
	if known.at.IsZero() || time.Since(known.at) > recall {
		c, err := connect()
		if known.ok = err == nil; known.ok {
			c.Close()
		}
		known.at = time.Now()
	}
	return map[string]bool{Mic: known.ok, Call: known.ok}
}

func source(c *pulse.Client, kind string) (string, pulse.RecordOption, error) {
	if kind == Call {
		x, err := c.DefaultSink()
		if err != nil {
			return "", nil, err
		}
		return x.ID(), pulse.RecordMonitor(x), nil
	}
	x, err := c.DefaultSource()
	if err != nil {
		return "", nil, err
	}
	return x.ID(), pulse.RecordSource(x), nil
}

func open(ctx context.Context, kind string, to *sink, ready func()) error {
	c, err := connect()
	if err != nil {
		return err
	}
	defer c.Close()
	name := map[string]string{Mic: "Microphone", Call: "Sound of a call"}[kind]
	var stream *pulse.RecordStream
	from := ""
	defer func() {
		if stream != nil {
			stream.Close()
		}
	}()
	tick := time.NewTicker(follow)
	defer tick.Stop()
	for misses := 0; ; {
		id, opt, err := source(c, kind)
		switch {
		case err != nil:
			if misses++; misses > 5 || from == "" {
				return err
			}
		case id != from || stream == nil || stream.Closed():
			if stream != nil {
				stream.Close()
			}
			stream, err = c.NewRecord(pulse.NewWriter(to, proto.FormatInt16LE), opt, pulse.RecordMono, pulse.RecordSampleRate(Rate), pulse.RecordLatency(0.1), pulse.RecordMediaName(name))
			if err != nil {
				return err
			}
			stream.Start()
			from, misses = id, 0
			ready()
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}
