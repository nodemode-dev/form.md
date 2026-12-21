package startup

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
)

const AddressName = "desktop.address"

type address struct {
	PID  int     `json:"pid"`
	Born float64 `json:"born"`
	URL  string  `json:"url"`
}

func KeepAddress(dataDir, base string) (func(), error) {
	path := filepath.Join(dataDir, AddressName)
	raw, err := json.Marshal(address{PID: os.Getpid(), Born: Created(os.Getpid()), URL: base})
	if err != nil {
		return func() {}, err
	}
	return func() { _ = os.Remove(path) }, os.WriteFile(path, raw, 0o600)
}

func RunningAddress(dataDir string) string {
	raw, err := os.ReadFile(filepath.Join(dataDir, AddressName))
	if err != nil {
		return ""
	}
	var a address
	u := &url.URL{}
	if json.Unmarshal(raw, &a) == nil {
		u, err = url.Parse(a.URL)
	}
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || !Alive(a.PID) || moved(Created(a.PID), a.Born) {
		return ""
	}
	return a.URL
}
