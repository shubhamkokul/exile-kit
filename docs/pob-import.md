# Phase 2: character import through Path of Building

Status: design, not built.

## Why

The trade site only shows items in public stash tabs. Equipped gear, jewels and the passive tree are only available through GGG's OAuth character API (`GET https://api.pathofexile.com/character/poe2/<name>`, scope `account:characters`). That needs a registered app, and GGG's developer page says "We are currently unable to process new applications."

## How Path of Building does it

Read from the PathOfBuilding-PoE2 source in Dec 2026 (`src/Classes/PoEAPI.lua`):

```
 PoB (registered public client "pob")              GGG
 1. browser ─▶ pathofexile.com/oauth/authorize?client_id=pob&response_type=code
              &scope=account:profile account:leagues account:characters account:trade
              &code_challenge=<S256>                              (PKCE, no secret)
 2. local server on http://localhost:<port> receives ?code=…
 3. POST /oauth/token (code + verifier)        ──▶ access token (10 h), refresh (7 d)
 4. GET api.pathofexile.com/character/poe2        ──▶ character list
 5. GET api.pathofexile.com/character/poe2/<name> ──▶ equipment, jewels, passives
 6. writes each response body to poe_api_response.json in its working directory
```

## Design

The player imports their character in PoB as usual. `exile` reads what PoB leaves on disk:

| Source | What we take |
|---|---|
| `poe_api_response.json` | `character.equipment[]` (same item schema as trade, so `internal/item` works on it unchanged), `jewels[]`, `passives.hashes[]`, class, ascendancy, level |
| `Path of Building (PoE2)/Builds/*.xml` | `<PlayerStat stat=… value=…>` (life, ES, evasion, resistances, DPS) and the `<Tree><Spec nodes=…>` tree |
| PoB's `src/TreeData/<version>/` | passive hash → node id and name |
| Game `BuildPlanner/*.build` guide files (JSON) | `passives[].id`, `inventory_slots[]`, for comparing against a guide |

PoB overwrites the dump on every call, the character-list call included. So `exile char` checks that the file holds a character, then copies it into `~/.cache/exile-kit/<league>/<account>/character-<name>.json` right away.

## Commands

```
exile char                    # find the newest PoB dump, save it, show gear + life/res/DPS
exile char -v                 # every mod on every equipped item
exile tree -guide "Act 5"     # passives the guide takes that you don't, and the reverse
exile compare                 # each equipped slot vs the best stash item for it
```

## Rules

- Never use PoB's `client_id` in exile-kit. One registered product per app is GGG's rule, and borrowing it could get PoB's access revoked for everyone.
- No POESESSID cookies or undocumented character endpoints.
- If GGG reopens app registration, add a native `exile login` as a public client with PKCE and a `127.0.0.1` redirect.

## Open questions

- Where does `poe_api_response.json` land on each OS (the PoB install folder, or the working directory it was launched from)? On Linux, PoB runs under Wine or Bottles.
- The dump looks like a debug leftover and could disappear in a PoB update. Fallback: the build XML alone.
- Do the official API's items include mod tiers like the trade fetch does?
- How do PoB's tree data hashes map to the string ids in `.build` files?
