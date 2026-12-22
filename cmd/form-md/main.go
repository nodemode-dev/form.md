package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata"

	formmd "github.com/nodemode-ai/form.md"
	"github.com/nodemode-ai/form.md/internal/app"
	"github.com/nodemode-ai/form.md/internal/cloudsync"
	"github.com/nodemode-ai/form.md/internal/config"
	"github.com/nodemode-ai/form.md/internal/crypt"
	"github.com/nodemode-ai/form.md/internal/httpx"
	"github.com/nodemode-ai/form.md/internal/i18n"
	"github.com/nodemode-ai/form.md/internal/nowindow"
	"github.com/nodemode-ai/form.md/internal/ops"
	"github.com/nodemode-ai/form.md/internal/server"
	"github.com/nodemode-ai/form.md/internal/settings"
	"github.com/nodemode-ai/form.md/internal/startup"
	"github.com/nodemode-ai/form.md/internal/store"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	cmd := "serve"
	if len(args) > 0 {
		cmd = args[0]
	}
	if len(args) > 1 && cmd == "run" && args[1] == "mcp" {
		cmd, args = "mcp", args[1:]
	}
	switch cmd {
	case "serve":
		return serve()
	case "version", "--version", "-v":
		fmt.Println(app.Version)
		return 0
	case "keygen", "encrypt", "backup", "restore", "doctor", "admin", "sync":
		return tool(cmd, args[1:])
	case "mcp", "--mcp":
		return bridge(args[1:])
	case "cli":
		return cli(args[1:])
	case "where":
		return where(args[1:])
	case "help", "--help", "-h":
		usage(os.Stdout)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "form-md: unknown command %q\n\n", cmd)
		usage(os.Stderr)
		return 2
	}
}

func serve() int {
	nowindow.OpenConsole()
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		return 2
	}
	if err := i18n.LoadFS(formmd.Catalogs()); err != nil {
		log.Error("catalogs", "err", err)
		return 1
	}
	if limit := ops.SizeMemory(); limit > 0 {
		log.Info("memory limit set from the container", "soft_limit_mb", limit>>20)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	stdin := bufio.NewReader(os.Stdin)
	if cfg.KeyPipe {
		if err := crypt.TakePiped(stdin); err != nil {
			log.Error("encryption", "err", err)
			return 2
		}
	}
	if cfg.Desktop() {
		go func() {
			_, _ = io.Copy(io.Discard, stdin)
			log.Info("the desktop app closed its pipe; stopping")
			stop()
		}()
	}
	if shell := startup.ShellPID(); shell > 0 {
		startup.Watch(ctx, shell, func() {
			log.Info("the desktop app's process is gone; stopping", "pid", shell)
			stop()
		})
	}

	key, err := crypt.Load(cfg.DataDir, crypt.KeyPath(cfg.KeyFile), store.HasData(cfg.DataDir))
	if err != nil {
		log.Error("encryption", "err", err)
		return 2
	}
	release, replaced, err := startup.Claim(cfg.DataDir, startup.ShellPID())
	if err != nil {
		var held *startup.Busy
		if errors.As(err, &held) {
			log.Error(held.Error())
			return 2
		}
		log.Error("data directory", "err", err)
		return 1
	}
	defer release()
	if replaced > 0 {
		log.Info("an engine left running by an earlier start was stopped", "pid", replaced)
	}
	if pulled, err := cloudsync.PullAtStart(ctx, cfg.DataDir, cfg.KeyFile, app.Version, key, log); err != nil {
		log.Warn("cloud sync: starting with this device's copy", "err", err)
	} else if pulled {
		if key, err = crypt.Load(cfg.DataDir, crypt.KeyPath(cfg.KeyFile), true); err != nil {
			log.Error("encryption", "err", err)
			return 2
		}
	}
	unlock, err := ops.Lock(cfg.DataDir)
	if err != nil {
		log.Error("data directory", "err", err)
		return 1
	}
	defer unlock()
	if cfg.Desktop() {
		httpx.ShowCauses(true)
		if kept, closer, path, err := desktopLog(cfg.DataDir, log); err != nil {
			log.Warn("the desktop log file could not be opened; warnings and errors go to standard error only", "err", err)
		} else {
			log = kept
			defer closer.Close()
			log.Info("warnings and errors are also written to the desktop log", "path", path)
		}
	}
	st, err := store.Open(ctx, cfg.DataDir, key)
	if err != nil {
		log.Error("storage", "err", err)
		return 1
	}
	if key != nil {
		log.Info("at-rest encryption on", "database", "xts-aes-256", "files", "aes-256-gcm")
	}
	defer func() {
		if err := st.Close(); err != nil {
			log.Error("storage close", "err", err)
		}
	}()

	instanceID, err := st.Bootstrap(ctx, app.Version)
	if err != nil {
		log.Error("bootstrap", "err", err)
		return 1
	}

	srv, err := server.Build(ctx, cfg, log, st, formmd.Dist(), formmd.ContextSkill(), formmd.Notices(), instanceID)
	if err != nil {
		log.Error("startup", "err", err)
		return 1
	}
	ops.OnFlushRequest(ctx, cfg.DataDir, srv.Docs.FlushAll)
	syncer := &cloudsync.Engine{DataDir: cfg.DataDir, KeyFile: cfg.KeyFile, AtRest: key, Version: app.Version, Log: log, Flush: srv.Docs.FlushAll}
	srv.Modules = append(srv.Modules, cloudsync.Module{Engine: syncer, Auth: srv.Auth, Audit: srv.Audit})
	go syncer.Run(ctx)
	if err := srv.Run(ctx); err != nil {
		log.Error("server", "err", err)
		return 1
	}
	syncer.Final(ctx)
	log.Info("stopped cleanly")
	return 0
}

func usage(w io.Writer) {
	fmt.Fprintf(w, "%s %s\n\nUsage: form-md [command]\n\nCommands:\n", app.Product, app.Version)
	fmt.Fprintln(w, "  serve                 run the server (default)")
	fmt.Fprintln(w, "  backup FILE           write a consistent backup archive while the server runs")
	fmt.Fprintln(w, "  restore FILE          replace the data directory with a backup (server stopped)")
	fmt.Fprintln(w, "  doctor                check the data directory, database, files and settings")
	fmt.Fprintln(w, "  admin reset-owner     set a new password for the instance owner and print it")
	fmt.Fprintln(w, "  admin set KEY VALUE   change an instance setting, for example https.auto false")
	fmt.Fprintln(w, "  sync status|now|off   show cloud sync, push a snapshot now, or turn it off")
	fmt.Fprintln(w, "  sync keep this|cloud  settle a sync conflict: send this device's copy, or use the cloud copy at the next start")
	fmt.Fprintln(w, "  sync on FOLDER        sync this data directory through a Google Drive, iCloud Drive or other synced folder (server stopped); the passphrase is read from FORMMD_SYNC_PASSPHRASE or asked for")
	fmt.Fprintln(w, "  keygen                print a new at-rest encryption key")
	fmt.Fprintln(w, "  encrypt               encrypt a plain data directory with FORMMD_KEY_FILE (server stopped)")
	fmt.Fprintln(w, "  run mcp               MCP on standard input and output, for Codex and other clients that start a command: lists its tools on its own and hands calls to a form.md server; a server on this computer that is not running is started. --check prints one line of JSON; --save-token and --forget-token keep a personal API token in this computer's password store. mcp and --mcp do the same")
	fmt.Fprintln(w, "  cli list|describe|run  the command catalogue of the open window: list [text], describe ID, run ID key=value ...")
	fmt.Fprintln(w, "  where PROGRAM         print where Claude Code, Codex, OpenCode, Grok Build, Cursor, Antigravity or Ollama is (claude, codex, opencode, grok, cursor, antigravity, ollama), found the way the server finds it")
	fmt.Fprintln(w, "  version               print the version")
	fmt.Fprintln(w, "  help                  show this help")
	fmt.Fprintln(w, "\nEnvironment:")
	for _, v := range config.Vars {
		def := v.Default
		if def == "" {
			def = "unset"
		}
		fmt.Fprintf(w, "  %s%-10s %s (default: %s)\n", config.EnvPrefix, v.Name, v.Purpose, def)
	}
	fmt.Fprintln(w, "\nFor form-md mcp:")
	fmt.Fprintf(w, "  %-19s server address (default: http://127.0.0.1:8750), or --url\n", bridgeURLEnv)
	fmt.Fprintf(w, "  %-19s personal API token, or --token\n", bridgeTokenEnv)
	fmt.Fprintf(w, "  %-19s set to 0 to stop form-md mcp from starting a local server that is not running\n", "FORMMD_MCP_AUTOSTART")
	fmt.Fprintln(w, "\nInstance setting defaults (a value saved in Instance settings wins):")
	for _, d := range settings.Defs {
		if d.Env != "" {
			fmt.Fprintf(w, "  %-19s setting %s (default: %s)\n", d.Env, d.Key, d.Default)
		}
	}
}
