<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/logo-dark.png">
    <img src="docs/images/logo-light.png" width="120" alt="MuDo logo: an M with a bell">
  </picture>
</p>

# MuDo

[![CI](https://github.com/mvn-bachhuynh-dn/mudo/actions/workflows/ci.yml/badge.svg)](https://github.com/mvn-bachhuynh-dn/mudo/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/mvn-bachhuynh-dn/mudo?sort=semver)](https://github.com/mvn-bachhuynh-dn/mudo/releases/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**Know which of your Claude Code and Kiro sessions need you.**

MuDo is a small always-on-top widget for macOS. Run a few coding agents in parallel, switch to something else, and MuDo shows each session as `running`, `waiting` (for a permission prompt), `done` or `idle`. A session that finished and is left unseen blinks until you look at it. Click it and MuDo brings its terminal tab, editor window or code-server tab to the front.

<p align="center"><img src="docs/images/session-list.png" width="315" alt="MuDo widget expanded: a done claude session, a running kiro session and a running claude session, each with its project, server and last prompt"></p>

- Works on the Mac alone. Agents running on remote Linux servers (over SSH, tmux or code-server) can be added later.
- No cloud, no account, no telemetry: agent hooks report to a small local daemon, `mudod`, and the app reads it.
- Claude Code and Kiro CLI, in iTerm2, Terminal.app, Ghostty, VS Code / Cursor / Windsurf / Kiro IDE, and tmux.
- Optional [claude-swap](https://pypi.org/project/claude-swap/) (`cswap`) integration: an **Accounts** tab shows each Claude account's 5 h and 7 d usage and switches the active account with a click, on this Mac and on your servers. See [Accounts tab](#accounts-tab-cswap).
- Optional iPhone app (build from source): sessions of all your servers and the cswap accounts, over Tailscale. See [iPhone app](#iphone-app).

## Quick start

On a Mac with Apple silicon and macOS 14 (Sonoma) or later:

```bash
brew install --cask mvn-bachhuynh-dn/tap/mudo
open -a MuDo
```

Then MuDo Settings → **Monitor this Mac**. Start `claude` or `kiro-cli chat` in any terminal: the session shows up in the widget. Upgrade with `brew upgrade --cask mudo`. MuDo checks GitHub once a day and shows a notice when a newer release is out; it never installs anything by itself (turn off with Settings → **Check for updates**).

<details>
<summary>Without Homebrew</summary>

1. Download `MuDo-macos-arm64.zip` from the [latest release](https://github.com/mvn-bachhuynh-dn/mudo/releases/latest), unzip it and move `MuDo.app` to `/Applications`.
2. The app is not notarized by Apple, so macOS blocks the first launch. Allow it once, either in System Settings → Privacy & Security → **Open Anyway**, or with:

   ```bash
   xattr -dr com.apple.quarantine /Applications/MuDo.app
   ```

</details>

The release app is signed ad hoc, so macOS asks again for Keychain access after each update. Building from source with a stable signing identity avoids that: see [Install: Mac app](#install-mac-app).

## Add a remote server

For agents running on a Linux server (amd64 or arm64), run this on the server as the user that runs the agents; no Go or Docker needed:

```bash
curl -fsSL https://raw.githubusercontent.com/mvn-bachhuynh-dn/mudo/main/install.sh | sh
# with a code-server URL, so clicks can focus its Chrome tab:
curl -fsSL https://raw.githubusercontent.com/mvn-bachhuynh-dn/mudo/main/install.sh | sh -s -- --code-server https://code.example.com
```

The script downloads `mudod` for the server's CPU from the latest release, checks it against `checksums.txt`, and runs `mudod install`, which prints a `mudo://add?…` link. Run it again to upgrade; `MUDO_VERSION=0.2.0` pins a version.

1. Make the API reachable from the Mac: [Install: server](#install-server), steps 3 and 4.
2. Open the `mudo://add?…` link on the Mac (`open 'mudo://add?…'`), or paste it in Settings → Servers. Use **Test** to check the connection.

Prebuilt binaries are attached to every [release](https://github.com/mvn-bachhuynh-dn/mudo/releases); what changed is in [CHANGELOG.md](CHANGELOG.md).

## How it works

![MuDo architecture: agents on each Linux server and on the Mac report to mudod through hooks; MuDo.app on the Mac reads one SSE stream per mudod](docs/images/architecture.svg)

Each agent session runs hooks that report to `mudod` on the same machine. On a server, `mudod` is a systemd user service; on the Mac it runs as a LaunchAgent on `127.0.0.1:7879` when **Monitor this Mac** is on, and MuDo.app adds it as one more server named `This Mac`. The app reads one event stream per `mudod`.

- `server/`: `mudod`, a single static Go binary (linux/amd64, linux/arm64 and darwin/arm64): agent hooks, daemon, installer.
- `app/`: `MuDo.app`, a SwiftUI macOS app with no third-party dependencies.
- Design specs: [docs/superpowers/specs/2026-10-14-mudo-design.md](docs/superpowers/specs/2026-10-14-mudo-design.md), [local Mac and SSH sessions](docs/superpowers/specs/2026-10-17-mudo-local-ssh-design.md).

## Install with an AI agent

Paste this prompt into Claude Code, Kiro or another coding agent running **on the Mac** (for remote servers it needs SSH access to each one). Replace the placeholders on the first lines first.

````text
Install MuDo (https://github.com/mvn-bachhuynh-dn/mudo) for me: a macOS widget that shows
my Claude Code / Kiro CLI sessions. Follow the repo's README.md ("Quick start",
"Add a remote server", "Install: server") and stop to ask me when something below
does not hold.

Monitor agents running on this Mac: <yes/no>
Remote servers to monitor (SSH destinations, one per line, or "none"): <user@server1>
code-server URL per server (optional): <https://code.example.com or none>

Steps:
1. Check this Mac: Apple silicon and macOS 14 (Sonoma) or later.
2. Install the app. With Homebrew: `brew install --cask mvn-bachhuynh-dn/tap/mudo`.
   Without it: download MuDo-macos-arm64.zip from the latest GitHub release
   (`gh release download -R mvn-bachhuynh-dn/mudo -p MuDo-macos-arm64.zip` or curl),
   unzip it, move MuDo.app to /Applications, and ask me before running
   `xattr -dr com.apple.quarantine /Applications/MuDo.app` (the app is not notarized).
   Then `open -a MuDo`.
3. If I want this Mac monitored, tell me to turn on MuDo Settings > This Mac >
   "Monitor this Mac" (you cannot click it for me).
4. For each remote server, run the install script over SSH:
   `ssh <server> 'curl -fsSL https://raw.githubusercontent.com/mvn-bachhuynh-dn/mudo/main/install.sh | sh -s -- [--code-server <url>]'`
   - If it fails with "Failed to connect to bus", or warns about lingering, show me the
     `sudo loginctl enable-linger` command from the output and wait for me to run it,
     then retry with `XDG_RUNTIME_DIR=/run/user/$(id -u) ~/.local/bin/mudod install`.
   - Keep the printed `mudo://add?...` link. It contains a secret token: do not paste it
     into chats, issues or commits.
   - Check that this Mac reaches the server's API:
     `curl -s -o /dev/null -w '%{http_code}' <daemon url from the link>/v1/health` gives 401.
     If not, read README "Install: server" step 4 (api_addr, firewall) and propose the
     change; ask me before editing the firewall or anything that needs sudo.
   - Add it: `open '<mudo://add link>'`. macOS asks Keychain access: tell me to click
     "Always Allow".
5. Verify: send a prompt in an agent session (on this Mac or a server) and check that it
   appears in the MuDo widget. Report what you installed, where, and anything left for me.
````

The agent only runs what the README describes; anything with `sudo`, the firewall, Gatekeeper or a macOS permission prompt is left for you.

## Requirements

**Server**

- Linux (amd64 or arm64) with a systemd user session (lingering enabled so the daemon survives logout).
- Claude Code and/or `kiro-cli`.
- Optional: code-server opened in Google Chrome, one window per project, so clicking a session can focus it.
- Optional: [claude-swap](https://pypi.org/project/claude-swap/) (`cswap`) for the daemon's user, to list and switch Claude accounts from the widget. `mudod` 0.13.0 or later; it looks in `~/.local/bin`, `/usr/local/bin` and `/opt/homebrew/bin` only.

**Mac**

- macOS 14 (Sonoma) or later. The widget uses Liquid Glass on macOS 26 and a blurred background on older versions.
- Xcode 26, only to build the app from source.
- Google Chrome (for focusing code-server tabs).
- Optional, for local and SSH sessions: iTerm2, Terminal.app, Ghostty 1.3+, or VS Code / Cursor / Windsurf / VSCodium / Kiro IDE; tmux.

**Network**: the Mac must reach the server on TCP 7879, over Tailscale or the LAN. Traffic is plain HTTP with a bearer token; use Tailscale or a trusted LAN.

## Install: server

The [install script](#add-a-remote-server) does steps 1 and 2 from a release. To build from source instead:

1. Build the binary (on any machine with Go, or with Docker: `make -C server docker-build`) and copy it to the server:

   ```bash
   cd server && make test build          # -> dist/mudod-linux-amd64
   scp dist/mudod-linux-amd64 myserver:/tmp/mudod
   ```

2. Run the installer on the server as the user that runs the agents:

   ```bash
   /tmp/mudod install --code-server https://code.example.com
   ```

   `--code-server` is optional; when given, the code-server URL is added to the printed link so the Mac app can focus Chrome tabs. `install`:

   - copies the binary to `~/.local/bin/mudod`
   - writes `~/.config/mudo/config.toml` (mode 600) with a random token and `api_addr` = `<tailscale ip -4>:7879` (`127.0.0.1:7879` with a warning if Tailscale is not available)
   - writes and starts the `mudod` systemd user service
   - merges hooks into `~/.claude/settings.json` (backup: `settings.json.mudo-bak-*`; existing hooks are kept)
   - writes `~/.kiro/hooks/mudo.json`
   - prints a `mudo://add?name=…&url=…&token=…[&code_server=…]` link for the Mac

   It is idempotent: running it again (e.g. with a newer binary) upgrades the binary and keeps the token and config.

3. If it warns that lingering is off, run the printed command so the daemon survives logout:

   ```bash
   sudo loginctl enable-linger "$USER"
   ```

   If `install` fails with `Failed to connect to bus`, the shell has no systemd user manager (common when the terminal comes from code-server running as a system service). Enable lingering as above, then:

   ```bash
   XDG_RUNTIME_DIR=/run/user/$(id -u) ~/.local/bin/mudod install
   ```

4. Make the API reachable from the Mac.
   - Listen address: `api_addr` in `~/.config/mudo/config.toml`. To listen on all interfaces (Tailscale IPv4 and IPv6, LAN), set `api_addr = "[::]:7879"` and restart: `systemctl --user restart mudod`. With a wildcard address, `mudod install` prints the link with the Tailscale IPv6 address (then IPv4, then the first LAN address).
   - Firewall, e.g. with ufw:

     ```bash
     sudo ufw allow in on tailscale0 to any port 7879 proto tcp
     sudo ufw allow in on <lan-nic> to any port 7879 proto tcp   # only if the Mac uses the LAN
     ```

5. Agents:
   - Claude Code reloads hooks on the fly; already-running sessions are picked up without a restart.
   - Kiro hooks fire only in the interactive `kiro-cli chat` TUI, not with `--no-interactive`.

Check it: `systemctl --user status mudod`, then start `claude` and send a prompt; see [server/README.md](server/README.md) for a `curl` test of the stream.

## Install: Mac app

The app bundles the darwin `mudod` (for **Monitor this Mac**). The Mac has no Go toolchain, so build that binary first on the Linux side; it lands in `app/Resources/mudod` (gitignored) and `make app` fails with a clear message without it:

```bash
make -C server app-resource      # Linux: dist/mudod-darwin-arm64 -> app/Resources/mudod
```

Then on the Mac (or from Linux with `app/scripts/on-mac`, which syncs `app/` including `Resources/mudod`):

```bash
cd app
make test                        # unit tests
scripts/make-signing-identity    # one time: stable "MuDo Dev" signing identity
make install                     # build, copy to /Applications/MuDo.app, launch
```

`scripts/make-signing-identity` creates a self-signed code-signing identity in its own keychain, so every rebuild has the same signature and macOS keeps your Keychain and Automation grants. Without it the app is signed ad-hoc and prompts again after each rebuild.

Then:

1. Open the `mudo://add?...` link printed by `mudod install` on the Mac (e.g. `open 'mudo://add?...'`), or paste it in Settings → Servers → Add. If the link has no `code_server`, fill "code-server URL" for the server in Settings and click Save.
2. First run prompts:
   - Keychain access for `dev.steve.MuDo` (the server token): click **Always Allow**.
   - Automation of Google Chrome, on the first click on a session: click **Allow**.
3. Optional: Settings → **Launch at login**.
4. Optional: Settings → This Mac → **Monitor this Mac**, to also show agents running on the Mac (see below).

### Monitor this Mac

Turning the toggle on runs the bundled `MuDo.app/Contents/Resources/mudod install --link-only` and adds the server `This Mac` (`http://127.0.0.1:7879`). That install:

- copies the binary to `~/.local/bin/mudod` (hooks keep a stable path when MuDo.app moves)
- writes `~/.config/mudo/config.toml` with `api_addr = "127.0.0.1:7879"` (an existing config is kept; a non-loopback `api_addr` gives a warning)
- writes `~/Library/LaunchAgents/dev.mudo.mudod.plist` and starts it with `launchctl` (log: `~/Library/Logs/mudod.log`)
- merges the Claude Code and Kiro hooks, as on a server

Turning it off runs `mudod uninstall` (LaunchAgent and hooks removed) and removes `This Mac` only if that succeeds; errors are shown under the toggle with the command output. When MuDo.app is updated, it re-installs `~/.local/bin/mudod` on launch if the bundled binary differs.

### Permissions

Clicks on local and SSH sessions use AppleScript. macOS asks once per app:

- Automation: Google Chrome (code-server tabs), iTerm2, Terminal, Ghostty, System Events (editor windows).
- Accessibility (System Settings → Privacy & Security → Accessibility): needed to raise the right VS Code / Cursor / Windsurf / VSCodium / Kiro window. Without it the editor is only activated.

A denied permission is logged and the click falls back to activating the app.

## Usage

**The pill** (collapsed widget):

<img src="docs/images/pill.png" width="178" alt="Collapsed pill: 2 running, 1 waiting, 0 done">

- Chips with counts: blue = running, orange = waiting, green = done. A zero count is grey.
- The pill blinks when a session is done and unseen for longer than "Blink after N min" (default 5).
- Grey "offline" when every server is disconnected; "Add a server" when none is configured.
- Hover to expand the session list; it collapses shortly after the pointer leaves. Click the pill to pin it open (click again to unpin). Drag to move it; the position is remembered.
- The collapsed pill slides aside (down, or up near the bottom of the screen) when the pointer reaches it, so you can click what is under it; it comes back once the pointer leaves that spot. Reach it again within 500 ms (or later, by moving onto it on purpose) to open it there; turn this off or change the time with "Move aside when the pointer arrives" in Settings.
- With several displays, each display gets its own widget, kept on that display with its own remembered position; turn off "Show on all displays" in Settings for a single widget you can move between displays.

**A session row**: state icon, project (folder name), agent (`claude`/`kiro`), time in the current state (or `idle`), server name when several servers are configured, `?` when its server is offline (data may be outdated), ⏸ on a blinking row (snooze), and a second line. The line under a session shows the agent's last reply when it is done, why it waits when it waits, and the prompt while it runs (Claude Code; Kiro shows the prompt); hover it to read it whole.

- Order: waiting, blinking, done, running, idle.
- Only the three most recent idle sessions show; click `+N idle` to list the rest (`Show fewer` folds them again), and idle sessions older than "Hide idle sessions after" in Settings (default 1 week, or Never) are hidden, not closed. A session whose process has exited (closed by you, or by an agent host's idle timeout) stays in this idle list until then; the daemon forgets it after `ended_ttl` in `~/.config/mudo/config.toml` (default `168h`, any Go duration).
- **Click a row**: marks a `done` session as seen (back to `idle`) and focuses where it runs (see [Click targets](#click-targets)). For code-server sessions, tab matching, first hit wins: the tab whose `?folder=` is the session folder, then the tab of the closest parent folder, then a tab whose title contains the project name. With no match MuDo opens a new Chrome window on `<code-server>/?folder=<cwd>`. Without a code-server URL for that server, it opens Settings.
- **Hover a blinking row**: counts as seen and snoozes it for "Snooze for N min" (default 10); ⏸ does the same.
- Below the rows, a line per server that is `offline`, `connecting…` or `token invalid`.

**Auto-acknowledge.** A `done` session is marked seen without a click when both hold: its place is the one in front (the active Chrome code-server tab, iTerm2 or Terminal.app tab, tmux pane, `ssh` tab, or VS Code-like editor window of that project), and you are at the Mac (input in the last minute, screen not locked). MuDo checks every 2 s, only while a `done` session is waiting, and never focuses anything. Ghostty and other apps are never auto-acknowledged. Turn it off with "Auto-acknowledge when already in view" in Settings.

### Accounts tab (cswap)

MuDo can show and switch the Claude accounts managed by [claude-swap](https://pypi.org/project/claude-swap/) (`cswap`). The expanded widget then gets a **Sessions | Accounts** switch; without `cswap` the widget looks as before.

- **One machine at a time.** `cswap` keeps its own account list on each machine, so the Mac and every server are separate sources. With more than one source, a picker at the top of the tab chooses between **This Mac** and each server name, and a line under it says which machine a click will switch on. They are never merged into one list.
- **What a row shows.** The active account (check mark), the 5 h and 7 d usage bars (green under 70 %, orange from 70 %, red from 90 %), model-scoped limits such as Fable, and the reset countdown. An account's alias is its title, else its email.
- **Switching.** Click an inactive account to run `cswap switch <number>` on that machine, then the list refreshes. A switch applies to new Claude Code sessions; running ones keep their account. An account that needs a new login is not clickable (log in with Claude Code, then run `cswap add`), and a reading older than the live one is dimmed.
- **Order.** By default the active account comes first. Then come accounts whose usage can be read, ordered by the weekly (7 d) limit that resets soonest, and for equal weekly resets by the 5 h reset (times are compared to the minute). Then accounts without usage (API keys), then those with unreadable usage, then those that need a new login. Ties keep the `cswap list` order. Turn off "Sort accounts: usable first" in Settings to see the exact `cswap list` order.
- **Refresh.** When the tab opens and every minute while it is shown. Long lists scroll.
- **Where `cswap` must be.** On the Mac: `~/.local/bin`, `/opt/homebrew/bin` or `/usr/local/bin` (the app has no login-shell `PATH`, so nothing else is searched). On a server: for the daemon's user, same folders, with `mudod` 0.13.0 or later; the daemon serves `GET /v1/cswap` and `POST /v1/cswap/switch/{number}` behind its token (see [server/README.md](server/README.md#cswap-claude-swap-accounts)). A server without `cswap`, or with an older `mudod`, is simply left out of the picker.
- **Which machine.** The collapsed bars and the tab use the same source: **This Mac** by default. Change it with the picker in the tab or **Account source** in Settings (shown when there is more than one source). The choice is saved; if the chosen server is offline the first available source is shown until it returns.
- **Collapsed bars.** Without hovering, two thin bars (5 h and 7 d) of the active account in the selected source sit under the pill. The list refreshes every minute in the background. They disappear with the Accounts tab switch below.
- **Off switch.** "Show Accounts tab (cswap)" in Settings (shown when `cswap` is found on this Mac or on a server). The tab also appears when only a server has `cswap`.

Adding, removing and tuning accounts stays in the `cswap` CLI.

### iPhone app

A small iPhone app shows the sessions of all your servers and, with `cswap`, the Claude accounts of each server, with a confirmation before it switches one. It is read from the same `mudod` API as the Mac app.

<p align="center"><img src="docs/images/iphone-sessions.png" width="200" alt="MuDo on iPhone, Sessions tab: three done sessions with project, agent and last prompt"> <img src="docs/images/iphone-accounts.png" width="200" alt="MuDo on iPhone, Accounts tab: cswap accounts with 5 h and 7 d usage bars"> <img src="docs/images/iphone-servers.png" width="200" alt="MuDo on iPhone, Servers tab: one server, online"></p>

- **Sorting.** The Accounts tab sorts the same way as the Mac widget; the sort button at the top right of the tab turns it off.
- **Widgets.** Home screen (small, medium, large) and lock screen (rectangular, circular, inline). Edit the widget to pick the server and, on the lock screen rectangle, whether it shows Account or Sessions. They show the active `cswap` account (5 h and 7 d usage) and the first 3 sessions in the same order as the Sessions tab. They are not real time: iOS decides when a widget refreshes, the widget asks for a refresh every 5 minutes (also after a failed fetch), and the app reloads the widgets when it opens or goes to the background and about every minute while it is open, but iOS may still do it less often, so the home widgets show how long ago the data was fetched. A tap opens the app on the Accounts tab (the Sessions tab for the lock screen rectangle set to Sessions); on the medium and large widgets, tapping the account part opens the Accounts tab and tapping the sessions part opens the Sessions tab. On the lock screen a long account name stays on one line and shrinks to fit, because WidgetKit cannot scroll text. The widgets read the same server list and tokens as the app through a shared Keychain access group (no App Group), and the first launch after the update migrates the list, the sort switch and the tokens. The shared Keychain group has not been verified on a real device yet; if it cannot be read, the app falls back to its old Keychain items and keeps working, but the widgets may then show "token missing".
- **Open Slack.** A session started from Slack by KiroCrew carries its Slack channel, and often the workspace and thread. Tapping it in the Sessions tab (it shows an arrow icon) or in a row of the medium and large home screen widgets opens it in the Slack app. Settings: Servers tab, **Slack**, an optional workspace ID (`T…`) used when a session does not carry one. Limits: Slack's documented link opens the channel only; the jump to the thread relies on undocumented `message=` plus `thread_ts=` parameters (verified on an iPhone). Sessions not started from Slack are not tappable in the app; in the widget they open the Sessions tab. The lock screen does not support links.
- **Needs.** Tailscale on the iPhone, and `mudod` 0.13.0 or later on a server for the Accounts tab.
- **Install.** It is not on the App Store: build it from source with Xcode and a free Apple ID. Run `app/ios/scripts/xcodegen` (the pinned XcodeGen; enough to open the project), then open `app/ios/MuDoPhone.xcodeproj` and run it on the device. `make -C app ios-app` does the same and also compiles for the Simulator (`CODE_SIGNING_ALLOWED=NO`). Every run regenerates the project, so a team and bundle id set in Xcode are lost: set `DEVELOPMENT_TEAM` in `app/ios/project.yml` locally and do not commit it. To build under your own team change these together, also locally: the app `PRODUCT_BUNDLE_IDENTIFIER`, the widget `PRODUCT_BUNDLE_IDENTIFIER` (it must start with the app id, e.g. `<app id>.Widget`), and the shared Keychain group string `dev.steve.MuDoPhone.shared` in `app/ios/project.yml` (both the `keychain-access-groups` entitlement and the `MuDoSharedKeychainGroup` Info.plist key, of both targets). Keychain Sharing needs no Apple Developer portal registration and works with any team (unverified on a personal team). With a free Apple ID the app must be re-signed every 7 days.
- **Add a server.** Paste the `mudo://add?...` link printed by `mudod install`, or fill in the URL and the token. The URL looks like `http://100.64.0.10:7879`.
- **Limits.** No notifications or push. Live updates (SSE) only run while the app is open. No tap-to-focus, and no "This Mac". `cswap` accounts are added and removed with the CLI.
- **Security.** The connection is plain HTTP over Tailscale (the app allows it for this reason). The token is kept in the iPhone Keychain and is only sent to servers you added.

### Click targets

| Session runs in | Click focuses |
|---|---|
| code-server terminal on a server | the code-server tab in Chrome (unchanged) |
| local iTerm2 / Terminal.app | the exact tab/session (by TTY) |
| local Ghostty 1.3+ | the exact terminal (by TTY on 1.4+, else by a unique working-directory match) |
| local VS Code / Cursor / Windsurf / VSCodium / Kiro IDE integrated terminal | the window of that project |
| local tmux (in any of the above) | the tmux window and pane, then the terminal of a client attached to that tmux session |
| `ssh` from a local terminal tab (with or without tmux on the server) | that terminal tab |
| VS Code / Cursor Remote-SSH terminal | the local editor window of that project |

When the exact target cannot be found, the click activates the owning app; it never opens a new terminal window or tab. Warp, Alacritty, kitty and WezTerm are only activated.

A KiroCrew session started from Slack opens its Slack channel instead. With the workspace ID (from `KIROCREW_SLACK_TEAM_ID` if KiroCrew passes it, else Settings > KiroCrew) it opens in the Slack app, or, without the app, in Slack web in Chrome, reusing a tab of that workspace. Slack web goes straight to the thread the bot answers in (its ts comes from `KIROCREW_SESSION_KEY`); the Slack app opens the channel only, since its links have no documented thread parameter. Without the ID it goes through slack.com in the browser. KiroCrew sessions without a Slack channel (dashboard, API and background sessions) are hidden by default. Settings > KiroCrew > **Show KiroCrew sessions without Slack** lists them; a click only marks them seen, and they are never auto-acknowledged. It needs an upgraded `mudod` on each server. The iPhone app does not show them. KiroCrew agents whose home directory has no MuDo hooks are not shown either way.

**SSH sessions.** The hook on the server records `SSH_CONNECTION`; the app matches it against the Mac's established `ssh` connections (`lsof`), first by both ports, then by a single connection to that server address and port. This works over the LAN and Tailscale alike, as long as the server sees the Mac's own connection (no jump host rewriting it). Inside tmux on the server, the address of the most recently active tmux client is used. Not supported, with activation of the frontmost terminal app as fallback:

- SSH ControlMaster (multiplexed) connections: every session shares one connection, so the tab cannot be told apart.
- mosh: no TCP connection to match.

When exactly one plain `ssh` to that server is open, a click may land on that tab even if the session runs elsewhere. The tmux pane on a *remote* server is not selected.

**Menu bar item**: Settings…, Pause blinking (1 h) / Resume blinking, Allow MuDo to control Chrome… (shown only after Automation was denied), Quit MuDo.

**Settings**:

<img src="docs/images/settings.png" width="481" alt="Settings: Monitor this Mac on; a remote server devbox with daemon and code-server URLs, and This Mac on 127.0.0.1:7879">

- Servers: name, daemon URL, code-server URL, token (stored in the Keychain); Save / Remove; paste a `mudo://add` link to add one. **Test** checks the values in the fields (saved or not): the daemon answers `/v1/health` and accepts the token, and the code-server URL answers HTTP.
- KiroCrew: Slack workspace ID; "Show KiroCrew sessions without Slack" (default off).
- Alerts: Blink after N min, Snooze for N min, Auto-acknowledge when already in view (default on).
- Hidden sessions: one folder pattern per line, `*` matches anything (including `/`), matched against the full session folder. Defaults: `*/kirocrew-workspace/_bg*`, `/tmp/*`.
- Accounts tab: "Show Accounts tab (cswap)" (default on; shown only when `cswap` is found on this Mac or on a server).
- Accounts tab sort: "Sort accounts: usable first" (default on, shown with the previous one).
- Launch at login.

## Troubleshooting

**The Mac can't connect (server shows "offline").**
Check that `mudod` is running (`systemctl --user status mudod`), that `api_addr` is an address the Mac can reach (`[::]:7879` listens everywhere), and that the firewall allows 7879 on `tailscale0`/the LAN NIC. Test from the Mac with `curl -H "Authorization: Bearer <token>" http://<addr>:7879/v1/health`. If the server runs Cloudflare WARP, it drops Tailscale IPv4 (`100.64.0.0/10`) traffic: use the server's Tailscale IPv6 address (`tailscale ip -6`, URL form `http://[fd7a:…]:7879`) with `api_addr = "[::]:7879"`, or the LAN address.

**"token invalid".**
The token in Settings does not match `token` in `~/.config/mudo/config.toml` on the server. Re-open the link from `mudod install` (re-running it keeps the token) or paste the token in Settings and Save.

**A session is missing.**
Check Settings → Hidden sessions. Kiro sessions started with `--no-interactive` fire no hooks and never appear. Check the hook log (below).

**Clicking a session opens a new Chrome window.**
No open Chrome tab matched (no code-server tab for that folder or a parent folder), or Automation was denied (menu: Allow MuDo to control Chrome…). See what the focuser did:

```bash
/usr/bin/log show --last 10m --info --predicate 'subsystem == "dev.steve.MuDo"'
```

To test focus without clicking (e.g. over SSH): `open 'mudo://focus?project=<name>'` (or `?session=<id>`).

**Clicking a local tmux session only activates the terminal.**
MuDo did not find `tmux`. It only runs `/opt/homebrew/bin/tmux`, `/usr/local/bin/tmux`, `~/.local/bin/tmux` or `/usr/bin/tmux` (the path the hook recorded goes first when it is one of these). Install tmux in one of those places (or link it there). A tmux socket not owned by your user is not used. Also check that a client is attached to the session; a detached session has no terminal to focus.

**Ghostty: the wrong terminal, or only activation.**
Ghostty before 1.4 exposes no TTY to AppleScript, so MuDo matches by working directory and focuses only when exactly one terminal has the session's folder. Open the session in its own folder, or update Ghostty to 1.4+.

**A VS Code sidebar Claude session is missing.**
The Claude Code extension's sidebar panel sends no hooks. Run `claude` in the editor's integrated terminal instead.

**Clicking an SSH session only activates the terminal.**
The connection could not be matched: ControlMaster, mosh, a jump host, or a session started before the hook recorded terminal info (send one prompt to refresh it). See what the focuser did with the `log show` command above (category `focus`).

**"Monitor this Mac" fails.**
The error under the toggle shows the `mudod` output. Daemon log: `~/Library/Logs/mudod.log`; service: `launchctl print gui/$(id -u)/dev.mudo.mudod`. A missing bundled binary means the app was built without `make -C server app-resource`.

**Keychain or Chrome prompts after every rebuild.**
The app is signed ad-hoc, or with the self-signed "MuDo Dev" identity. A self-signed identity has no Team ID, so the Keychain ties "Always Allow" to each build's code hash and asks again for every new build, even though the signature looks stable (`securityd` logs `ACL partition mismatch`). `make -C app` therefore prefers a valid "Apple Development" identity from your keychain when there is one: it carries a Team ID, and one "Always Allow" then covers later builds. Build from a terminal on the Mac, not over SSH (the login keychain is locked there and `codesign` fails with `errSecInternalComponent`). Without an Apple identity, run `app/scripts/make-signing-identity` once, rebuild, and allow once more (it fixes the Automation prompts, not the Keychain one). Release builds from GitHub are signed with "MuDo Dev", so they still ask once per update.

**Server-side logs.**

- Daemon: `journalctl --user -u mudod -f` (on the Mac: `~/Library/Logs/mudod.log`)
- Hook errors: `~/.local/state/mudo/hook.log`
- Raw hook payloads: set `MUDO_HOOK_DUMP=1` in the agent's environment; they are appended to `hook.log`.

## Development

```
server/   Go module for mudod (cmd/mudod, internal/...)
app/      Swift package: MuDoCore (logic, unit-tested) and MuDo (app)
docs/     design spec and implementation plans
.claude/workflows/  reusable Claude Code workflows (see below)
```

### Claude Code workflows

The repo ships [Claude Code workflows](https://code.claude.com/docs/en/workflows.md) that orchestrate subagents for the usual steps. Run them as slash commands in Claude Code:

| Command | When | What it does |
|---|---|---|
| `/mudo-spec-review docs/superpowers/specs/<file>.md` | after writing a spec, before the plan | 4 reviewers (platform feasibility, codebase fit, edge cases, security), each checked by a skeptic |
| `/mudo-task` with `{ plan, task }` | executing a plan, one task at a time | implement with TDD and commit, review spec + quality, up to 3 fix rounds |
| `/mudo-review [base]` | before merging or pushing (default base `origin/main`) | review Go, Swift, tests and public-repo safety, each finding verified by a skeptic |

```bash
cd server && make test build     # go test -race + darwin build/vet, then dist/mudod-{linux-amd64,darwin-arm64}
make -C server app-resource      # copy the darwin binary to app/Resources/mudod
cd app && make test app          # swift test, then build/MuDo.app (bundles Resources/mudod)
```

Build the Mac app from the Linux server: `app/scripts/on-mac` rsyncs `app/` to the Mac and runs a command there.

```bash
MUDO_MAC=user@my-mac app/scripts/on-mac 'make test app'
```

UI work without real agents: run a fake server that cycles scripted sessions through every state, then add `http://<host>:7879` with token `fake-token` in Settings.

```bash
mudod fake --addr 0.0.0.0:7879 --token fake-token --step 3s
```

The fake server also serves made-up cswap accounts (placeholder `@example.com` addresses; five accounts, one that needs a new login, one without usage), so the Accounts tab can be tried without real accounts. `cswap switch` on them works: the check mark moves.

Screenshots for the docs: `app/scripts/demo` (on the Mac) runs a separate `MuDo Demo` copy against a fake `mudod` on `127.0.0.1:7881`, leaving the real app's servers alone; `app/scripts/demo stop` removes it. The demo copy ignores the Mac's own `cswap` (the hidden `cswapLocal` default is off for it), so a real account list never shows up in a screenshot. `MUDO_APP=<path to MuDo.app> app/scripts/demo` runs a build that is not installed.

More detail: [server/README.md](server/README.md), [app/README.md](app/README.md).

### Contributing and releases

See [CONTRIBUTING.md](CONTRIBUTING.md). Commits follow [Conventional Commits](https://www.conventionalcommits.org/); [release-please](https://github.com/googleapis/release-please) turns them into a release PR that bumps `version.txt` and `CHANGELOG.md`. Merging that PR tags the release, and CI attaches `mudod-linux-amd64`, `mudod-linux-arm64`, `mudod-darwin-arm64`, `MuDo-macos-arm64.zip` and `checksums.txt`. With the `HOMEBREW_TAP_TOKEN` secret set, it also updates the cask in [homebrew-tap](https://github.com/mvn-bachhuynh-dn/homebrew-tap) from [packaging/homebrew/mudo.rb](packaging/homebrew/mudo.rb). Security reports: [SECURITY.md](SECURITY.md).

### Uninstall

- Mac: turn off Settings → **Monitor this Mac** first (removes the LaunchAgent and hooks).
- Server: `~/.local/bin/mudod uninstall` removes the systemd unit and MuDo's hooks (config, state and binary are kept; delete `~/.config/mudo`, `~/.local/state/mudo` and `~/.local/bin/mudod` to remove everything).
- Mac: `brew uninstall --cask mudo` (add `--zap` to also delete its settings), or quit MuDo and delete `/Applications/MuDo.app`.
