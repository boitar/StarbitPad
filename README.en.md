# PetitPad

[简体中文](README.md) · **English** · [日本語](README.ja.md)

An open-source Windows controller mapper and quick-menu overlay for ***Petit Planet*** — no virtual drivers, no process injection, just a clean console-like gamepad experience on PC.

| Xbox | PlayStation DualSense | Nintendo Switch 2 Pro | Nintendo Switch Pro |
| :---: | :---: | :---: | :---: |
| ![Xbox](assets/controllers/xbox-pixel.png) | ![PS5 DualSense](assets/controllers/ps5-pixel.png) | ![Switch 2 Pro](assets/controllers/switch2-pixel.png) | ![Switch Pro](assets/controllers/switch1-pixel.png) |

---

## Why PetitPad

*Petit Planet* on Windows does not yet offer native controller support, and because the game launches elevated (Administrator), standard desktop mappers such as non-elevated Steam Input often fail silently to reach the game window.

PetitPad brings full controller support, natural camera tuning, automatic menu cursor handling, an in-game HUD, and a centered quick-menu overlay together in one lightweight portable Windows app — ready to play with whichever controller you already own.

---

## Highlights

- **Plug-and-Play Multi-Controller Support**
  Works out of the box with **Xbox / XInput**, **PlayStation DualSense / DualShock**, **Nintendo Switch Pro / Joy-Con**, and **Nintendo Switch 2 Pro / Joy-Con 2** (USB-C direct input plus experimental Windows 11 Bluetooth LE direct connect). Button glyphs automatically adapt to your controller — no ViGEmBus or Zadig driver swaps required.
- **Hold `RB` Quick-Menu Overlay (Two Switchable Styles)**
  Naturally mirrors the game's built-in `LB` Tool Wheel: tap `RB` for Emotes, or hold `RB` to open a non-activating transparent overlay right over the game:
  - **8-Sector Radial Wheel**: Flick the right stick and release to open Events, Starlight Call, Star Cove, Bag, Planet Building, Lomi's Footprints, Camera, or Return Home — plus a compact quick-action dock underneath.
  - **Direct Button Pad**: Zero stick aiming. Hold `RB` and press a D-Pad or face button directly for instant access.
- **Resolution-Independent Screen-Point Actions ("Return Home")**
  For mouse-only UI buttons that have no keyboard shortcut (such as "Return Home" when visiting a neighbor's planet), calibrate the button position once in the Overlay tab. PetitPad stores its normalized window ratio (working across 1080p, 1440p, 4K, and windowed mode) and clicks it cleanly on demand.
- **Smart Cursor Detection Without Breaking the Tool Wheel**
  Automatically switches the right stick to a separately tuned cursor speed whenever an in-game cursor appears, and snaps straight back to camera control when menus close. Holding `LB` for the Tool Wheel stays exempt so quick stick-flick tool selection keeps working smoothly, and tapping `R3` toggles cursor mode anytime.
- **Cozy 8-Bit Starlight Pixel UI & Chiptune Audio**
  Each supported controller features bespoke 8-bit starlight pixel art paired with crisp tactile pixel controls and stepped `1–10` speed meters. Synthesized soft 8-bit chimes provide instant feedback when controllers connect/disconnect, when mapping is toggled on/off (even while minimized to tray), or when saving bindings — with a one-click mute toggle in the top bar.
- **Console-Simple Tuning & Semantic In-Game HUD**
  No confusing math curves — just `Classic / Linear / Smooth` camera feel and `1–10` camera & cursor speed sliders, alongside visual point-and-click remapping. The translucent corner HUD shows pure controller glyphs paired with game actions (never raw PC keys) and toggles anytime via `F9` or `View + LB`.
- **Safe, Restrained & Portable**
  - Never reads or writes game memory
  - Never injects DLLs, modifies game files, or installs kernel drivers
  - Active only while *Petit Planet* is the foreground window; automatically releases all inputs when switching away

---

## Default Controls

Every button and quick-menu slot can be remapped visually inside PetitPad. On-screen prompts automatically display Xbox, PlayStation, or Switch glyphs to match your controller.

| Controller Input (Xbox Layout) | In-Game Action | Notes |
| :--- | :--- | :--- |
| Left Stick | Move | Maps to `W / A / S / D` |
| Right Stick | Camera / Menu Cursor | Auto-switches when cursor is visible |
| `A` | Vault / Confirm | Acts as Left Click in cursor mode |
| `B` | Back / Close | Maps to `Esc` |
| `X` | Interact / Pick Up | Maps to `F` |
| `Y` | Bag | Maps to `E` |
| `RT` | Use Held Tool / Click | Left Mouse Button |
| `LT` | Sprint / Toggle Sprint | Right Mouse Button |
| `LB` | Tool Wheel | Hold to open, flick stick & release |
| `RB` (Tap) | Emotes | Maps to `Q` |
| `RB` (Hold) | Quick-Menu Overlay | Radial Wheel or Direct Button Pad |
| `L3` | Slow Walk | Maps to `LeftCtrl` |
| `R3` (Tap) | Toggle Cursor Mode | Manually show/hide pointer |
| D-Pad | Pocket Meal / Map / Notes / Camera | Maps to `Z / M / J / C` |
| `View + LB` / `F9` | Toggle Corner HUD | Show or hide on-screen hint bar |

---

## Quick Start

1. Download the latest portable archive from [Releases](https://github.com/boitar/PetitPad/releases) and extract it anywhere.
2. Connect your controller (wired or Bluetooth), launch the app, and accept the Windows elevation prompt (required only so standard input reaches the elevated game window).
3. Switch back into *Petit Planet* and play. To enable one-press "Return Home" in the Quick Menu, visit a neighbor's planet once, open the **Overlay** tab, click **Calibrate Position**, and hover your mouse over the Return Home button during the 4-second countdown.

---

## Build from Source

Requirements: Windows 10 / 11 (x64), Go 1.24+, Bun (or Node.js), and WebView2 Runtime (pre-installed on Windows 11).

```powershell
# 1. Build frontend assets
cd frontend
bun install
bun run build
cd ..

# 2. Build zero-CGO Windows binary
$env:CGO_ENABLED = "0"
go build -ldflags="-H windowsgui -s -w" -o dist\PetitPad.exe .
```

Place the matching x64 `SDL3.dll` alongside the compiled executable.

---

## Safety & Disclaimer

- PetitPad relies strictly on standard Windows input APIs (`SendInput`) and non-activating transparent top-most windows. It does not read or modify game memory, inject DLLs, or alter game files.
- PetitPad is an independent, fan-made open-source project and is not affiliated with or endorsed by HoYoverse or *Petit Planet*.

---

## License

Released under the [MIT License](LICENSE).
