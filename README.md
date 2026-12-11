<p align="center">
  <img src="assets/logo.png" alt="SpeakType Logo" width="110" />
</p>

# SpeakType

**Cross-Platform Floating Voice Typing, Voice-to-Code, and Desktop Voice Assistant**

- **Created:** March 18, 2022
- **Platforms:** Windows, macOS, Linux
- **License:** MIT

SpeakType is a fast, lightweight floating voice bar and code generator that lets you type anywhere on your computer by speaking, translate regional languages and accents into clean English text, and turn short spoken objectives into complete, ready-to-run source code across HTML, CSS, JavaScript, TypeScript, Python, Go, Rust, Java, C++, SQL, and Shell.

## Highlights
- **Floating Always-On-Top Bar**: Stays pinned above Notepad, VS Code, Chrome, Word, and terminals just like built-in Windows Voice Typing (`Win+H`), with one-click expand to full Code Studio.
- **Instant Live Typing**: Words appear in the live input bar as you speak and stream directly into your active window via native OS keystrokes (`SendInput` on Windows, AppleScript on macOS, `xdotool`/`wtype` on Linux).
- **Global Hotkey**: Press `Ctrl + Alt + V` anywhere on Windows to toggle the microphone.
- **Dual Speech Engines**:
  - **Neural Multi-Accent Engine**: Supports Indian (`en-IN`), US (`en-US`), Pakistani (`en-PK`), UK (`en-GB`), Australian (`en-AU`), Nigerian (`en-NG`), Philippine (`en-PH`), plus Hindi, Urdu, Punjabi, Bengali, Tamil, Telugu, Marathi, Gujarati, Arabic, Spanish, French, German, Chinese, Japanese, Russian, and Portuguese.
  - **Windows Offline Speech Backup**: Built-in `System.Speech` native recognition fallback for offline Windows dictation.
- **Smart Voice-to-Code**: Select your coding language (or `Auto-Detect`), speak your main objective, and SpeakType generates complete syntax, imports, tags, validation, and structure automatically.
- **Voice Assistant Actions**: Launch apps (`open notepad`, `open vs code`, `open calculator`), search Google/YouTube, control volume, take screenshots, and trigger editor shortcuts (`undo`, `save file`, `select all`, `delete word`, `delete line`).

## Quick Start

### Windows
Double-click `SpeakType.exe` or run:
```powershell
.\SpeakType.exe
```

### Build From Source (Windows, macOS, Linux)
```bash
go build -o SpeakType.exe .
GOOS=darwin GOARCH=arm64 go build -o dist/speaktype-macos-arm64 .
GOOS=linux GOARCH=amd64 go build -o dist/speaktype-linux-amd64 .
```
