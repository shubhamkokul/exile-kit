# exile-kit

Your Path of Exile 2 stash, sorted by slot and priced, in the terminal.

```
$ exile summary
              SLOT  ITEMS  PRICED    VALUE
            Weapon     80      34    67 ex
            Helmet     16       3  4.32 ex
              Ring     20       0        -
               Gem     74      74   276 ex
          Currency     64      55  2.2 div
...
410 items in 21 public tabs. Priced items are worth about 3.52 div (1 div = 298.2 ex = 24.8 chaos).
```

```
$ exile stash -slot ring -sort res
== RING (20)
ITEM          BASE        RARITY  ILVL  LIFE  RES F/C/L  PRICE  TAB
Rapture Turn  Topaz Ring  Rare    53          0/15/54    -      Ring-Amulet
Torment Turn  Ruby Ring   Rare    53          24/28/0    -      Ring-Amulet
...
```

**New to terminals? Read the [step-by-step guide](docs/GUIDE.md).** It covers installing on Windows, Mac and Linux, making your tabs public, and what every column means.

## Install

Download the zip or tar.gz for your system from [Releases](https://github.com/shubhamkokul/exile-kit/releases/latest), unpack it, and run `exile` from a terminal in that folder. The [guide](docs/GUIDE.md#2-install) walks through it, including the Windows and macOS security prompts.

With Go 1.24 or newer:

```
go install github.com/shubhamkokul/exile-kit/cmd/exile@latest
```

## Quick start

```
exile leagues                                              # find your league's exact name
exile config -account "YourName#1234" -league "Standard"   # your account name with the #number
exile pull                                                 # takes a few minutes; saved locally
exile summary
```

After one pull, every other command works offline from the saved copy.

| Command | What it shows |
|---|---|
| `exile stash` | every item, grouped by slot: weapon, off-hand, helmet, body, gloves, boots, belt, amulet, rings, jewels, charms, flasks, gems, currency, maps |
| `exile stash -slot ring -sort res` | one slot, sorted by `value`, `life`, `res`, `ilvl`, `name` or `tab` |
| `exile stash -json` | the same data as JSON, for scripts or spreadsheets |
| `exile summary` | item count and value per slot, and your currency total |
| `exile show "rapture turn"` | every mod with its tier and roll range |
| `exile diff` | what's new or gone since your previous pull |
| `exile prices -search essence` | current poe.ninja prices |

**Reading tiers:** `P` is a prefix and `S` a suffix. A **lower number is better**: P1 is the best possible roll of that mod.

**Prices:** currency, essences, runes, soul cores, omens, fragments and uncut gems are priced from [poe.ninja](https://poe.ninja/poe2/economy). If you listed an item, your listed price is shown instead. Rares and uniques have no estimate, because every rare rolls differently.

## Questions

**Why are some items missing?** exile-kit can only see items in **public** stash tabs, the same ones the trade site shows. Private tabs, your inventory and equipped gear aren't visible. Equipped gear and the passive tree are coming through Path of Building ([design](docs/pob-import.md)).

**The pull is slow or says "429".** The trade site allows only a few searches per minute per IP, and your own trade-site and in-game market browsing count against the same budget. Leave them alone while a pull runs. exile-kit waits as long as the site asks (sometimes 10 minutes) and then carries on.

**Where is my data?** In your user config and cache folders (`~/.config/exile-kit` and `~/.cache/exile-kit` on Linux). Set `EXILE_KIT_HOME` to keep everything in one folder. Nothing is uploaded anywhere.

## How it works

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). In short: it searches the official trade site for items listed by your account, reads prices from poe.ninja, and saves everything locally.

## Please read: GGG's API rules

GGG's documented developer API doesn't offer PoE2 stash access (it's PoE1 only), and new OAuth apps aren't being accepted. So exile-kit reads the **trade site's search API**, the same one the trade website uses. That API **is not part of GGG's documented API**, and GGG's developer guidelines say only documented resources may be used. exile-kit keeps its traffic low: it identifies itself, follows the rate-limit headers, and leaves a quarter of each budget free. Still, GGG can block it at any time. Use it at your own discretion.

exile-kit never reads or changes game files, never touches the game client, and never asks for your password or session cookie.

## Roadmap

Character import, upgrade finder, resistance fixer, "explain this item", price checks for rares and more: see [docs/ROADMAP.md](docs/ROADMAP.md).

## License

[MIT](LICENSE)

This product isn't affiliated with or endorsed by Grinding Gear Games in any way.
