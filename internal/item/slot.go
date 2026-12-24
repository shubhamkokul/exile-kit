package item

import (
	"encoding/base64"
	"encoding/json"
	"strings"
)

// Slot is where an item goes: an equipment slot, or a broad group for
// everything that isn't worn (currency, gems, maps).
type Slot string

const (
	Weapon   Slot = "Weapon"
	Offhand  Slot = "Off-hand"
	Helmet   Slot = "Helmet"
	Body     Slot = "Body Armour"
	Gloves   Slot = "Gloves"
	Boots    Slot = "Boots"
	Belt     Slot = "Belt"
	Amulet   Slot = "Amulet"
	Ring     Slot = "Ring"
	Jewel    Slot = "Jewel"
	Charm    Slot = "Charm"
	Flask    Slot = "Flask"
	Gem      Slot = "Gem"
	Currency Slot = "Currency"
	Endgame  Slot = "Maps & Fragments"
	Relic    Slot = "Relic"
	Other    Slot = "Other"
)

// Slots is the display order, head to toe and then the rest.
var Slots = []Slot{Weapon, Offhand, Helmet, Body, Gloves, Boots, Belt, Amulet, Ring, Jewel, Charm, Flask, Gem, Currency, Endgame, Relic, Other}

// ParseSlot matches user input like "helm", "rings" or "body" to a slot.
func ParseSlot(s string) (Slot, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	aliases := map[string]Slot{
		"head": Helmet, "helm": Helmet, "chest": Body, "body": Body, "armour": Body, "armor": Body,
		"hands": Gloves, "feet": Boots, "legs": Boots, "neck": Amulet, "ammy": Amulet,
		"offhand": Offhand, "shield": Offhand, "quiver": Offhand, "map": Endgame, "maps": Endgame,
		"waystone": Endgame, "gems": Gem, "jewels": Jewel, "charms": Charm, "flasks": Flask,
		"rings": Ring, "weapons": Weapon, "belts": Belt, "amulets": Amulet, "currencies": Currency,
	}
	if sl, ok := aliases[s]; ok {
		return sl, true
	}
	for _, sl := range Slots {
		if strings.ToLower(string(sl)) == s || strings.HasPrefix(strings.ToLower(string(sl)), s) {
			return sl, true
		}
	}
	return "", false
}

// ArtPath decodes the game art path hidden in the icon URL, e.g.
// "2DItems/Weapons/OneHandWeapons/Daggers/Basetypes/Dagger12".
// Icon URLs look like https://web.poecdn.com/gen/image/<base64 JSON>/<hash>/<file>.png
// and the JSON is [w, h, {"f": "<art path>", ...}].
func (it *Item) ArtPath() string {
	_, rest, ok := strings.Cut(it.Icon, "/gen/image/")
	if !ok {
		return ""
	}
	seg, _, _ := strings.Cut(rest, "/")
	seg = strings.TrimRight(seg, "=")
	data, err := base64.RawURLEncoding.DecodeString(seg)
	if err != nil {
		if data, err = base64.RawStdEncoding.DecodeString(seg); err != nil {
			return ""
		}
	}
	var parts []json.RawMessage
	if json.Unmarshal(data, &parts) != nil {
		return ""
	}
	for _, p := range parts {
		var o struct {
			F string `json:"f"`
		}
		if json.Unmarshal(p, &o) == nil && o.F != "" {
			return o.F
		}
	}
	return ""
}

// Frame types from the item JSON, used when the art path is missing.
const (
	frameGem      = 4
	frameCurrency = 5
)

// Slot classifies the item from its art path, falling back to the frame type.
func (it *Item) Slot() Slot {
	p := strings.Split(strings.TrimPrefix(it.ArtPath(), "2DItems/"), "/")
	top := p[0]
	sub := ""
	if len(p) > 1 {
		sub = p[1]
	}
	switch top {
	case "Weapons":
		return Weapon
	case "Offhand", "Quivers":
		return Offhand
	case "Armours":
		switch sub {
		case "Helmets":
			return Helmet
		case "BodyArmours":
			return Body
		case "Gloves":
			return Gloves
		case "Boots":
			return Boots
		case "Shields", "Foci":
			return Offhand
		}
	case "Belts":
		return Belt
	case "Amulets":
		return Amulet
	case "Rings":
		return Ring
	case "Jewels":
		return Jewel
	case "Charms":
		return Charm
	case "Flasks":
		return Flask
	case "Gems":
		return Gem
	case "Currency":
		return Currency
	case "Maps":
		return Endgame
	case "Relics":
		return Relic
	}
	switch it.FrameType {
	case frameCurrency:
		return Currency
	case frameGem:
		return Gem
	}
	return Other
}

var weaponKinds = map[string]string{
	"Daggers": "Dagger", "Claws": "Claw", "Wands": "Wand", "Sceptres": "Sceptre", "Spears": "Spear",
	"Flails": "Flail", "OneHandMaces": "Mace", "OneHandSwords": "Sword", "OneHandAxes": "Axe",
	"TwoHandMaces": "Two-Hand Mace", "TwoHandSwords": "Two-Hand Sword", "TwoHandAxes": "Two-Hand Axe",
	"WarStaves": "Quarterstaff", "Staves": "Staff", "Bows": "Bow", "Crossbows": "Crossbow", "Traps": "Trap",
	"Shields": "Shield", "Foci": "Focus", "Talismans": "Talisman", "Basetypes": "Quiver",
}

// Kind is a finer label within a slot: "Dagger", "Crossbow", "Shield".
func (it *Item) Kind() string {
	p := strings.Split(strings.TrimPrefix(it.ArtPath(), "2DItems/"), "/")
	switch {
	case len(p) > 2 && p[0] == "Weapons":
		if k, ok := weaponKinds[p[2]]; ok {
			return k
		}
		return p[2]
	case len(p) > 1 && (p[0] == "Offhand" || p[0] == "Quivers"):
		if k, ok := weaponKinds[p[1]]; ok {
			return k
		}
		return p[1]
	}
	return ""
}
