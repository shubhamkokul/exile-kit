package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/shubhamkokul/exile-kit/internal/item"
	"github.com/shubhamkokul/exile-kit/internal/price"
	"github.com/shubhamkokul/exile-kit/internal/store"
)

func runConfig(app *App, args []string) error {
	fs := newFlags("config", app)
	account := fs.String("account", "", "account name with #number, e.g. Name#1234")
	league := fs.String("league", "", "league name, e.g. Standard")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg := app.Config
	changed := false
	if *account != "" {
		if !strings.Contains(*account, "#") {
			app.logf("note: PoE account names usually end in #1234; check pathofexile.com if pulls come back empty")
		}
		cfg.Account, changed = *account, true
	}
	if *league != "" {
		cfg.League, changed = *league, true
	}
	if changed {
		if err := store.SaveConfig(cfg); err != nil {
			return err
		}
	}
	p, _ := store.ConfigPath()
	fmt.Fprintf(app.Out, "account: %s\nleague:  %s\nconfig:  %s\n", orDash(cfg.Account), orDash(cfg.League), p)
	return nil
}

func runLeagues(app *App, _ []string) error {
	ls, err := app.tradeClient().Leagues()
	if err != nil {
		return err
	}
	for _, l := range ls {
		mark := "  "
		if l == app.League {
			mark = "* "
		}
		fmt.Fprintln(app.Out, mark+l)
	}
	return nil
}

func runPull(app *App, args []string) error {
	fs := newFlags("pull", app)
	category := fs.String("category", "", "only this trade category, e.g. accessory.ring, armour.chest, weapon.dagger")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := app.needAccount(); err != nil {
		return err
	}
	app.logf("pulling public stash tabs for %s in %s (this takes a few minutes; avoid the trade site meanwhile)", app.Account, app.League)
	start := time.Now()
	res, err := app.tradeClient().Pull(app.League, app.Account, *category)
	if res == nil || len(res.Items) == 0 {
		if err != nil {
			return err
		}
		return fmt.Errorf("no items found: are your stash tabs set to public, and is %q the right account?", app.Account)
	}
	snap := &store.Snapshot{
		Account: app.Account, League: app.League, PulledAt: time.Now().UTC(),
		Expected: res.Expected, Partial: err != nil || *category != "", Items: res.Items,
	}
	if serr := store.SaveSnapshot(snap); serr != nil {
		return serr
	}
	p, _ := store.SnapshotPath(app.League, app.Account)
	app.logf("saved %d items in %s to %s", len(res.Items), time.Since(start).Round(time.Second), p)
	if res.Expected > len(res.Items) {
		app.logf("the trade site reported %d items; %d couldn't be reached by search", res.Expected, res.Expected-len(res.Items))
	}
	if err != nil {
		app.logf("the pull stopped early (%v); the items fetched so far were saved", err)
	}
	app.prices(false)
	fmt.Fprintln(app.Out)
	return runSummary(app, nil)
}

// row is one item ready to display.
type row struct {
	e     item.Entry
	it    *item.Item
	slot  item.Slot
	st    item.Stats
	value float64 // divines; listed price if any, else estimate
	how   string  // "listed", "estimate" or ""
}

// skipped counts items that couldn't be read, so no command hides them silently.
var skipped int

func buildRows(entries []item.Entry, book *price.Book) []row {
	rows := make([]row, 0, len(entries))
	skipped = 0
	for _, e := range entries {
		it, err := e.Decode()
		if err != nil {
			skipped++
			continue
		}
		r := row{e: e, it: it, slot: it.Slot(), st: it.Stats()}
		if v, ok := book.Listed(e.Price); ok && e.Price != "" {
			r.value, r.how = v, "listed"
		} else if v, ok := book.Value(it); ok {
			r.value, r.how = v, "estimate"
		}
		rows = append(rows, r)
	}
	return rows
}

func (r row) priceText(book *price.Book) string {
	switch r.how {
	case "listed":
		return r.e.Price + " (listed)"
	case "estimate":
		return "~" + book.Format(r.value)
	}
	if r.e.Price != "" {
		return r.e.Price + " (listed)"
	}
	return "-"
}

func runStash(app *App, args []string) error {
	fs := newFlags("stash", app)
	slotArg := fs.String("slot", "", "only this slot: weapon, offhand, helmet, body, gloves, boots, belt, amulet, ring, jewel, charm, flask, gem, currency, maps")
	tab := fs.String("tab", "", "only stash tabs whose name contains this text")
	sortBy := fs.String("sort", "value", "sort within each slot: value, life, res, ilvl, name, tab")
	asJSON := fs.Bool("json", false, "print JSON (slot, stats and price added to each item) for scripts and spreadsheets")
	if err := fs.Parse(args); err != nil {
		return err
	}
	snap, err := app.snapshot()
	if err != nil {
		return err
	}
	var want item.Slot
	if *slotArg != "" {
		s, ok := item.ParseSlot(*slotArg)
		if !ok {
			return fmt.Errorf("unknown slot %q", *slotArg)
		}
		want = s
	}
	book := app.prices(false)
	rows := buildRows(snap.Items, book)

	var kept []row
	for _, r := range rows {
		if want != "" && r.slot != want {
			continue
		}
		if *tab != "" && !strings.Contains(strings.ToLower(r.e.Tab), strings.ToLower(*tab)) {
			continue
		}
		kept = append(kept, r)
	}
	if err := sortRows(kept, *sortBy); err != nil {
		return err
	}
	if *asJSON {
		return printJSON(app, kept, book)
	}

	w := tabwriter.NewWriter(app.Out, 0, 0, 2, ' ', 0)
	for _, sl := range item.Slots {
		var group []row
		for _, r := range kept {
			if r.slot == sl {
				group = append(group, r)
			}
		}
		if len(group) == 0 {
			continue
		}
		fmt.Fprintf(w, "\n== %s (%d)\n", strings.ToUpper(string(sl)), len(group))
		gear := sl != item.Currency && sl != item.Gem && sl != item.Endgame
		if gear {
			fmt.Fprintln(w, "ITEM\tBASE\tRARITY\tILVL\tLIFE\tRES F/C/L\tDPS\tPRICE\tTAB")
		} else {
			fmt.Fprintln(w, "ITEM\t\t\t\t\t\t\tPRICE\tTAB")
		}
		for _, r := range group {
			name := r.it.DisplayName()
			if !gear {
				fmt.Fprintf(w, "%s\t\t\t\t\t\t\t%s\t%s\n", name, r.priceText(book), orDash(r.e.Tab))
				continue
			}
			base := r.it.Base()
			if k := r.it.Kind(); k != "" && base == "" {
				base = k
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\t%s\t%s\t%s\t%s\n",
				name, base, r.it.Rarity, r.it.Ilvl, num(r.st.Life), resText(r.st), dps(r.it), r.priceText(book), orDash(r.e.Tab))
		}
	}
	w.Flush()
	fmt.Fprintf(app.Out, "\n%d items. %s\n", len(kept), ageNote(snap))
	return nil
}

func sortRows(rows []row, by string) error {
	var less func(a, b row) bool
	switch by {
	case "value":
		less = func(a, b row) bool { return a.value > b.value }
	case "life":
		less = func(a, b row) bool { return a.st.Life > b.st.Life }
	case "res":
		less = func(a, b row) bool { return a.st.Ele() > b.st.Ele() }
	case "ilvl":
		less = func(a, b row) bool { return a.it.Ilvl > b.it.Ilvl }
	case "name":
		less = func(a, b row) bool { return a.it.DisplayName() < b.it.DisplayName() }
	case "tab":
		less = func(a, b row) bool {
			if a.e.Tab != b.e.Tab {
				return a.e.Tab < b.e.Tab
			}
			if a.e.Y != b.e.Y {
				return a.e.Y < b.e.Y
			}
			return a.e.X < b.e.X
		}
	default:
		return fmt.Errorf("unknown sort %q (use value, life, res, ilvl, name or tab)", by)
	}
	sort.SliceStable(rows, func(i, j int) bool { return less(rows[i], rows[j]) })
	return nil
}

func printJSON(app *App, rows []row, book *price.Book) error {
	type out struct {
		Slot     string          `json:"slot"`
		Kind     string          `json:"kind,omitempty"`
		Name     string          `json:"name"`
		Tab      string          `json:"tab"`
		Life     int             `json:"life"`
		Fire     int             `json:"fire_res"`
		Cold     int             `json:"cold_res"`
		Light    int             `json:"lightning_res"`
		Chaos    int             `json:"chaos_res"`
		ValueDiv float64         `json:"value_div,omitempty"`
		Price    string          `json:"price,omitempty"`
		Item     json.RawMessage `json:"item"`
	}
	list := make([]out, 0, len(rows))
	for _, r := range rows {
		list = append(list, out{
			Slot: string(r.slot), Kind: r.it.Kind(), Name: r.it.DisplayName(), Tab: r.e.Tab,
			Life: r.st.Life, Fire: r.st.Fire, Cold: r.st.Cold, Light: r.st.Light, Chaos: r.st.Chaos,
			ValueDiv: r.value, Price: r.priceText(book), Item: r.e.Item,
		})
	}
	enc := json.NewEncoder(app.Out)
	enc.SetIndent("", "  ")
	return enc.Encode(list)
}

func runSummary(app *App, _ []string) error {
	snap, err := app.snapshot()
	if err != nil {
		return err
	}
	book := app.prices(false)
	rows := buildRows(snap.Items, book)
	type agg struct {
		n, priced int
		value     float64
	}
	by := map[item.Slot]*agg{}
	var total float64
	for _, r := range rows {
		a := by[r.slot]
		if a == nil {
			a = &agg{}
			by[r.slot] = a
		}
		a.n++
		if r.value > 0 {
			a.priced++
			a.value += r.value
			total += r.value
		}
	}
	w := tabwriter.NewWriter(app.Out, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintln(w, "SLOT\tITEMS\tPRICED\tVALUE\t")
	for _, sl := range item.Slots {
		if a := by[sl]; a != nil {
			v := "-"
			if a.value > 0 && book != nil {
				v = book.Format(a.value)
			}
			fmt.Fprintf(w, "%s\t%d\t%d\t%s\t\n", sl, a.n, a.priced, v)
		}
	}
	w.Flush()
	fmt.Fprintf(app.Out, "\n%d items in %s.", len(rows), tabCount(snap))
	if skipped > 0 {
		fmt.Fprintf(app.Out, " %d items couldn't be read (please report this).", skipped)
	}
	if book != nil && total > 0 {
		fmt.Fprintf(app.Out, " Priced items are worth about %s (1 div = %s ex = %s chaos).", book.Format(total), trimF(book.ExPerDiv), trimF(book.ChaosPerDiv))
	}
	fmt.Fprintf(app.Out, "\nGear has no estimate: each rare rolls differently. Listed prices are used where you set one. %s\n", ageNote(snap))
	return nil
}

func runShow(app *App, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: exile show TEXT   (part of an item name, e.g. exile show \"mind clasp\")")
	}
	q := strings.ToLower(strings.Join(args, " "))
	snap, err := app.snapshot()
	if err != nil {
		return err
	}
	book := app.prices(false)
	n := 0
	for _, r := range buildRows(snap.Items, book) {
		hay := strings.ToLower(r.it.DisplayName() + " " + r.it.TypeLine + " " + r.it.BaseType)
		if !strings.Contains(hay, q) {
			continue
		}
		n++
		printItem(app, r, book)
	}
	if n == 0 {
		return fmt.Errorf("no saved item matches %q", q)
	}
	return nil
}

func printItem(app *App, r row, book *price.Book) {
	it := r.it
	w := app.Out
	fmt.Fprintf(w, "== %s", it.DisplayName())
	if b := it.Base(); b != "" {
		fmt.Fprintf(w, " (%s)", b)
	}
	fmt.Fprintf(w, "\n   %s %s, item level %d, tab %q at %d,%d, price %s\n", it.Rarity, r.slot, it.Ilvl, r.e.Tab, r.e.X, r.e.Y, r.priceText(book))
	for _, p := range it.Properties {
		if len(p.Values) > 0 {
			fmt.Fprintf(w, "   %s\n", p)
		}
	}
	if len(it.Requirements) > 0 {
		var reqs []string
		for _, p := range it.Requirements {
			reqs = append(reqs, p.String())
		}
		fmt.Fprintf(w, "   Requires %s\n", strings.Join(reqs, ", "))
	}
	for _, m := range it.ModGroups() {
		tier := m.Tier
		if tier == "" {
			tier = m.Group
		}
		line := fmt.Sprintf("   %-9s %s", tier, m.Text)
		if m.Range != "" {
			line += "  (" + m.Range + ")"
		}
		fmt.Fprintln(w, line)
	}
	if it.Corrupted {
		fmt.Fprintln(w, "   CORRUPTED")
	}
	if r.st.Life > 0 || r.st.Ele() > 0 || r.st.Chaos > 0 {
		fmt.Fprintf(w, "   -> life %d, elemental res %d%% (fire %d / cold %d / lightning %d), chaos %d%%\n", r.st.Life, r.st.Ele(), r.st.Fire, r.st.Cold, r.st.Light, r.st.Chaos)
	}
	fmt.Fprintln(w, "   tiers: P = prefix, S = suffix; a LOWER number is better (P1 is the best roll)")
	fmt.Fprintln(w)
}

func runDiff(app *App, _ []string) error {
	cur, err := app.snapshot()
	if err != nil {
		return err
	}
	prev, err := store.LoadPrevious(app.League, app.Account)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("only one pull saved so far: run  exile pull  again later to see changes")
	}
	if err != nil {
		return err
	}
	book := app.prices(false)
	index := func(s *store.Snapshot) map[string]row {
		m := map[string]row{}
		for _, r := range buildRows(s.Items, book) {
			m[r.it.ID] = r
		}
		return m
	}
	a, b := index(prev), index(cur)
	var added, removed []row
	for id, r := range b {
		if _, ok := a[id]; !ok {
			added = append(added, r)
		}
	}
	for id, r := range a {
		if _, ok := b[id]; !ok {
			removed = append(removed, r)
		}
	}
	show := func(title string, rows []row) {
		sortRows(rows, "value")
		fmt.Fprintf(app.Out, "\n%s (%d)\n", title, len(rows))
		w := tabwriter.NewWriter(app.Out, 0, 0, 2, ' ', 0)
		for _, r := range rows {
			fmt.Fprintf(w, "  %s\t%s\t%s\t%s\n", r.slot, r.it.DisplayName(), r.priceText(book), orDash(r.e.Tab))
		}
		w.Flush()
	}
	fmt.Fprintf(app.Out, "comparing %s pull (%d items) with %s pull (%d items)\n",
		prev.PulledAt.Local().Format("Jan 2 15:04"), len(prev.Items), cur.PulledAt.Local().Format("Jan 2 15:04"), len(cur.Items))
	for _, s := range []*store.Snapshot{prev, cur} {
		if s.Partial || s.Expected > len(s.Items) {
			fmt.Fprintf(app.Out, "note: the %s pull was incomplete, so some items below may only look added or removed\n", s.PulledAt.Local().Format("Jan 2 15:04"))
		}
	}
	show("ADDED", added)
	show("REMOVED (sold, moved to a private tab, or picked up)", removed)
	return nil
}

func runPrices(app *App, args []string) error {
	fs := newFlags("prices", app)
	refresh := fs.Bool("refresh", false, "download fresh prices now")
	search := fs.String("search", "", "only names containing this text")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if app.League == "" {
		return errors.New("no league set: run  exile config -league 'League Name'")
	}
	book := app.prices(*refresh)
	if book == nil {
		return errors.New("no prices available")
	}
	type p struct {
		name string
		v    float64
	}
	var list []p
	for k, v := range book.ByName {
		if *search == "" || strings.Contains(k, strings.ToLower(*search)) {
			list = append(list, p{book.Names[k], v})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].v > list[j].v })
	w := tabwriter.NewWriter(app.Out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ITEM\tVALUE")
	for _, x := range list {
		fmt.Fprintf(w, "%s\t%s\n", x.name, book.Format(x.v))
	}
	w.Flush()
	fmt.Fprintf(app.Out, "\n1 Divine = %s Exalted = %s Chaos. Prices from poe.ninja, %s.\n",
		trimF(book.ExPerDiv), trimF(book.ChaosPerDiv), book.FetchedAt.Local().Format("Jan 2 15:04"))
	return nil
}

func runImport(app *App, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: exile import FILE")
	}
	if err := app.needAccount(); err != nil {
		return err
	}
	entries, err := store.ImportEntries(args[0])
	if err != nil {
		return err
	}
	at := time.Now().UTC()
	if fi, err := os.Stat(args[0]); err == nil {
		at = fi.ModTime().UTC()
	}
	if err := store.SaveSnapshot(&store.Snapshot{Account: app.Account, League: app.League, PulledAt: at, Items: entries}); err != nil {
		return err
	}
	app.logf("imported %d items from %s", len(entries), args[0])
	return nil
}

// ---- small helpers ----

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func num(n int) string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(n)
}

func resText(st item.Stats) string {
	if st.Ele() == 0 {
		return ""
	}
	return fmt.Sprintf("%d/%d/%d", st.Fire, st.Cold, st.Light)
}

func dps(it *item.Item) string {
	total, _, _ := it.DPS()
	if total == 0 {
		return ""
	}
	return strconv.FormatFloat(total, 'f', 0, 64)
}

func trimF(f float64) string { return strconv.FormatFloat(f, 'f', 1, 64) }

func tabCount(s *store.Snapshot) string {
	tabs := map[string]bool{}
	for _, e := range s.Items {
		tabs[e.Tab] = true
	}
	return fmt.Sprintf("%d public tabs", len(tabs))
}

func ageNote(s *store.Snapshot) string {
	note := "Saved " + humanAge(time.Since(s.PulledAt)) + " ago"
	if s.Partial {
		note += " (partial pull)"
	}
	return note + "; run  exile pull  to refresh."
}

func humanAge(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "moments"
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d h", int(d.Hours()))
	default:
		return fmt.Sprintf("%d days", int(d.Hours()/24))
	}
}
