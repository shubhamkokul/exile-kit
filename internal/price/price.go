// Package price estimates what items sell for, using poe.ninja's PoE2
// currency exchange data. It covers stackable items (currency, essences,
// runes, soul cores, omens, fragments, uncut gems). Gear rolls are unique
// to each item, so rares and uniques get no estimate here.
package price

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/shubhamkokul/exile-kit/internal/item"
)

const ninjaURL = "https://poe.ninja/poe2/api/economy/exchange/current/overview"

// Types are the poe.ninja exchange categories that hold stackable items.
var Types = []string{"Currency", "Essences", "Runes", "SoulCores", "Ritual", "Fragments", "Abyss",
	"Breach", "Delirium", "Expedition", "Idols", "UncutGems", "LineageSupportGems"}

// Book holds prices in Divine Orbs, the unit poe.ninja reports.
type Book struct {
	League      string             `json:"league"`
	FetchedAt   time.Time          `json:"fetched_at"`
	ExPerDiv    float64            `json:"ex_per_div"`
	ChaosPerDiv float64            `json:"chaos_per_div"`
	ByName      map[string]float64 `json:"by_name"` // lower-case item name -> divine
	ByID        map[string]float64 `json:"by_id"`   // trade currency id ("exalted") -> divine
	Names       map[string]string  `json:"names"`   // lower-case name -> display name
}

type overview struct {
	Core struct {
		Rates   map[string]float64 `json:"rates"`
		Primary string             `json:"primary"`
	} `json:"core"`
	Lines []struct {
		ID           string  `json:"id"`
		PrimaryValue float64 `json:"primaryValue"`
	} `json:"lines"`
	Items []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"items"`
}

// Fetch downloads current prices for a league.
func Fetch(hc *http.Client, userAgent, league string, logf func(string, ...any)) (*Book, error) {
	b := &Book{League: league, FetchedAt: time.Now().UTC(), ByName: map[string]float64{}, ByID: map[string]float64{"divine": 1}, Names: map[string]string{}}
	for i, t := range Types {
		if i > 0 {
			time.Sleep(300 * time.Millisecond) // be gentle with a free community service
		}
		u := ninjaURL + "?league=" + url.QueryEscape(league) + "&type=" + t
		req, _ := http.NewRequest("GET", u, nil)
		req.Header.Set("User-Agent", userAgent)
		resp, err := hc.Do(req)
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			logf("poe.ninja %s: HTTP %d, skipped", t, resp.StatusCode)
			continue
		}
		var o overview
		if err := json.Unmarshal(data, &o); err != nil {
			logf("poe.ninja %s: %v, skipped", t, err)
			continue
		}
		if t == "Currency" {
			b.ExPerDiv = o.Core.Rates["exalted"]
			b.ChaosPerDiv = o.Core.Rates["chaos"]
		}
		names := map[string]string{}
		for _, it := range o.Items {
			names[it.ID] = it.Name
		}
		for _, l := range o.Lines {
			if l.PrimaryValue <= 0 {
				continue
			}
			b.ByID[l.ID] = l.PrimaryValue
			if n := names[l.ID]; n != "" {
				b.ByName[strings.ToLower(n)] = l.PrimaryValue
				b.Names[strings.ToLower(n)] = n
			}
		}
	}
	if b.ExPerDiv == 0 {
		return nil, fmt.Errorf("poe.ninja has no currency rates for league %q", league)
	}
	return b, nil
}

// Unit returns the estimated value of one unit of an item, in divines.
func (b *Book) Unit(it *item.Item) (float64, bool) {
	if b == nil {
		return 0, false
	}
	name := strings.ToLower(it.TypeLine)
	if v, ok := b.ByName[name]; ok {
		return v, true
	}
	if lvl := it.Property("Level"); lvl != "" { // "Uncut Skill Gem (Level 14)"
		if v, ok := b.ByName[name+" (level "+strings.Fields(lvl)[0]+")"]; ok {
			return v, true
		}
	}
	return 0, false
}

// Value is the estimate for the whole stack, in divines.
func (b *Book) Value(it *item.Item) (float64, bool) {
	v, ok := b.Unit(it)
	return v * float64(it.Units()), ok
}

// Listed converts a listed price like "5 exalted" to divines.
func (b *Book) Listed(s string) (float64, bool) {
	if b == nil {
		return 0, false
	}
	amt, cur, ok := strings.Cut(strings.TrimSpace(s), " ")
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseFloat(amt, 64)
	if err != nil {
		return 0, false
	}
	v, ok := b.ByID[strings.TrimSpace(cur)]
	return n * v, ok
}

// Format shows a divine amount the way players think about it: whole
// divines when it's worth that much, Exalted Orbs otherwise.
func (b *Book) Format(div float64) string {
	if div <= 0 {
		return "-"
	}
	if div >= 1 {
		return trim(div) + " div"
	}
	ex := div * b.ExPerDiv
	if ex < 0.1 {
		return "<0.1 ex"
	}
	return trim(ex) + " ex"
}

func trim(f float64) string {
	switch {
	case f >= 100:
		return strconv.FormatFloat(math.Round(f), 'f', -1, 64)
	case f >= 10:
		return strconv.FormatFloat(math.Round(f*10)/10, 'f', -1, 64)
	default:
		return strconv.FormatFloat(math.Round(f*100)/100, 'f', -1, 64)
	}
}

// Stale reports whether the book is older than max.
func (b *Book) Stale(max time.Duration) bool {
	return b == nil || time.Since(b.FetchedAt) > max
}
