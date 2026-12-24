package price

import (
	"testing"

	"github.com/shubhamkokul/exile-kit/internal/item"
)

func book() *Book {
	return &Book{
		ExPerDiv: 300, ChaosPerDiv: 25,
		ByName: map[string]float64{"exalted orb": 1.0 / 300, "uncut skill gem (level 14)": 0.01},
		ByID:   map[string]float64{"divine": 1, "exalted": 1.0 / 300, "chaos": 1.0 / 25},
	}
}

func TestValue(t *testing.T) {
	b := book()
	v, ok := b.Value(&item.Item{TypeLine: "Exalted Orb", StackSize: 14})
	if !ok || b.Format(v) != "14 ex" {
		t.Errorf("got %v %v %q", v, ok, b.Format(v))
	}
	gem := &item.Item{TypeLine: "Uncut Skill Gem", Properties: []item.Prop{{Name: "Level", Values: [][]any{{"14", 0}}}}}
	if v, ok := b.Value(gem); !ok || b.Format(v) != "3 ex" {
		t.Errorf("gem: got %v %v %q", v, ok, b.Format(v))
	}
	if _, ok := b.Value(&item.Item{TypeLine: "Lunar Amulet"}); ok {
		t.Error("gear should have no estimate")
	}
}

func TestListed(t *testing.T) {
	b := book()
	v, ok := b.Listed("2 chaos")
	if !ok || b.Format(v) != "24 ex" {
		t.Errorf("got %v %v %q", v, ok, b.Format(v))
	}
	if v, _ := b.Listed("1.5 divine"); b.Format(v) != "1.5 div" {
		t.Errorf("got %q", b.Format(v))
	}
	if _, ok := b.Listed("junk"); ok {
		t.Error("junk should not parse")
	}
}
