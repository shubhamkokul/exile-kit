package trade

import (
	"strconv"
	"strings"

	"github.com/shubhamkokul/exile-kit/internal/item"
)

type batch struct {
	query string
	ids   []string
}

// PullResult is everything one pull found.
type PullResult struct {
	Items    []item.Entry
	Expected int // items the searches reported; can exceed len(Items) if some couldn't be reached
}

// Pull lists every item the account has in public stash tabs. A search
// returns at most 50 ids, so it splits by category and then rarity
// whenever one search has more hits than it returns. Partial results come
// back with the error.
func (c *Client) Pull(league, account, category string) (*PullResult, error) {
	cats, err := c.Categories()
	if err != nil {
		return nil, err
	}
	var batches []batch
	expected := 0
	if err := c.collect(league, account, category, "", cats, &batches, &expected); err != nil {
		return &PullResult{}, err
	}

	res := &PullResult{Expected: expected}
	seen := map[string]bool{}
	total := uniq(batches)
	for _, b := range batches {
		var ids []string
		for _, id := range b.ids {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		for i := 0; i < len(ids); i += 10 {
			end := min(i+10, len(ids))
			got, err := c.Fetch(b.query, ids[i:end])
			if err != nil {
				return res, err
			}
			for _, r := range got {
				e := item.Entry{Tab: r.Listing.Stash.Name, X: r.Listing.Stash.X, Y: r.Listing.Stash.Y, Item: r.Item}
				if p := r.Listing.Price; p != nil {
					e.Price = strconv.FormatFloat(p.Amount, 'f', -1, 64) + " " + p.Currency
				}
				res.Items = append(res.Items, e)
			}
			c.Logf("fetched %d/%d items", len(res.Items), total)
		}
	}
	return res, nil
}

var rarities = []string{"normal", "magic", "rare", "unique"}

// collect gathers every item id for one (category, rarity) bucket:
//   - up to 50 hits: one search is enough;
//   - up to 100: repeat the search oldest-first; together they cover it all;
//   - more: split by top-level category, then by rarity.
func (c *Client) collect(league, account, cat, rar string, cats []string, out *[]batch, expected *int) error {
	r, err := c.Search(league, account, cat, rar, "desc")
	if err != nil {
		return err
	}
	if cat == "" && rar == "" {
		*expected = r.Total
	}
	label := strings.TrimSpace(orAll(cat) + " " + rar)
	c.Logf("search %-22s %d items", label, r.Total)
	if r.Total == 0 {
		return nil
	}
	if r.Total <= len(r.Result) {
		*out = append(*out, batch{r.ID, r.Result})
		return nil
	}

	if r.Total <= 2*len(r.Result) || (cat != "" && rar != "") {
		var tmp []batch
		if err := c.bothEnds(league, account, cat, rar, label, r, &tmp); err != nil {
			return err
		}
		// Items listed together share a timestamp, so the two pages can overlap.
		// If they missed some and a rarity split is still possible, use that instead.
		if uniq(tmp) >= r.Total || cat == "" || rar != "" {
			*out = append(*out, tmp...)
			return nil
		}
		c.Logf("  newest+oldest pages found %d of %d, splitting %s by rarity", uniq(tmp), r.Total, label)
		before := uniq(*out)
		for _, rr := range rarities {
			if err := c.collect(league, account, cat, rr, cats, out, expected); err != nil {
				return err
			}
		}
		if uniq(*out)-before < r.Total {
			*out = append(*out, tmp...) // keep what the rarity split can't reach (gems, currency)
		}
		return nil
	}

	before := uniq(*out)
	if cat == "" {
		for _, s := range topLevel(cats) {
			if err := c.collect(league, account, s, "", cats, out, expected); err != nil {
				return err
			}
		}
	} else {
		for _, rr := range rarities {
			if err := c.collect(league, account, cat, rr, cats, out, expected); err != nil {
				return err
			}
		}
	}
	if got := uniq(*out) - before; got < r.Total {
		c.Logf("warning: %s has %d items, the split found %d", label, r.Total, got)
	}
	return nil
}

func (c *Client) bothEnds(league, account, cat, rar, label string, first *SearchResult, out *[]batch) error {
	*out = append(*out, batch{first.ID, first.Result})
	r, err := c.Search(league, account, cat, rar, "asc")
	if err != nil {
		return err
	}
	*out = append(*out, batch{r.ID, r.Result})
	if covered := len(first.Result) + len(r.Result); covered < first.Total {
		c.Logf("note: %s: newest+oldest pages hold %d ids for %d items", label, covered, first.Total)
	}
	return nil
}

// topLevel returns categories with no parent in the list: "weapon",
// "armour", and oddballs like "sanctum.relic".
func topLevel(cats []string) []string {
	known := map[string]bool{}
	for _, c := range cats {
		known[c] = true
	}
	var tops []string
	for _, c := range cats {
		parent, _, hasDot := strings.Cut(c, ".")
		if !hasDot || !known[parent] {
			tops = append(tops, c)
		}
	}
	return tops
}

func uniq(bs []batch) int {
	seen := map[string]bool{}
	for _, b := range bs {
		for _, id := range b.ids {
			seen[id] = true
		}
	}
	return len(seen)
}

func orAll(s string) string {
	if s == "" {
		return "(all)"
	}
	return s
}
