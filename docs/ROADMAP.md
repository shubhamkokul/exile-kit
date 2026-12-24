# Roadmap

The goal: make PoE2's gear, currency and build questions answerable by someone who doesn't want to learn trade-site filters, mod tiers or spreadsheet math.

## v0.1: stash, sorted and priced (done)

- `pull`: every item in your public stash tabs, saved locally
- `stash`: grouped by slot (weapon, off-hand, helmet, body, gloves, boots, belt, amulet, rings, jewels, charms, flasks, gems, currency, maps), sortable by value, life, resistance or item level, with `-json` output
- `summary`: counts and value per slot, currency total in div/ex
- `show`: every mod with its tier and roll range, in plain words
- `diff`: what's new or gone since the last pull
- `prices`: poe.ninja prices for currency and stackables

## v0.2: your character (Path of Building bridge)

See [pob-import.md](pob-import.md).

- `char`: equipped gear, life, resistances and DPS from your PoB import
- `tree -guide <stage>`: passives you're missing or have extra compared with a build guide's `.build` file
- `compare`: each equipped slot against the best stash item for it

## v0.3: answers, not data

| Command | What a player asks | What it does |
|---|---|---|
| `upgrades` | "Is anything in my stash better than what I'm wearing?" | For each slot: stash items that beat the equipped one, in plain words ("+40 life, +20% cold resistance, −5% lightning resistance") |
| `resfix` | "My resistances are low. What do I swap?" | Searches stash rings, amulets, belts, boots, gloves and helmets for the combination that reaches the 75% cap, including the campaign penalty |
| `explain <item>` | "Is this item good?" | Each mod in plain English, its tier as "3rd best of 8", open prefix and suffix slots, and which mods suit your build |
| `craft <item>` | "What should I do with this item?" | Open-slot checks and safe next steps (Exalt into an open prefix, Essence, Annul odds) with rough costs |
| `pricecheck <item>` | "What's my rare worth?" | Opt-in trade search for similar items (main mods ±10%), showing the lowest listings. Rate-limited, one item at a time |
| `sell` | "What should I sell or vendor?" | Splits the stash into worth listing, bulk-sell currency, and vendor trash, with suggested prices |
| `guide` | "What should I be doing in this act?" | Reads the game's `BuildPlanner/*.build` guide files: skills, passives and gear targets for your level |

## v0.4: quality of life

- `watch`: pull every N minutes and send a desktop notification when something valuable shows up or a listing sells
- `export -md|-csv|-html`: share your stash or build with a friend, or open it in a spreadsheet
- `networth`: currency value over time from saved snapshots, with a chart
- Interactive TUI (`exile ui`) for browsing the stash with arrow keys
- Loot filter helper: install or update a community filter (e.g. NeverSink) at the strictness you choose

## Distribution (needed before going public)

- GoReleaser binaries for Windows, macOS and Linux on each tag, so players don't need Go
- Scoop (Windows), Homebrew (macOS) and AUR/Flatpak (Linux) packages
- A first-run wizard: `exile` with no config asks for account and league and checks the stash tabs are public

## Known limits

- Only public stash tabs are visible. Private tabs, the inventory and equipped gear need the PoB bridge.
- The trade site's search API isn't part of GGG's documented API. See the README.
- A search returns at most 50 ids, so a few items in very full tabs can be unreachable. `pull` reports how many.
