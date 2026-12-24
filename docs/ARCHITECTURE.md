# Architecture

exile-kit is one Go binary (`exile`) with no dependencies beyond the standard library. It reads three outside sources, keeps everything it learns on disk, and answers most commands offline.

```
                ┌──────────────────────────── exile (cmd/exile) ────────────────────────────┐
                │                                                                           │
  you ─────────▶│  internal/cli      commands: config, leagues, pull, stash, summary,       │
                │                    show, diff, prices, import  (+ char, tree, compare)   │
                │        │                                                                  │
                │        ├──▶ internal/trade   trade-site client + rate limiter + Pull()   │──▶ pathofexile.com/api/trade2
                │        │                                                                  │     (public stash listings)
                │        ├──▶ internal/price   poe.ninja exchange prices, divine-based      │──▶ poe.ninja/poe2/api/economy
                │        │                                                                  │     (currency & stackables)
                │        ├──▶ internal/pob     (phase 2) read Path of Building's files      │◀── PoB's poe_api_response.json
                │        │                                                                  │     + Builds/*.xml (your character)
                │        ├──▶ internal/item    item model: mods, tiers, stats, slot         │
                │        │                     (pure functions, no I/O)                     │
                │        └──▶ internal/store   config + snapshots + price cache on disk     │──▶ ~/.config/exile-kit/
                │                                                                           │    ~/.cache/exile-kit/
                └───────────────────────────────────────────────────────────────────────────┘
```

## Packages

| Package | Job | Talks to the network? |
|---|---|---|
| `cmd/exile` | `main()`, calls `cli.Run` | no |
| `internal/cli` | parses commands and flags, renders tables and JSON | through the packages below |
| `internal/trade` | trade-site search and fetch, rate limiting, the split-search `Pull` | yes: pathofexile.com |
| `internal/price` | downloads poe.ninja prices, values stacks, converts listed prices, formats div/ex | yes: poe.ninja |
| `internal/item` | decodes item JSON, mods with tiers (P5/S3) and roll ranges, life/resistance totals, slot and weapon kind | no |
| `internal/store` | config, snapshots (latest and previous), price cache; atomic writes | no |
| `internal/pob` *(phase 2)* | reads files Path of Building leaves after a character import | no |

The rule: **only `trade` and `price` touch the network**, and only `pull`, `leagues` and price refreshes call them. Everything else reads the local snapshot.

## Data flow: `exile pull`

1. `GET /api/trade2/data/filters` returns the item categories.
2. `POST /api/trade2/search/poe2/<league>` with the seller account filter, `sale_type: any`, `status: any`. A search returns at most 50 ids.
   - total ≤ 50: done. total ≤ 100: run it again oldest-first and merge.
   - more: split by top-level category, then by rarity (recursive).
3. `GET /api/trade2/fetch/<10 ids>?query=<id>&realm=poe2` returns full items with mod tiers, stash tab, position and the listed price.
4. `store.SaveSnapshot` writes `stash.json` and moves the last complete pull to `stash.prev.json`.
5. Prices refresh if older than an hour, then `summary` prints.

A pull of about 400 items takes a few minutes, mostly waiting on the search limit.

## Rate limiting

The trade site sends `X-Rate-Limit-Rules`, `X-Rate-Limit-<rule>` (hits:period:penalty) and `X-Rate-Limit-<rule>-State` on every response. The client:

- keeps a separate clock per policy (search, fetch, static);
- waits a full period once any window is ¾ used, leaving a quarter for the player's own trade browsing, **which shares the same per-IP budget**;
- on 429, waits `Retry-After` (often 600 s) and logs the limit headers (`-debug` logs them for every request);
- spaces all requests at least 600 ms apart and retries network errors.

Seen in Dec 2026: search `5:10:60, 15:60:300, 30:300:1800`; fetch `12:4:10, 16:12:300, 50:300:300`.

## Slot classification

The trade item JSON has no slot field. The icon URL does carry the game's art path, base64-encoded:

```
https://web.poecdn.com/gen/image/<base64 [w, h, {"f": "2DItems/Armours/Helmets/..."}]>/<hash>/<file>.png
```

`item.Slot()` decodes it and maps `Armours/Helmets` to Helmet, `Weapons/*/Daggers` to Weapon (kind Dagger), and so on. If there's no art path it falls back on `frameType` (5 = currency, 4 = gem), and finally Other.

## Prices

- Source: poe.ninja's PoE2 exchange overview, one request per category (Currency, Essences, Runes, SoulCores, Ritual, Fragments, Abyss, Breach, Delirium, Expedition, Idols, UncutGems, LineageSupportGems), cached per league for an hour.
- Values are stored in Divine Orbs. Display is whole divines, or Exalted Orbs below 1 div.
- **A price you listed always wins over the estimate.** Rares and uniques have no estimate (see the roadmap for `pricecheck`).

## Local storage

```
~/.config/exile-kit/config.json                                    {account, league}
~/.cache/exile-kit/<league>/<account>/stash.json                   latest pull (Snapshot)
~/.cache/exile-kit/<league>/<account>/stash.prev.json              previous complete pull
~/.cache/exile-kit/<league>/prices.json                            price book
```

These are Go's `os.UserConfigDir`/`os.UserCacheDir`, so on macOS and Windows they land in the usual places. `EXILE_KIT_HOME` puts everything in one folder. Writes go to a `.tmp` file first and are then renamed, so an interrupted save can't corrupt a snapshot. A partial pull never replaces a complete one as "previous".

## Phase 2: character data through Path of Building

See [pob-import.md](pob-import.md). In short: Path of Building is a GGG-approved OAuth app. After you import your character there, it leaves the raw API response (`poe_api_response.json`) and its build XML on disk, and `internal/pob` reads them. exile-kit never logs in to GGG itself, and never uses PoB's client id.

## What this tool never does

- Read or change game files, memory or the game client (ToS 7b/7c/7i).
- Use session cookies (POESESSID) or another app's OAuth credentials.
- Send anything except the account name and league to GGG, or anything personal to poe.ninja.
