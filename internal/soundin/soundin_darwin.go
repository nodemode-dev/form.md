package soundin

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/nowindow"
)

const helperEnv = "FORMMD_SOUND_HELPER"

func Available() map[string]bool {
	return map[string]bool{Call: os.Getenv(helperEnv) != ""}
}

func open(ctx context.Context, kind string, to *sink, ready func()) error {
	path := os.Getenv(helperEnv)
	if path == "" || kind != Call {
		return errors.New("there is no helper")
	}
	cmd := nowindow.CommandContext(ctx, path, "--system-sound")
	cmd.WaitDelay = 3 * time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	cmd.Cancel = in.Close
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	said, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	last := make(chan string, 1)
	go func() {
		line := ""
		for s := bufio.NewScanner(said); s.Scan(); {
			if x := strings.TrimSpace(s.Text()); x == "ready" {
				ready()
			} else if x != "" {
				line = x
			}
		}
		last <- line
	}()
	_, err = io.Copy(to, out)
	why := <-last
	if e := cmd.Wait(); err == nil {
		err = e
	}
	if why != "" {
		return errors.New(why)
	}
	return err
}
