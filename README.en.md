# <img src="assets/icons/starbitpad-256.png" width="40" height="40" align="absmiddle" alt="StarbitPad" /> StarbitPad

[简体中文](README.md) · **English** · [日本語](README.ja.md)

An open-source Windows controller mapper, quick-menu overlay, and console-style menu navigation companion for ***Petit Planet*** — no virtual drivers, no process injection, just a clean console-like gamepad experience on PC.

| Xbox | PlayStation DualSense | Nintendo Switch 2 Pro | Nintendo Switch Pro |
| :---: | :---: | :---: | :---: |
| ![Xbox](assets/controllers/xbox-pixel.png) | ![PS5 DualSense](assets/controllers/ps5-pixel.png) | ![Switch 2 Pro](assets/controllers/switch2-pixel.png) | ![Switch Pro](assets/controllers/switch1-pixel.png) |

---

## Why StarbitPad

*Petit Planet* on Windows does not yet offer native controller support, and because the game launches elevated (Administrator), standard desktop mappers such as non-elevated Steam Input often fail silently to reach the game window.

StarbitPad brings full controller support, natural camera tuning, automatic menu cursor handling, native console-style navigation across eight in-game screens, floating backpack item-action key badges, an in-game HUD, and a quick-menu overlay together in one lightweight portable Windows app — ready to play with whichever controller you already own.

---

## Highlights

- **Plug-and-Play Multi-Controller Support**
  Works out of the box with **Xbox / XInput**, **PlayStation DualSense / DualShock**, **Nintendo Switch Pro / Joy-Con**, and **Nintendo Switch 2 Pro / Joy-Con 2** (USB-C direct input plus experimental Windows 11 Bluetooth LE direct connect). UI and on-screen button glyphs automatically adapt to your controller — no ViGEmBus or Zadig driver swaps required.
- **Hold `RB` Quick-Menu Overlay (Direct Pad Default · Adjustable Opacity)**
  Naturally mirrors the game's built-in `LB` Tool Wheel: tap `RB` for Emotes, or hold `RB` to open a non-activating transparent overlay right over the game, with its own dedicated opacity slider (defaults to a clean, unobtrusive `76%`):
  - **Direct Button Pad (Default)**: Zero stick aiming — hold `RB` and press a D-Pad or face button directly to jump straight into Events, Starlight Call, Star Cove, Bag, Planet Building, Lomi's Footprints, Camera, or Return Home.
  - **8-Sector Radial Wheel (Optional)**: Flick the right stick and release, paired with a compact shortcut dock underneath. Switch styles anytime in the Overlay tab.
- **Native Console-Style Menu Navigation (8 Calibrated Screens + Fast Single-DIB Sampling)**
  Zero extra dependencies, built-in resolution-aware anchors for **Bag, Emotes, Starlight Call, Phone, Events, Shop, Lomi's Footprints, and Settings**, plus a manual `View`-triggered **Top-Right HUD Bar** (scales cleanly across 1080p / 1440p / 4K and windowed mode, with optional external `ui-nav.json` override):
  - **Bidirectional Tab Wrapping**: Switch tabs effortlessly with `LB / RB` across Bag's 6 vertical categories, Lomi's Footprints (Permanent / Daily), Shop, Events, Starlight Call, and Settings;
  - **Snappy Grid Stepping**: D-Pad jumps cleanly across the 4×8 Bag grid, 4×5 Emotes grid, Phone apps & dock, Event cards, Footprints categories, and Starlight Call banners with single-shot DIB sampling and cross-direction caching;
  - **Silky Sub-Detent Left-Stick Scrolling**: Smooth fractional wheel increments with a progressive analog curve across every menu, while the Right Stick always stays free for full 2D cursor control.
- **Floating On-Screen Action Badges for Backpack Item Popups**
  Click any item in your Bag and StarbitPad detects the 1–3 action buttons that appear on the left (e.g., Eat / Use, Place Decor, Hold) and displays crisp, click-through 8-bit pixel button badges right beside each button — automatically styled for Xbox (`X / Y / LT`), PlayStation (`□ / △ / L2`), or Switch (`Y / X / ZL`). Press the shown key directly with zero memorization; badges vanish the instant the popup closes, with zero background capture outside the Bag.
- **Out-of-the-Box "Return Home" Screen-Point Action**
  Pre-calibrated for the mouse-only "Return Home" button when visiting neighbors' planets, with a one-click 4-second recalibration option anytime in the Overlay tab.
- **Smart Cursor Detection Without Breaking the Tool Wheel**
  Automatically switches the right stick to a separately tuned cursor speed whenever an in-game cursor appears, and snaps straight back to camera control when menus close. Holding `LB` for the Tool Wheel stays exempt so quick stick-flick tool selection keeps working smoothly, and tapping `R3` toggles cursor mode anytime.
- **Cozy 8-Bit Starlight Pixel UI, Bespoke Pixel App Icon & Chiptune Audio**
  Includes an original handcrafted multi-size 8-bit "Starbit D-Pad" app icon (unified across the EXE, taskbar, window titlebar, system tray, and UI favicon), four bespoke 8-bit controller sprites, dual dark/light pixel themes, tactile 2px pixel controls, and stepped `1–10` speed meters. Synthesized soft 8-bit chimes provide instant feedback when controllers connect/disconnect, when mapping toggles on/off (even while minimized to tray), or when saving bindings — with one-click mute in the top bar.
- **Console-Simple Tuning & Semantic In-Game HUD**
  No confusing math curves — just `Classic / Linear / Smooth` camera feel and `1–10` camera & cursor speed sliders, alongside visual point-and-click remapping. The translucent corner HUD shows pure controller glyphs paired with game actions (never raw PC keys) and toggles anytime via `F9` or `View + LB`.
- **Safe, Restrained & Portable**
  - Never reads or writes game memory
  - Never injects DLLs, modifies game files, or installs kernel drivers
  - Active only while *Petit Planet* is the foreground window; automatically releases all inputs when switching away

---

## Default Controls

Every button and quick-menu slot can be remapped visually inside StarbitPad. On-screen prompts and popup badges automatically display Xbox, PlayStation, or Switch glyphs to match your controller.

| Controller Input (Xbox Layout) | In-Game Action | Notes |
| :--- | :--- | :--- |
| Left Stick | Move / Smooth Menu Scroll | `W / A / S / D` in world; silky sub-detent wheel in menus |
| Right Stick | Camera / Menu Cursor | Auto-switches to free 2D cursor when pointer is visible |
| `A` | Vault / Confirm | Acts as Left Click in cursor mode |
| `B` | Back / Close | Maps to `Esc` |
| `X` | Interact / Popup Action 1 | `F` in world; triggers 1st Bag item action when popup is open |
| `Y` | Bag / Popup Action 2 | `E` in world; triggers 2nd Bag item action when popup is open |
| `RT` | Use Held Tool / Click | Left Mouse Button |
| `LT` | Sprint / Popup Action 3 | Right Mouse Button in world; triggers 3rd Bag item action when open |
| `LB` | Tool Wheel / Prev Tab | Hold in world for Tool Wheel; previous category/tab in menus |
| `RB` (Tap) | Emotes / Next Tab | `Q` in world; next category/tab in menus |
| `RB` (Hold) | Quick-Menu Overlay | Direct Button Pad by default (switchable to Radial Wheel, adjustable opacity) |
| `L3` | Toggle Slow Walk | Sends clean `LeftCtrl` tap |
| `R3` (Tap) | Toggle Cursor Mode | Manually show/hide pointer |
| D-Pad | Pocket Meal / Map / Notes / Camera | `Z / M / J / C` in world; grid snap navigation across 8 menus |
| `View + LB` / `F9` | Toggle Corner HUD | Show or hide on-screen hint bar |

---

## Quick Start

1. Download the latest portable archive from [Releases](https://github.com/boitar/StarbitPad/releases) and extract it anywhere.
2. Connect your controller (wired or Bluetooth), launch `StarbitPad.exe`, and accept the Windows elevation prompt (required only so standard input reaches the elevated game window).
3. Switch back into *Petit Planet* and play. "Return Home" in the Quick Menu works out of the box, and you can recalibrate it anytime in 4 seconds from the **Overlay** tab if needed.

---

## Build from Source

Requirements: Windows 10 / 11 (x64), Go 1.24+, Bun (or Node.js), and WebView2 Runtime (pre-installed on Windows 11).

```powershell
# Recommended: builds frontend, embeds pixel icon PE resources, and packages portable ZIP
.\scripts\build-win11.ps1
```

Or build manually in two steps:

```powershell
# 1. Build frontend assets
bun install
bun run build

# 2. Build zero-CGO Windows binary
$env:CGO_ENABLED = "0"
go build -ldflags="-H windowsgui -s -w" -o dist\StarbitPad.exe .
```

Place the matching x64 `SDL3.dll` alongside the compiled executable.

---

## Safety & Disclaimer

- StarbitPad relies strictly on standard Windows input APIs (`SendInput`), non-activating transparent top-most windows, and lightweight read-only screen anchor sampling. It does not read or modify game memory, inject DLLs, or alter game files.
- StarbitPad is an independent, fan-made open-source project and is not affiliated with or endorsed by HoYoverse or *Petit Planet*.

---

## License

Released under the [MIT License](LICENSE).
