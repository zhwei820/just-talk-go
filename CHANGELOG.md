# Changelog

All notable project changes are tracked here.

## Unreleased

- Added `[ccds]` (on by default, port 8888), ported from `cc-ds.py`: a local DeepSeek / OpenAI compatible API (`/chat/completions`, `/responses`, `/models`) plus the Anthropic Messages API (`/v1/messages`, streaming, `x-api-key` auth; text and thinking only, requested tools are ignored) backed by `claude -p`, plus the `/vault` endpoint for the browser extension's encrypted password vault. Set `host = "0.0.0.0"` (with an `api_key`) to serve it on the LAN; requests from the same machine skip the key, except from browser pages; `/vault` stays local-only. With `0.0.0.0` the LAN URLs are shown in the TUI status area and the log (`ccds LAN access`).
- Added `[presence]` (macOS, off by default): between `start` and `end` on weekdays Just Talk keeps the system from going idle so Slack and similar apps keep showing you as active.
- Added region screenshot: press `Ctrl+Cmd+A` (configurable under `[screenshot]`), select an area with the mouse, and the image is copied to the clipboard. On macOS the screen is frozen at the moment the hotkey is pressed, so the selection is cut from that still image.
- Added rectangle annotation to the macOS screenshot flow: after selecting an area the screen stays frozen and the annotation window is placed back onto that region, so rectangles are drawn where they appear on screen. Dragging draws red rectangles (5 px wide, several allowed), `Cmd+Z` or Backspace undoes the last one, `Enter` or double click copies, and `Esc` or right click cancels. The rectangles are burned into the image before it is written to the clipboard.
- Added local offline ASR (`provider = "sherpa"`) using sherpa-onnx with a SenseVoice model: free, no network, punctuation included; recognition runs once after the hotkey is released. A missing model is downloaded automatically (Hugging Face, falling back to hf-mirror.com).
- `--doctor` on macOS now checks the ASR configuration (missing keys, or a missing local model for `sherpa`), as on Linux.
- Added Alibaba Cloud (`provider = "aliyun"`) streaming ASR provider.
- When Azure Speech closes the connection (for example `Quota exceeded`), the reason is now shown as an ASR error instead of the recording ending silently with no output.
- Switched the default ASR engine to Microsoft Azure Speech (`provider = "azure"`, `azure_key`, `azure_region`); Volcengine remains available via `provider = "volcengine"`.
- Restricted voice hotkeys to non-text global shortcut keys, rejecting letters, digits, punctuation, Space, and similar text-producing keys.
- Avoid duplicate auto-submit on KDE Plasma by using uinput directly and not writing the Wayland primary selection there.
- TUI is now the default startup mode.
- Added persistent usage statistics for total sessions, recognized characters, average speed, and recent speed.
- Added configurable ASR hotwords.
- Added TUI help toggle with `h`.
- Improved Wayland clipboard and auto-submit behavior with `wl-copy` and `wtype`.
- Added Linux recording status overlay for X11 and Wayland.
- Added macOS support for global hotkeys, native recording, clipboard, auto-submit, recording status overlay, and environment checks.
- Removed non-cgo macOS fallback builds; Just Talk now requires cgo for native platform integration.
- Replaced the old Claude-specific agent guide with `AGENTS.md` and clarified build documentation.
- Improved toggle and hold hotkey behavior for fast repeated key presses.
- Show ASR connection and final-result timeout errors in the status UI/overlay instead of immediately falling back to idle.
- Added transient `Esc` cancel and `R` retry hotkeys while recording or showing retryable errors.
- Improved X11 overlay placement on multi-monitor setups and switched X11 rendering to an ARGB window for smoother rounded corners.
- Fixed a Wayland overlay shutdown race that could crash while closing the app, and surfaced Linux `arecord` microphone/device failures in the UI.
- Made `Esc` cancel active overlay states, including the final ASR wait state, and suppress output from canceled pending sessions.
- Improved Wayland overlay rounded-corner antialiasing, especially on KDE Plasma.
- Added `just-talk --install` and `make install` to install the binary into `~/.local/bin`.

## 2026-05-30

- Initial Linux-focused development snapshot.
- Supported Linux Wayland hotkeys via evdev.
- Supported Linux X11 hotkeys via native X11 grabs.
- Added Doubao streaming ASR integration.
- Added TUI configuration interface.
- Added automatic clipboard copy and auto-submit.
