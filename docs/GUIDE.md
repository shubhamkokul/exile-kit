# exile-kit guide

This guide is for players, not programmers. If you've never opened a terminal before, that's fine: you'll type about five commands in total.

**What exile-kit does:** it reads the items in your public stash tabs, sorts them by slot (weapon, helmet, body armour, gloves, boots, belt, amulet, rings, currency, and so on), adds a price where one is known, and saves everything on your computer. After that, you can ask questions like "which of my rings has the most fire resistance?" without opening the game or the trade site.

**What it doesn't do:** it can't see your inventory, your equipped gear, or private tabs. It never asks for your password and never touches the game.

---

## 1. Before you start

### Make your stash tabs public

exile-kit sees exactly what the trade site sees: items in **public** premium stash tabs, the tabs you'd list items for sale in. If a tab isn't public, exile-kit can't see it.

You don't have to put a price on everything. An item in a public tab with no price still shows up.

### Find your account name

Log in at [pathofexile.com](https://www.pathofexile.com) and open **My Account**. Your account name is the one with a `#` and four digits, like `Exile#1234`. You need the whole thing, including the `#1234`. Your character name won't work.

---

## 2. Install

Download the file for your computer from the [Releases page](https://github.com/shubhamkokul/exile-kit/releases/latest):

| Your computer | File to download |
|---|---|
| Windows | `exile-kit-windows-x64.zip` |
| Mac with an M1, M2, M3 or M4 chip | `exile-kit-mac-apple-silicon.tar.gz` |
| Older Intel Mac | `exile-kit-mac-intel.tar.gz` |
| Linux | `exile-kit-linux-x64.tar.gz` |

Not sure which Mac you have? Apple menu → About This Mac. "Chip: Apple M…" means Apple Silicon. "Processor: Intel…" means Intel.

### Windows

1. Right-click the zip and choose **Extract All**. Put the folder somewhere easy, like `C:\exile-kit`.
2. Open the folder, click the address bar at the top, type `powershell` and press Enter. A blue or black window opens, already inside the folder.
3. Type `.\exile version` and press Enter. You should see `exile-kit v0.1.0`.

If Windows says "Windows protected your PC", click **More info** and then **Run anyway**. This happens because the program isn't signed with a paid certificate.

In the rest of this guide, type `.\exile` wherever it says `exile`.

### Mac

1. Double-click the download to unpack it. Move the folder somewhere easy, like your home folder.
2. Open **Terminal** (press Cmd+Space, type "Terminal", press Enter).
3. Type `cd ` (with a space after it), drag the unpacked folder into the Terminal window, and press Enter.
4. Run these two lines. The first tells macOS you trust this download (if it says "No such xattr", that's fine), the second checks that it works:
   ```
   xattr -d com.apple.quarantine exile
   ./exile version
   ```

In the rest of this guide, type `./exile` wherever it says `exile`.

### Linux

```
tar -xzf exile-kit-linux-x64.tar.gz
cd exile-kit-linux-x64
./exile version
```

To run it from anywhere, copy it into your path: `cp exile ~/.local/bin/`.

### If you have Go installed

```
go install github.com/shubhamkokul/exile-kit/cmd/exile@latest
```

---

## 3. First run

**Step 1: find your league's exact name.**

```
exile leagues
```

Copy the name of the league you play, exactly as shown, for example `Standard` or a challenge league name.

**Step 2: save your account and league,** so you don't have to type them again. Use double quotes, and your own names:

```
exile config -account "Exile#1234" -league "Standard"
```

**Step 3: download your stash.**

```
exile pull
```

This takes a few minutes, sometimes longer. The trade site only allows a few requests per minute, so exile-kit goes slowly on purpose. **While it runs, don't browse the trade site or the in-game market**: they share the same limit, and you'll slow the pull down.

When it finishes, it shows a summary of your stash. Everything is now saved on your computer. Every command below works instantly and offline until you pull again.

---

## 4. Everyday use

### See everything, sorted by slot

```
exile stash
```

### Look at one slot

```
exile stash -slot ring
exile stash -slot helmet
exile stash -slot currency
```

Slot names you can use: `weapon`, `offhand`, `helmet` (or `head`), `body` (or `chest`), `gloves` (or `hands`), `boots` (or `legs`, `feet`), `belt`, `amulet`, `ring`, `jewel`, `charm`, `flask`, `gem`, `currency`, `maps`.

### Sort to find what you need

Add `-sort` to put the best items first:

| You want | Type |
|---|---|
| The helmet with the most life | `exile stash -slot helmet -sort life` |
| The ring with the most resistance | `exile stash -slot ring -sort res` |
| Your most valuable currency | `exile stash -slot currency -sort value` |
| The highest item level bases, for crafting | `exile stash -slot gloves -sort ilvl` |

Example:

```
$ exile stash -slot helmet -sort life
== HELMET (16)
ITEM               BASE                RARITY  ILVL  LIFE  RES F/C/L  PRICE  TAB
Cataclysm Shelter  Sentinel Greathelm  Rare    54    135              -      Head
Miracle Star       Velvet Cap          Rare    55    132   0/0/30     -      Head
Brimstone Halo     Hunter Hood         Rare    41    19    0/0/20     -      Head
```

How to read it:

- **LIFE** is the total "+ to maximum Life" on the item.
- **RES F/C/L** is fire / cold / lightning resistance. `0/0/30` means 30% lightning resistance only.
- **PRICE** is your listed price if you listed the item. A `~` in front (like `~5 ex`) means it's an estimate from poe.ninja. A `-` means no price is known. Rares never get an estimate, because every rare rolls differently.
- **TAB** is the stash tab the item is in.

### Is this item any good?

```
exile show "miracle star"
```

You only need part of the name. It lists every mod on the item with its **tier**:

```
== Rapture Turn (Topaz Ring)
   implicit  +26% to Lightning Resistance  (20-30)
   P3        24% increased Fire Damage  (24-28)
   S7        +15% to Cold Resistance  (11-15)
   S4        +28% to Lightning Resistance  (26-30)
```

- `P` means prefix and `S` means suffix. An item can have up to three of each.
- **A lower number is better.** P1 is the best possible version of that mod. S7 is a weak one.
- The numbers in brackets are the possible range. `+28%` out of `(26-30)` is a good roll.

### What's my currency worth?

```
exile summary
exile prices -search divine
```

`summary` shows how many items you have per slot and what the priced ones are worth. `prices` looks up current poe.ninja prices for anything you name.

### What sold since last time?

Pull again later, then:

```
exile diff
```

It lists what's new in your tabs and what's gone (sold, moved to a private tab, or taken out).

### Use it in a spreadsheet

```
exile stash -json > my-stash.json
```

This writes everything to a file that other tools can read.

---

## 5. Problems

**"No items" or far fewer items than expected.**
Check that your tabs are public, that the account name includes the `#1234`, and that the league name matches `exile leagues` exactly. Run `exile config` with no options to see what's saved.

**The pull stops for several minutes, or mentions "429".**
That's the trade site asking exile-kit to slow down. It waits and continues by itself. If it happens a lot, close the trade site and the in-game market while pulling.

**"command not found" or "not recognized".**
You're not in the folder that holds `exile`. Go back to the install step for your system and open the terminal inside that folder. On Windows, remember the `.\` in front: `.\exile`.

**Prices look old.**
Prices refresh by themselves once an hour. To force it: `exile prices -refresh`.

**Where's my data?** In your user folders: `%AppData%` and `%LocalAppData%` on Windows, `~/Library` on Mac, `~/.config` and `~/.cache` on Linux, each in an `exile-kit` folder. Nothing is uploaded anywhere.

---

## 6. Is this allowed?

exile-kit uses the same search the trade website uses, slowly and politely. That search isn't part of Grinding Gear Games' official developer API, so they could block it at any time. It never reads game files, never touches the game client, and never asks for your password. The [README](../README.md#please-read-gggs-api-rules) has the details.

Found a bug or have an idea? [Open an issue](https://github.com/shubhamkokul/exile-kit/issues).
