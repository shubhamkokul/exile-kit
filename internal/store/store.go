// Package store keeps exile-kit's local data: settings, stash snapshots
// and cached prices, so commands work offline after one pull.
//
// Layout (EXILE_KIT_HOME overrides the base folder):
//
//	<config dir>/exile-kit/config.json                 account and league defaults
//	<cache dir>/exile-kit/<league>/<account>/stash.json      latest pull
//	<cache dir>/exile-kit/<league>/<account>/stash.prev.json the pull before it
//	<cache dir>/exile-kit/<league>/prices.json               poe.ninja prices
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/shubhamkokul/exile-kit/internal/item"
	"github.com/shubhamkokul/exile-kit/internal/price"
)

type Config struct {
	Account string `json:"account,omitempty"`
	League  string `json:"league,omitempty"`
}

// Snapshot is one pull of an account's public stash tabs.
type Snapshot struct {
	Account  string       `json:"account"`
	League   string       `json:"league"`
	PulledAt time.Time    `json:"pulled_at"`
	Expected int          `json:"expected"` // items the trade site reported
	Partial  bool         `json:"partial"`  // the pull stopped early
	Items    []item.Entry `json:"items"`
}

func configDir() (string, error) {
	if h := os.Getenv("EXILE_KIT_HOME"); h != "" {
		return h, nil
	}
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "exile-kit"), nil
}

func dataDir() (string, error) {
	if h := os.Getenv("EXILE_KIT_HOME"); h != "" {
		return h, nil
	}
	d, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "exile-kit"), nil
}

// slug makes a name safe for a folder: "castielrdx#1444" -> "castielrdx-1444".
func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	return b.String()
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// writeJSON writes atomically, so an interrupted save never leaves a broken file.
func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func ConfigPath() (string, error) {
	d, err := configDir()
	return filepath.Join(d, "config.json"), err
}

func LoadConfig() (Config, error) {
	var c Config
	p, err := ConfigPath()
	if err != nil {
		return c, err
	}
	if err := readJSON(p, &c); err != nil && !errors.Is(err, os.ErrNotExist) {
		return c, err
	}
	return c, nil
}

func SaveConfig(c Config) error {
	p, err := ConfigPath()
	if err != nil {
		return err
	}
	return writeJSON(p, c)
}

func snapshotDir(league, account string) (string, error) {
	d, err := dataDir()
	return filepath.Join(d, slug(league), slug(account)), err
}

// SnapshotPath is where the latest pull lives.
func SnapshotPath(league, account string) (string, error) {
	d, err := snapshotDir(league, account)
	return filepath.Join(d, "stash.json"), err
}

// SaveSnapshot stores a pull and keeps the previous one for diffs.
// A partial pull never replaces a complete one as "previous".
func SaveSnapshot(s *Snapshot) error {
	cur, err := SnapshotPath(s.League, s.Account)
	if err != nil {
		return err
	}
	if old, err := loadSnapshotFile(cur); err == nil && !old.Partial {
		if err := writeJSON(filepath.Join(filepath.Dir(cur), "stash.prev.json"), old); err != nil {
			return err
		}
	}
	return writeJSON(cur, s)
}

func loadSnapshotFile(path string) (*Snapshot, error) {
	var s Snapshot
	if err := readJSON(path, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// LoadSnapshot reads the latest pull. ErrNotExist means there is none yet.
func LoadSnapshot(league, account string) (*Snapshot, error) {
	p, err := SnapshotPath(league, account)
	if err != nil {
		return nil, err
	}
	return loadSnapshotFile(p)
}

// LoadPrevious reads the pull before the latest one.
func LoadPrevious(league, account string) (*Snapshot, error) {
	d, err := snapshotDir(league, account)
	if err != nil {
		return nil, err
	}
	return loadSnapshotFile(filepath.Join(d, "stash.prev.json"))
}

// ImportEntries loads a bare []Entry file (the format poe2-stash wrote).
func ImportEntries(path string) ([]item.Entry, error) {
	var e []item.Entry
	return e, readJSON(path, &e)
}

func pricesPath(league string) (string, error) {
	d, err := dataDir()
	return filepath.Join(d, slug(league), "prices.json"), err
}

func LoadPrices(league string) (*price.Book, error) {
	p, err := pricesPath(league)
	if err != nil {
		return nil, err
	}
	var b price.Book
	if err := readJSON(p, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func SavePrices(b *price.Book) error {
	p, err := pricesPath(b.League)
	if err != nil {
		return err
	}
	return writeJSON(p, b)
}
