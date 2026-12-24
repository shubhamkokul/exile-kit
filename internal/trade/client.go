// Package trade reads the PoE2 trade site (pathofexile.com/api/trade2).
//
// This is not part of GGG's documented API: the trade site's own web
// front end uses it. The client is deliberately polite: it identifies
// itself, follows the X-Rate-Limit headers, and leaves a quarter of every
// budget free for the player's own trade browsing, which shares the limit.
package trade

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	BaseURL = "https://www.pathofexile.com/api/trade2"
	minGap  = 600 * time.Millisecond // floor between any two requests
)

// Client talks to the trade site. Search and fetch have separate limit
// policies, so each gets its own clock.
type Client struct {
	HTTP      *http.Client
	UserAgent string
	Logf      func(format string, args ...any)
	Debug     bool

	next map[string]time.Time
	last time.Time
}

func NewClient(userAgent string) *Client {
	return &Client{
		HTTP:      &http.Client{Timeout: 30 * time.Second},
		UserAgent: userAgent,
		Logf:      func(string, ...any) {},
		next:      map[string]time.Time{},
	}
}

func (c *Client) do(policy, method, u string, body []byte) ([]byte, error) {
	for attempt := 0; attempt < 4; attempt++ {
		wait := time.Until(c.next[policy])
		if gap := minGap - time.Since(c.last); gap > wait {
			wait = gap
		}
		if wait > 0 {
			if wait > 2*time.Second {
				c.Logf("rate limit (%s): waiting %s", policy, wait.Round(time.Second))
			}
			time.Sleep(wait)
		}

		req, err := http.NewRequest(method, u, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.UserAgent)
		req.Header.Set("Accept", "application/json")
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.HTTP.Do(req)
		c.last = time.Now()
		if err != nil { // DNS hiccup, dropped connection: back off and retry
			if attempt == 3 {
				return nil, err
			}
			back := time.Duration(5*(attempt+1)) * time.Second
			c.Logf("network error (%v): retrying in %s", err, back)
			time.Sleep(back)
			continue
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		c.next[policy] = time.Now().Add(limitWait(resp.Header))
		if c.Debug {
			c.Logf("%s %s -> %d  %s", method, policy, resp.StatusCode, limitHeaders(resp.Header))
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			secs, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
			if secs <= 0 {
				secs = 60
			}
			c.next[policy] = time.Now().Add(time.Duration(secs) * time.Second)
			c.Logf("429 Too Many Requests on %s: retrying in %ds (%s)", policy, secs, limitHeaders(resp.Header))
			c.Logf("tip: the trade website and in-game market share this limit; avoid them while a pull runs")
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("%s %s: HTTP %d: %s", method, u, resp.StatusCode, truncate(string(data), 300))
		}
		return data, nil
	}
	return nil, fmt.Errorf("%s %s: still rate limited after retries", method, u)
}

// limitWait reads rules like
//
//	X-Rate-Limit-Rules: Ip
//	X-Rate-Limit-Ip:       5:10:60,15:60:300      (max hits : period s : penalty s)
//	X-Rate-Limit-Ip-State: 1:10:0,1:60:0          (hits : period s : active penalty s)
//
// and returns how long to hold off before the next request on this policy.
func limitWait(h http.Header) time.Duration {
	var wait time.Duration
	for _, rule := range strings.Split(h.Get("X-Rate-Limit-Rules"), ",") {
		rule = strings.TrimSpace(rule)
		if rule == "" {
			continue
		}
		limits := strings.Split(h.Get("X-Rate-Limit-"+rule), ",")
		states := strings.Split(h.Get("X-Rate-Limit-"+rule+"-State"), ",")
		for i := 0; i < len(limits) && i < len(states); i++ {
			l, s := triple(limits[i]), triple(states[i])
			if l == nil || s == nil {
				continue
			}
			var d time.Duration
			switch {
			case s[2] > 0: // already restricted
				d = time.Duration(s[2]) * time.Second
			case s[0] >= l[0]*3/4: // keep a quarter of each budget for the player's own trading
				d = time.Duration(l[1]) * time.Second
			}
			if d > wait {
				wait = d
			}
		}
	}
	return wait
}

func limitHeaders(h http.Header) string {
	var parts []string
	for _, rule := range strings.Split(h.Get("X-Rate-Limit-Rules"), ",") {
		rule = strings.TrimSpace(rule)
		if rule == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s limit=%s state=%s", rule, h.Get("X-Rate-Limit-"+rule), h.Get("X-Rate-Limit-"+rule+"-State")))
	}
	if p := h.Get("X-Rate-Limit-Policy"); p != "" {
		parts = append([]string{"policy=" + p}, parts...)
	}
	return strings.Join(parts, "; ")
}

func triple(s string) []int {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 3 {
		return nil
	}
	out := make([]int, 3)
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil
		}
		out[i] = n
	}
	return out
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// ---- endpoints ----

type SearchResult struct {
	ID     string   `json:"id"`
	Result []string `json:"result"`
	Total  int      `json:"total"`
}

// Search finds an account's items, newest first ("desc") or oldest first
// ("asc"). It returns at most 50 ids.
func (c *Client) Search(league, account, category, rarity, order string) (*SearchResult, error) {
	typeFilters := map[string]any{}
	if category != "" {
		typeFilters["category"] = map[string]string{"option": category}
	}
	if rarity != "" {
		typeFilters["rarity"] = map[string]string{"option": rarity}
	}
	filters := map[string]any{
		"trade_filters": map[string]any{"filters": map[string]any{
			"account":   map[string]string{"input": account},
			"sale_type": map[string]string{"option": "any"},
		}},
	}
	if len(typeFilters) > 0 {
		filters["type_filters"] = map[string]any{"filters": typeFilters}
	}
	q := map[string]any{
		"query": map[string]any{"status": map[string]string{"option": "any"}, "filters": filters},
		"sort":  map[string]string{"indexed": order},
	}
	body, _ := json.Marshal(q)

	data, err := c.do("search", "POST", BaseURL+"/search/poe2/"+url.PathEscape(league), body)
	if err != nil {
		return nil, err
	}
	var r SearchResult
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("decode search: %w", err)
	}
	return &r, nil
}

type Listing struct {
	Stash struct {
		Name string `json:"name"`
		X    int    `json:"x"`
		Y    int    `json:"y"`
	} `json:"stash"`
	Price *struct {
		Amount   float64 `json:"amount"`
		Currency string  `json:"currency"`
	} `json:"price"`
}

type FetchResult struct {
	ID      string          `json:"id"`
	Listing Listing         `json:"listing"`
	Item    json.RawMessage `json:"item"`
}

// Fetch returns full listings for up to 10 ids from one search.
func (c *Client) Fetch(queryID string, ids []string) ([]FetchResult, error) {
	u := fmt.Sprintf("%s/fetch/%s?query=%s&realm=poe2", BaseURL, strings.Join(ids, ","), url.QueryEscape(queryID))
	data, err := c.do("fetch", "GET", u, nil)
	if err != nil {
		return nil, err
	}
	var r struct {
		Result []*FetchResult `json:"result"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("decode fetch: %w", err)
	}
	out := make([]FetchResult, 0, len(r.Result))
	for _, fr := range r.Result {
		if fr != nil { // delisted items come back as null
			out = append(out, *fr)
		}
	}
	return out, nil
}

// Categories returns the trade site's item category ids ("accessory", "accessory.ring", ...).
func (c *Client) Categories() ([]string, error) {
	data, err := c.do("static", "GET", BaseURL+"/data/filters", nil)
	if err != nil {
		return nil, err
	}
	var r struct {
		Result []struct {
			Filters []struct {
				ID     string `json:"id"`
				Option struct {
					Options []struct {
						ID *string `json:"id"`
					} `json:"options"`
				} `json:"option"`
			} `json:"filters"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("decode filters: %w", err)
	}
	var cats []string
	for _, g := range r.Result {
		for _, f := range g.Filters {
			if f.ID != "category" {
				continue
			}
			for _, o := range f.Option.Options {
				if o.ID != nil && *o.ID != "" {
					cats = append(cats, *o.ID)
				}
			}
		}
	}
	if len(cats) == 0 {
		return nil, fmt.Errorf("no item categories found in /data/filters")
	}
	return cats, nil
}

// Leagues returns the PoE2 trade leagues, e.g. "Standard" and the current challenge league.
func (c *Client) Leagues() ([]string, error) {
	data, err := c.do("static", "GET", BaseURL+"/data/leagues", nil)
	if err != nil {
		return nil, err
	}
	var r struct {
		Result []struct {
			ID    string `json:"id"`
			Realm string `json:"realm"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("decode leagues: %w", err)
	}
	var out []string
	for _, l := range r.Result {
		if l.Realm == "" || l.Realm == "poe2" {
			out = append(out, l.ID)
		}
	}
	return out, nil
}
