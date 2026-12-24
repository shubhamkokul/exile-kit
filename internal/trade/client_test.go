package trade

import (
	"net/http"
	"testing"
	"time"
)

func hdr(limit, state string) http.Header {
	h := http.Header{}
	h.Set("X-Rate-Limit-Rules", "Ip")
	h.Set("X-Rate-Limit-Ip", limit)
	h.Set("X-Rate-Limit-Ip-State", state)
	return h
}

func TestLimitWait(t *testing.T) {
	cases := []struct {
		limit, state string
		want         time.Duration
	}{
		{"5:10:60,15:60:300", "1:10:0,1:60:0", 0},
		{"5:10:60,15:60:300", "4:10:0,4:60:0", 10 * time.Second},  // 4 >= 5*3/4
		{"5:10:60,15:60:300", "2:10:0,12:60:0", 60 * time.Second}, // 12 >= 15*3/4
		{"5:10:60,15:60:300", "6:10:60,6:60:0", 60 * time.Second}, // penalty active
	}
	for _, c := range cases {
		if got := limitWait(hdr(c.limit, c.state)); got != c.want {
			t.Errorf("%s / %s: got %s, want %s", c.limit, c.state, got, c.want)
		}
	}
}

func TestTopLevel(t *testing.T) {
	got := topLevel([]string{"weapon", "weapon.dagger", "armour", "armour.chest", "sanctum.relic"})
	want := []string{"weapon", "armour", "sanctum.relic"}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}
