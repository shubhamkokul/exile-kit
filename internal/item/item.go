// Package item models PoE2 items as the trade site returns them: names,
// mods with tiers, derived stats (life, resistances) and the equipment slot.
// It does no I/O.
package item

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Entry is one item in a stash snapshot: where it sits and what it is.
type Entry struct {
	Tab   string          `json:"tab"`
	X     int             `json:"x"`
	Y     int             `json:"y"`
	Price string          `json:"price,omitempty"` // the seller's listed price, e.g. "5 exalted"
	Item  json.RawMessage `json:"item"`
}

// Decode parses the raw item JSON.
func (e Entry) Decode() (*Item, error) {
	var it Item
	if err := json.Unmarshal(e.Item, &it); err != nil {
		return nil, err
	}
	return &it, nil
}

type Item struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	TypeLine   string `json:"typeLine"`
	BaseType   string `json:"baseType"`
	Rarity     string `json:"rarity"`
	Icon       string `json:"icon"`
	FrameType  int    `json:"frameType"`
	Ilvl       int    `json:"ilvl"`
	Identified bool   `json:"identified"`
	Corrupted  bool   `json:"corrupted"`
	StackSize  int    `json:"stackSize"`
	Note       string `json:"note"`

	Properties   []Prop `json:"properties"`
	Requirements []Prop `json:"requirements"`

	Implicit   json.RawMessage `json:"implicitMods"`
	Explicit   json.RawMessage `json:"explicitMods"`
	Enchant    json.RawMessage `json:"enchantMods"`
	Rune       json.RawMessage `json:"runeMods"`
	Fractured  json.RawMessage `json:"fracturedMods"`
	Desecrated json.RawMessage `json:"desecratedMods"`
	Crafted    json.RawMessage `json:"craftedMods"`
	Bonded     json.RawMessage `json:"bondedMods"`

	// Extended holds trade-computed values such as weapon DPS. The trade
	// site sends an object for weapons and an empty array for other items.
	Extended json.RawMessage `json:"extended"`
}

// DPS returns total, physical and elemental DPS for weapons, zero otherwise.
func (it *Item) DPS() (total, phys, ele float64) {
	var x struct {
		DPS  float64 `json:"dps"`
		PDPS float64 `json:"pdps"`
		EDPS float64 `json:"edps"`
	}
	if json.Unmarshal(it.Extended, &x) != nil {
		return 0, 0, 0
	}
	return x.DPS, x.PDPS, x.EDPS
}

type Prop struct {
	Name   string  `json:"name"`
	Values [][]any `json:"values"`
}

func (p Prop) String() string {
	var vals []string
	for _, v := range p.Values {
		if len(v) > 0 {
			vals = append(vals, fmt.Sprint(v[0]))
		}
	}
	name := Clean(p.Name)
	if len(vals) == 0 {
		return name
	}
	if strings.Contains(name, "{0}") {
		for i, v := range vals {
			name = strings.ReplaceAll(name, "{"+strconv.Itoa(i)+"}", v)
		}
		return name
	}
	return name + ": " + strings.Join(vals, ", ")
}

// Property returns the first value of the named property, e.g. "Level".
func (it *Item) Property(name string) string {
	for _, p := range it.Properties {
		if Clean(p.Name) == name && len(p.Values) > 0 && len(p.Values[0]) > 0 {
			return fmt.Sprint(p.Values[0][0])
		}
	}
	return ""
}

// Mod is one line of an item, with its tier ("P5", "S3+S8") and roll range.
type Mod struct {
	Group string // explicit, implicit, rune, ...
	Text  string
	Tier  string
	Range string
}

// ModGroups lists every mod on the item in display order.
func (it *Item) ModGroups() []Mod {
	groups := []struct {
		label string
		raw   json.RawMessage
	}{
		{"enchant", it.Enchant}, {"rune", it.Rune}, {"implicit", it.Implicit},
		{"bonded", it.Bonded}, {"fractured", it.Fractured}, {"explicit", it.Explicit},
		{"desecrated", it.Desecrated}, {"crafted", it.Crafted},
	}
	var out []Mod
	for _, g := range groups {
		for _, m := range decodeMods(g.raw) {
			m.Group = g.label
			out = append(out, m)
		}
	}
	return out
}

// decodeMods accepts both shapes the trade API uses: plain strings, or
// objects with a description plus per-mod tier and magnitudes.
func decodeMods(raw json.RawMessage) []Mod {
	if len(raw) == 0 {
		return nil
	}
	var strs []string
	if json.Unmarshal(raw, &strs) == nil {
		mods := make([]Mod, len(strs))
		for i, s := range strs {
			mods[i] = Mod{Text: Clean(s)}
		}
		return mods
	}
	var objs []struct {
		Description string `json:"description"`
		Mods        []struct {
			Tier       string `json:"tier"`
			Magnitudes []struct {
				Min string `json:"min"`
				Max string `json:"max"`
			} `json:"magnitudes"`
		} `json:"mods"`
	}
	if json.Unmarshal(raw, &objs) != nil {
		return nil
	}
	mods := make([]Mod, 0, len(objs))
	for _, o := range objs {
		var tiers, ranges []string
		for _, m := range o.Mods {
			if m.Tier != "" {
				tiers = append(tiers, m.Tier)
			}
			for _, mg := range m.Magnitudes {
				if mg.Min != mg.Max {
					ranges = append(ranges, mg.Min+"-"+mg.Max)
				}
			}
		}
		mods = append(mods, Mod{Text: Clean(o.Description), Tier: strings.Join(tiers, "+"), Range: strings.Join(ranges, " / ")})
	}
	return mods
}

var (
	tagWithText = regexp.MustCompile(`\[([^\]|]+)\|([^\]]+)\]`)
	tagPlain    = regexp.MustCompile(`\[([^\]]+)\]`)
)

// Clean turns "+10% to all [ElementalDamage|Elemental] [Resistances]" into plain text.
func Clean(s string) string {
	s = tagWithText.ReplaceAllString(s, "$2")
	return tagPlain.ReplaceAllString(s, "$1")
}

// DisplayName is the name a player recognises: the unique or rare name, or the type line.
func (it *Item) DisplayName() string {
	name := strings.TrimSpace(it.Name)
	if name == "" {
		name = strings.TrimSpace(it.TypeLine)
	}
	if it.StackSize > 1 {
		name = fmt.Sprintf("%s x%d", name, it.StackSize)
	}
	if !it.Identified && it.Rarity != "Normal" && it.Rarity != "" {
		name += " (unidentified)"
	}
	return name
}

// Base is the base type for named items ("Lunar Amulet"), empty otherwise.
func (it *Item) Base() string {
	if it.Name == "" {
		return ""
	}
	if it.BaseType != "" {
		return it.BaseType
	}
	return it.TypeLine
}

// Units is the stack size, at least 1.
func (it *Item) Units() int {
	if it.StackSize > 1 {
		return it.StackSize
	}
	return 1
}
