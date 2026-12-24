package store

import (
	"testing"
	"time"

	"github.com/shubhamkokul/exile-kit/internal/item"
)

func TestSnapshotRoundTrip(t *testing.T) {
	t.Setenv("EXILE_KIT_HOME", t.TempDir())
	first := &Snapshot{Account: "Name#1234", League: "Standard", PulledAt: time.Now(), Items: []item.Entry{{Tab: "A"}}}
	if err := SaveSnapshot(first); err != nil {
		t.Fatal(err)
	}
	partial := &Snapshot{Account: "Name#1234", League: "Standard", PulledAt: time.Now(), Partial: true, Items: []item.Entry{{Tab: "B"}}}
	if err := SaveSnapshot(partial); err != nil {
		t.Fatal(err)
	}
	second := &Snapshot{Account: "Name#1234", League: "Standard", PulledAt: time.Now(), Items: []item.Entry{{Tab: "C"}}}
	if err := SaveSnapshot(second); err != nil {
		t.Fatal(err)
	}
	cur, err := LoadSnapshot("Standard", "Name#1234")
	if err != nil || cur.Items[0].Tab != "C" {
		t.Fatalf("current: %v %+v", err, cur)
	}
	prev, err := LoadPrevious("Standard", "Name#1234")
	if err != nil || prev.Items[0].Tab != "A" { // the partial pull must not become "previous"
		t.Fatalf("previous: %v %+v", err, prev)
	}
}

func TestSlug(t *testing.T) {
	if got := slug("Conquerors of Wraeclast"); got != "conquerors-of-wraeclast" {
		t.Errorf("got %q", got)
	}
	if got := slug("castielrdx#1444"); got != "castielrdx-1444" {
		t.Errorf("got %q", got)
	}
}
