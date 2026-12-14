package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/nodemode-ai/form.md/internal/app"
	"github.com/nodemode-ai/form.md/internal/cloudsync"
	"github.com/nodemode-ai/form.md/internal/config"
	"github.com/nodemode-ai/form.md/internal/crypt"
	"github.com/nodemode-ai/form.md/internal/ops"
	"github.com/nodemode-ai/form.md/internal/store"
)

func syncTool(ctx context.Context, cfg config.Config, args []string) int {
	usageLine := "usage: form-md sync status | now | off | keep this|cloud | on FOLDER [--keep this|cloud] [--name DEVICE]"
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, usageLine)
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintln(os.Stderr, "form-md sync:", err)
		return 1
	}
	key, err := crypt.Load(cfg.DataDir, crypt.KeyPath(cfg.KeyFile), store.HasData(cfg.DataDir))
	if err != nil {
		return fail(err)
	}
	e := &cloudsync.Engine{DataDir: cfg.DataDir, KeyFile: cfg.KeyFile, AtRest: key, Version: app.Version, Log: slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))}
	if args[0] == "status" {
		printSync(e.Status(ctx))
		return 0
	}
	unlock, err := ops.Lock(cfg.DataDir)
	if err != nil {
		if errors.Is(err, ops.ErrBusy) {
			return fail(errors.New("the server is running on this data directory: use Cloud sync in Admin settings, or stop the server first"))
		}
		return fail(err)
	}
	defer unlock()
	var st cloudsync.Status
	switch args[0] {
	case "now":
		st, err = e.Now(ctx)
	case "off":
		err = e.Disable()
		st = e.Status(ctx)
	case "keep":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, usageLine)
			return 2
		}
		st, err = e.Resolve(ctx, args[1])
	case "on":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, usageLine)
			return 2
		}
		keep, name := "", ""
		for i := 2; i < len(args); i++ {
			switch {
			case args[i] == "--keep" && i+1 < len(args):
				i++
				keep = args[i]
			case args[i] == "--name" && i+1 < len(args):
				i++
				name = args[i]
			default:
				fmt.Fprintln(os.Stderr, usageLine)
				return 2
			}
		}
		pass := os.Getenv("FORMMD_SYNC_PASSPHRASE")
		if pass == "" {
			fmt.Fprint(os.Stderr, "sync passphrase (the same on every device): ")
			line, rerr := bufio.NewReader(os.Stdin).ReadString('\n')
			if rerr != nil && line == "" {
				return fail(errors.New("no passphrase: set FORMMD_SYNC_PASSPHRASE or type it"))
			}
			pass = strings.TrimRight(line, "\r\n")
		}
		st, err = e.Enable(ctx, args[1], pass, keep, name, 0)
		if errors.Is(err, cloudsync.ErrChoose) {
			return fail(errors.New("this folder already holds a form.md workspace: add --keep cloud to use it on this device, or --keep this to replace it with this device's workspace"))
		}
	default:
		fmt.Fprintln(os.Stderr, usageLine)
		return 2
	}
	if err != nil {
		return fail(err)
	}
	printSync(st)
	return 0
}

func printSync(st cloudsync.Status) {
	if !st.Enabled {
		fmt.Println("cloud sync: off")
		if st.DataInCloud != "" {
			fmt.Printf("warning: the data directory is inside %s; keep it on a local disk and turn on cloud sync instead\n", st.DataInCloud)
		}
		for _, p := range st.Providers {
			fmt.Printf("found %s: %s\n", p.Name, p.Folder)
		}
		return
	}
	when := func(t int64) string {
		if t == 0 {
			return "never"
		}
		return time.Unix(t, 0).Format("2006-01-02 15:04:05 MST")
	}
	fmt.Printf("cloud sync: %s\nfolder: %s\nthis device: %s\nlast sent: %s\nlast received: %s\n", st.State, st.Folder, st.DeviceName, when(st.LastPush), when(st.LastPull))
	for _, d := range st.Devices {
		mark := ""
		if d.This {
			mark = " (this device)"
		}
		if d.Latest {
			mark += " (newest)"
		}
		fmt.Printf("device %s%s: saved %s\n", d.Name, mark, when(d.At/1000))
	}
	if st.Conflict != nil {
		fmt.Printf("both this device and %s changed the workspace: choose in Admin settings, Cloud sync, which copy to keep\n", st.Conflict.Name)
	}
	if st.Newer != nil || st.PullOnStart {
		fmt.Println("a newer copy is in the sync folder: it is used at the next start of form.md")
	}
	if st.LastError != "" {
		fmt.Println("last error:", st.LastError)
	}
	if st.Kept != "" {
		fmt.Printf("this device's previous copy was kept at %s\n", st.Kept)
	}
}
