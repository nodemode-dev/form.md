package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/zalando/go-keyring"

	"github.com/nodemode-ai/form.md/internal/auth"
	"github.com/nodemode-ai/form.md/internal/startup"
)

const (
	tokenService = "formmd"
	tokenHelp    = "make a personal API token in form.md (Account settings, API tokens), then run form-md run mcp --save-token once, or set " + bridgeTokenEnv
)

func tokenAccount(base string) string {
	u, err := url.Parse(base)
	if err != nil {
		return "mcp-token"
	}
	if ip := net.ParseIP(u.Hostname()); u.Hostname() == "localhost" || ip != nil && ip.IsLoopback() {
		return "mcp-token"
	}
	return "mcp-token " + u.Scheme + "://" + u.Host
}

func keptToken(base string) string {
	v, err := keyring.Get(tokenService, tokenAccount(base))
	if err != nil {
		return ""
	}
	return v
}

func saveToken(base string) int {
	fmt.Fprint(os.Stderr, "Paste a personal API token and press Enter: ")
	line, err := bufio.NewReader(io.LimitReader(os.Stdin, 4096)).ReadString('\n')
	token := strings.TrimSpace(line)
	if err != nil && err != io.EOF || !strings.HasPrefix(token, auth.TokenPrefix) {
		fmt.Fprintf(os.Stderr, "form-md mcp: that is not a personal API token; one starts with %s\n", auth.TokenPrefix)
		return 2
	}
	if err := keyring.Set(tokenService, tokenAccount(base), token); err != nil || keptToken(base) != token {
		fmt.Fprintln(os.Stderr, "form-md mcp: this computer's password store did not keep the token; set "+bridgeTokenEnv+" instead")
		return 1
	}
	fmt.Fprintln(os.Stderr, "form-md mcp: the token is in this computer's password store")
	return 0
}

func forgetToken(base string) int {
	if err := keyring.Delete(tokenService, tokenAccount(base)); err != nil && err != keyring.ErrNotFound {
		fmt.Fprintln(os.Stderr, "form-md mcp: this computer's password store did not answer")
		return 1
	}
	fmt.Fprintln(os.Stderr, "form-md mcp: no token is kept")
	return 0
}

func runningBase() string {
	dirs := []string{os.Getenv("FORMMD_DATA")}
	if dirs[0] == "" {
		home, _ := os.UserHomeDir()
		dirs = []string{"data", filepath.Join(home, "form.md")}
	}
	for _, dir := range dirs {
		if at := startup.RunningAddress(dir); at != "" {
			return at
		}
	}
	return "http://127.0.0.1:8750"
}
