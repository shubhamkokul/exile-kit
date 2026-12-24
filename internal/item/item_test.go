package item

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func icon(path string) string {
	j, _ := json.Marshal([]any{1, 1, map[string]any{"f": path, "w": 1, "h": 1, "scale": 1, "realm": "poe2"}})
	return "https://web.poecdn.com/gen/image/" + base64.RawURLEncoding.EncodeToString(j) + "/abc123/Item.png"
}

func TestSlot(t *testing.T) {
	cases := []struct {
		path string
		want Slot
		kind string
	}{
		{"2DItems/Weapons/OneHandWeapons/Daggers/Basetypes/Dagger12", Weapon, "Dagger"},
		{"2DItems/Weapons/TwoHandWeapons/WarStaves/Warstaff11", Weapon, "Quarterstaff"},
		{"2DItems/Armours/Helmets/Basetypes/HelmetDex05", Helmet, ""},
		{"2DItems/Armours/BodyArmours/Basetypes/BodyDex03", Body, ""},
		{"2DItems/Armours/Gloves/Basetypes/GlovesDex01", Gloves, ""},
		{"2DItems/Armours/Boots/Basetypes/BootsDex01", Boots, ""},
		{"2DItems/Offhand/Shields/Basetypes/Shield01", Offhand, "Shield"},
		{"2DItems/Quivers/Basetypes/QuiverToxic", Offhand, "Quiver"},
		{"2DItems/Rings/Basetypes/TopazRing", Ring, ""},
		{"2DItems/Amulets/Basetypes/LunarAmulet", Amulet, ""},
		{"2DItems/Belts/Basetypes/Belt03", Belt, ""},
		{"2DItems/Currency/CurrencyAddModToRare", Currency, ""},
		{"2DItems/Gems/UncutSkillGem", Gem, ""},
		{"2DItems/Maps/UltimatumTrialItem", Endgame, ""},
	}
	for _, c := range cases {
		it := Item{Icon: icon(c.path)}
		if got := it.Slot(); got != c.want {
			t.Errorf("%s: slot %q, want %q", c.path, got, c.want)
		}
		if got := it.Kind(); got != c.kind {
			t.Errorf("%s: kind %q, want %q", c.path, got, c.kind)
		}
	}
}

func TestSlotFallback(t *testing.T) {
	if got := (&Item{FrameType: 5}).Slot(); got != Currency {
		t.Errorf("frame 5: got %q", got)
	}
	if got := (&Item{}).Slot(); got != Other {
		t.Errorf("no icon: got %q", got)
	}
}

func TestParseSlot(t *testing.T) {
	for in, want := range map[string]Slot{"helm": Helmet, "rings": Ring, "Body Armour": Body, "chest": Body, "cur": Currency} {
		if got, ok := ParseSlot(in); !ok || got != want {
			t.Errorf("%q: got %q %v, want %q", in, got, ok, want)
		}
	}
}

func TestStats(t *testing.T) {
	raw := `{"explicitMods":["+86 to maximum Life","+15% to all [ElementalDamage|Elemental] [Resistances]","+39% to [Fire|Fire] Resistance","+12% to Fire and Cold Resistances"],
	         "bondedMods":["+40 to maximum Life"]}`
	var it Item
	if err := json.Unmarshal([]byte(raw), &it); err != nil {
		t.Fatal(err)
	}
	st := it.Stats()
	if st.Life != 86 || st.Fire != 66 || st.Cold != 27 || st.Light != 15 {
		t.Errorf("got %+v", st)
	}
}

func TestDecodeModTiers(t *testing.T) {
	raw := json.RawMessage(`[{"description":"+149 to maximum Life","mods":[{"tier":"P5","magnitudes":[{"min":"140","max":"159"}]}]}]`)
	m := decodeMods(raw)
	if len(m) != 1 || m[0].Tier != "P5" || m[0].Range != "140-159" || m[0].Text != "+149 to maximum Life" {
		t.Errorf("got %+v", m)
	}
}

func TestExtendedShapes(t *testing.T) {
	for raw, want := range map[string]float64{`{"extended":[]}`: 0, `{"extended":{"dps":169.15}}`: 169.15, `{}`: 0} {
		var it Item
		if err := json.Unmarshal([]byte(raw), &it); err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if d, _, _ := it.DPS(); d != want {
			t.Errorf("%s: dps %v", raw, d)
		}
	}
}
