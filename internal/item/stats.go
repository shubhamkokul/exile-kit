package item

import (
	"encoding/json"
	"regexp"
	"strconv"
)

// Stats are the totals players care about first when comparing gear.
type Stats struct {
	Life                     int
	Fire, Cold, Light, Chaos int
}

// Ele is fire + cold + lightning resistance.
func (s Stats) Ele() int { return s.Fire + s.Cold + s.Light }

var (
	reLife   = regexp.MustCompile(`^\+(\d+) to maximum Life$`)
	reRes    = regexp.MustCompile(`^\+(\d+)% to (Fire|Cold|Lightning|Chaos) Resistance$`)
	reAllEle = regexp.MustCompile(`^\+(\d+)% to all Elemental Resistances$`)
	reTwoRes = regexp.MustCompile(`^\+(\d+)% to (Fire|Cold|Lightning) and (Fire|Cold|Lightning) Resistances$`)
)

// Stats adds up life and resistances from every mod group that always
// applies. Bonded mods are left out, matching the trade site's own
// "total maximum Life" pseudo stat.
func (it *Item) Stats() Stats {
	var st Stats
	add := func(kind string, n int) {
		switch kind {
		case "Fire":
			st.Fire += n
		case "Cold":
			st.Cold += n
		case "Lightning":
			st.Light += n
		case "Chaos":
			st.Chaos += n
		}
	}
	for _, raw := range []json.RawMessage{it.Implicit, it.Explicit, it.Enchant, it.Rune, it.Fractured, it.Desecrated, it.Crafted} {
		for _, m := range decodeMods(raw) {
			if g := reLife.FindStringSubmatch(m.Text); g != nil {
				n, _ := strconv.Atoi(g[1])
				st.Life += n
			} else if g := reRes.FindStringSubmatch(m.Text); g != nil {
				n, _ := strconv.Atoi(g[1])
				add(g[2], n)
			} else if g := reAllEle.FindStringSubmatch(m.Text); g != nil {
				n, _ := strconv.Atoi(g[1])
				add("Fire", n)
				add("Cold", n)
				add("Lightning", n)
			} else if g := reTwoRes.FindStringSubmatch(m.Text); g != nil {
				n, _ := strconv.Atoi(g[1])
				add(g[2], n)
				add(g[3], n)
			}
		}
	}
	return st
}
