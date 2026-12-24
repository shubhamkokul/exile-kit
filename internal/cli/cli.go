// Package cli implements the exile command line.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/shubhamkokul/exile-kit/internal/price"
	"github.com/shubhamkokul/exile-kit/internal/store"
	"github.com/shubhamkokul/exile-kit/internal/trade"
)

// Version is set at build time with -ldflags "-X .../cli.Version=v0.1.0".
var Version = "dev"

const repoURL = "https://github.com/shubhamkokul/exile-kit"

func userAgent() string { return "exile-kit/" + Version + " (+" + repoURL + ")" }

type command struct {
	name, args, help string
	run              func(app *App, args []string) error
}

var commands = []command{
	{"config", "[-account NAME#1234] [-league NAME]", "set or show your default account and league", runConfig},
	{"leagues", "", "list the PoE2 trade leagues", runLeagues},
	{"pull", "[-category accessory.ring]", "download your public stash tabs and save them locally", runPull},
	{"stash", "[-slot ring] [-tab NAME] [-sort value|life|res|ilvl|name] [-json]", "list saved items grouped by slot (helmet, body, rings, currency...)", runStash},
	{"summary", "", "count and value per slot, and your currency total", runSummary},
	{"show", "TEXT", "every mod, tier and roll range on items whose name contains TEXT", runShow},
	{"diff", "", "what was added or removed since the previous pull", runDiff},
	{"prices", "[-refresh] [-search TEXT]", "currency and stackable prices from poe.ninja", runPrices},
	{"import", "FILE", "load a stash.json written by the older poe2-stash tool", runImport},
	{"version", "", "print the version", func(*App, []string) error { fmt.Println("exile-kit", Version); return nil }},
}

// App carries settings shared by all commands.
type App struct {
	Out     io.Writer
	Err     io.Writer
	Config  store.Config
	Account string
	League  string
	Debug   bool
}

func (a *App) logf(format string, args ...any) { fmt.Fprintf(a.Err, format+"\n", args...) }

func (a *App) tradeClient() *trade.Client {
	c := trade.NewClient(userAgent())
	c.Logf = a.logf
	c.Debug = a.Debug
	return c
}

// needAccount checks that account and league are known.
func (a *App) needAccount() error {
	if a.Account == "" {
		return errors.New("no account set: run  exile config -account \"Name#1234\"  (your account name with the #number, as shown on pathofexile.com)")
	}
	if a.League == "" {
		return errors.New("no league set: run  exile leagues  then  exile config -league 'League Name'")
	}
	return nil
}

func (a *App) snapshot() (*store.Snapshot, error) {
	if err := a.needAccount(); err != nil {
		return nil, err
	}
	s, err := store.LoadSnapshot(a.League, a.Account)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("no saved stash for %s in %s yet: run  exile pull", a.Account, a.League)
	}
	return s, err
}

// prices returns cached prices, refreshing them when older than an hour.
// Price problems never stop a command: it just shows no estimates.
func (a *App) prices(refresh bool) *price.Book {
	if a.League == "" {
		return nil
	}
	b, err := store.LoadPrices(a.League)
	if err == nil && !refresh && !b.Stale(time.Hour) {
		return b
	}
	a.logf("updating prices from poe.ninja...")
	nb, ferr := price.Fetch(&http.Client{Timeout: 20 * time.Second}, userAgent(), a.League, a.logf)
	if ferr != nil {
		a.logf("prices unavailable: %v", ferr)
		return b // possibly stale, still better than nothing
	}
	if err := store.SavePrices(nb); err != nil {
		a.logf("could not save prices: %v", err)
	}
	return nb
}

// Run is the entry point: exile [global flags] <command> [flags].
func Run(argv []string) int {
	app := &App{Out: os.Stdout, Err: os.Stderr}
	global := flag.NewFlagSet("exile", flag.ContinueOnError)
	global.SetOutput(app.Err)
	account := global.String("account", "", "account name with #number (overrides config)")
	league := global.String("league", "", "league name (overrides config)")
	global.BoolVar(&app.Debug, "debug", false, "log every request and its rate-limit state")
	global.Usage = func() { usage(app.Err) }
	if err := global.Parse(argv); err != nil {
		return 2
	}
	rest := global.Args()
	if len(rest) == 0 || rest[0] == "help" || rest[0] == "-h" || rest[0] == "--help" {
		usage(app.Out)
		return 0
	}

	cfg, err := store.LoadConfig()
	if err != nil {
		app.logf("reading config: %v", err)
	}
	app.Config = cfg
	app.Account = firstNonEmpty(*account, os.Getenv("EXILE_ACCOUNT"), cfg.Account)
	app.League = firstNonEmpty(*league, os.Getenv("EXILE_LEAGUE"), cfg.League)

	for _, c := range commands {
		if c.name == rest[0] {
			if err := c.run(app, rest[1:]); err != nil {
				if !errors.Is(err, flag.ErrHelp) {
					app.logf("error: %v", err)
				}
				return 1
			}
			return 0
		}
	}
	app.logf("unknown command %q\n", rest[0])
	usage(app.Err)
	return 2
}

func usage(w io.Writer) {
	fmt.Fprintf(w, "exile-kit %s: your Path of Exile 2 stash, sorted and priced, in the terminal.\n\n", Version)
	fmt.Fprintln(w, "Usage: exile [-account NAME#1234] [-league NAME] [-debug] <command> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	for _, c := range commands {
		fmt.Fprintf(w, "  %-9s %s\n", c.name, c.help)
		if c.args != "" {
			fmt.Fprintf(w, "  %-9s   %s\n", "", c.args)
		}
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "First time:  exile config -account \"Name#1234\" -league \"Standard\"  then  exile pull")
	fmt.Fprintln(w, "Only items in PUBLIC stash tabs are visible. exile-kit isn't affiliated with or endorsed by Grinding Gear Games.")
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func newFlags(name string, app *App) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(app.Err)
	return fs
}
