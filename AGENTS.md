# MuDo: notes for coding agents

MuDo = `mudod` (Go daemon + agent hooks, `server/`) and `MuDo.app` (SwiftUI macOS widget, `app/`). Read README.md for behavior and CONTRIBUTING.md for the workflow. This file is the single source of truth for agents; `CLAUDE.md` and `.kiro/steering/project.md` only import it.

## Public repo: never leak private data

This repository is public. Never commit real IP addresses, hostnames, domains, tokens, emails or usernames, not even in tests, docs, screenshots or commit messages. Use the placeholders already in use: `100.64.0.10`, `fd7a:115c:a1e0::10`, `192.168.1.10`, `code.example.com`, `devbox`, `user@`. Screenshots come from `app/scripts/demo` (fake sessions), never from a real setup. Scan the diff before pushing.

## Build and test

- Go: `make -C server test` (race tests, plus darwin build and vet). Without Go: `make -C server docker-build`.
- Swift: `cd app && make test` on a Mac. Only `MuDoCore` is unit-tested; keep logic there and the `MuDo` target (AppKit glue) thin.
- From Linux, `MUDO_MAC=<ssh host> app/scripts/on-mac '<cmd>'` syncs `app/` to a Mac and runs the command there. If no Mac is reachable, `app/scripts/docker-test` runs the MuDoCore tests in a Swift container (the AppKit target is not compiled then; say so).
- The app bundles the darwin mudod: run `make -C server app-resource` before `make -C app app`.
- Darwin-only live checks: `make -C server test-darwin-live MUDO_MAC=<ssh host>`.

## Working and acceptance rules

- Test the part you changed: `cd server && go test -race -count=1 ./internal/<package>` for Go, `cd app && swift test --filter <TestName>` on a Mac, or `app/scripts/docker-test --filter <TestName>` on Linux. Full suites: `make -C server test` and `cd app && make test`.
- Run the tests for the changed part once, and the full suite of the side you touched (`server/`, `app/`) once at the end. Rerun a passing test only if the code it covers has changed since. This limit applies to test code only; the leak scan and the release checks still run in full.
- Work is done when the full suite of the side you touched passes, the change does what the issue or request asks, docs match the new behavior, and the diff holds no private data. The report states the commands run, their results and anything left unchecked, such as an AppKit target that was not compiled.
- Sensitive areas. Paths are examples; other code that does the same job is sensitive too.
  - The bearer token and the two listeners: `server/internal/api`, `server/internal/hook`, `server/internal/config/config.go` (writes the token with mode 0600 and holds the loopback default for ingest), `server/cmd/mudod/serve.go` and `listen_*.go` (open the ports).
  - Token storage and use in the apps: `app/Sources/MuDo/Keychain.swift`, `AppSettings.swift` and `Networking.swift`, `app/ios/Shared/KeychainStore.swift`.
  - Values placed in AppleScript: `app/Sources/MuDoCore/TerminalScripts.swift` and `TabMatcher.swift` (also holds `ChromeScripts`), run by `app/Sources/MuDo/AppleScriptRunner.swift`. Every string value must go through `TabMatcher.quoted`, or a session field could inject script.
  - Running local binaries: `TmuxPick`, `app/Sources/MuDo/LocalFocuser.swift`, `ChromeTabFocuser.swift`, `CswapModel.swift` and `LocalDaemon.swift`, and `server/internal/api/cswap.go`.
  - Install and uninstall on a real machine (`server/internal/install`, `server/cmd/mudod/install.go`, `install.sh`), signing (`app/scripts/make-signing-identity`, `app/Makefile`), and the release path (`.github/workflows/release-please.yml`, `packaging/homebrew`).
- For the sensitive areas, and for bugs that are hard to reproduce, get an independent check from a session with a clean context. Do not use the test limit to skip checks.
- Stay within the assigned scope. List other work worth doing at the end of the report.
- For a small, reversible choice, pick a sensible option and say which one. Still ask the maintainer before merging a PR, merging the release PR (it publishes the GitHub release and updates the Homebrew cask), or installing MuDo or `mudod` on a real machine (`make -C app install`, `install.sh`, `mudod install`).
- Treat another agent's opinion as a claim to check. Do not stop work because of an objection that has no evidence.
- Accept visible changes from real screenshots of the running app with fake sessions (`MUDO_APP=<path to the built MuDo.app> app/scripts/demo` on a Mac, the Simulator for iPhone). Without `MUDO_APP`, `demo` runs the installed `/Applications/MuDo.app`, which does not contain your change. Zoom in on the details and use the feature as a user would. If no Mac is reachable, say the UI was not checked.

## iPhone app

- Lives in `app/ios` (XcodeGen source: `app/ios/project.yml`). The generated `.xcodeproj` is git-ignored; never commit it. No signing identity or team is committed.
- `MuDoCore` must stay buildable for Linux and iOS: no UIKit, AppKit or Security there. Keep logic in `MuDoCore`, UI in `app/ios`.
- `app/ios/Shared` is compiled into both the app and the widget extension (`MuDoWidget`): keep it free of app-only types and UI.
- Verify: `app/scripts/docker-test` on Linux. `make -C app ios-core ios-app` needs macOS and Xcode; CI covers both on `macos-26`.
- Running it needs a Mac with Simulator or a device. A free Apple ID must re-sign every 7 days.
- Spec: `docs/superpowers/specs/2026-11-20-iphone-app-design.md`; plan: `docs/superpowers/plans/2026-11-20-iphone-app.md`.

## Rules for code and tests

- Tests never touch the real `$HOME`, `~/.claude`, `~/.kiro`, `~/.config`, `systemctl` or `launchctl`; inject paths and runners. Do not run `mudod install`/`uninstall` against a real machine unless the user asks.
- `mudod` accepts events only on loopback ingest (`127.0.0.1:7878`) and rejects browser-style requests; the client API (`:7879`) always requires the bearer token. Keep both properties.
- The app never executes a binary path received over the network (see `TmuxPick`): only fixed, known paths.
- Match the surrounding style and comment density; new logic gets a test that fails without it.

## Commits, PRs, releases

- Conventional Commits (`feat(app):`, `fix(mudod):`, `docs:`, `ci:`, `chore:` …) for commits and the PR title, one logical change per commit. PRs are squash-merged, so the PR title becomes the commit on `main`; release-please builds the changelog and version from it: `feat` = minor, `fix` = patch.
- Work on a branch and open a PR; do not push to `main`. CI (Go, Swift on macOS, CodeQL) must pass.
- `version.txt` is the single version source (also written to `app/Resources/Info.plist`); do not bump it by hand, release-please does.

## Claude Code workflows

`.claude/workflows/` holds multi-agent workflows for features that have a written spec and plan: `/mudo-spec-review <spec>` before planning, `/mudo-task {plan, task}` per plan task, `/mudo-review [base]` before merging. Also run `/mudo-review` for changes to the sensitive areas above; it does not look at signing, `install.sh` or the release path, so have those reviewed separately. A small fix needs its tests and one review, not these workflows. Specs and plans live in `docs/superpowers/`.
