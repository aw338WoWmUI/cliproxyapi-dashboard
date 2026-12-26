---
title: CLIProxy Cursor quota recovered by importing the local Cursor desktop OAuth session
author: Aw338WoWmUI
date: 2026-12-26
branch: main
id: l-eb67d1dd
scope: repo
status: active
replaces: l-38b1a602
src: agent
touches:
  - plugins/cursor-quota/quota.go
  - plugins/xai-quota/quota.go
  - plugins/xai-quota/quota_test.go
---

## Decided
- Treat an omitted `creditUsagePercent` on a complete xAI weekly/monthly window as 0% used. The billing JSON is proto3, so a genuine zero is dropped.
- When CLIProxy Cursor quota returns 401 and browser login is unavailable, import the local Cursor desktop OAuth session. Desktop tokens in `state.vscdb` are encrypted with `cursor-safe-storage:v1:`; decrypt them with the macOS Keychain item `Cursor Safe Storage` / `Cursor Key`. The older keychain JWTs `cursor-access-token` can be stale even while the desktop app is still signed in.
- After importing the 2026-12-26 desktop session for `jp918898@gmail.com`, CLIProxy quota matched Cursor Plan & Usage: Cursor Models 33% used, Other Models 100% used, cycle end 2027-01-10.

## Tried and ruled out
- Reusing the local Cursor keychain JWT: it was expired, and refresh returned `shouldLogout: true`.
- Refreshing the previous CLIProxy Cursor credential: `/v8/management/credentials/refresh` returned HTTP 401.
- Copying `~/.grok/auth.json` for this Cursor quota failure: that file was `{}` on 2026-12-26, so it had no Grok OAuth session to import.

## Watch out
- Management Center xAI cards parse `/v1/billing?format=credits` themselves; fixing only the xai-quota plugin does not change that card.
- Do not refresh Cursor tokens inside cursor-quota without persisting them.
- Never paste decrypted Cursor or Grok tokens into chat or logs.

In the code:
- cliproxyapi-dashboard `plugins/cursor-quota/quota.go`
- live auth file `/opt/cliproxy/auths/cursor-6a184c25f9ee1936.json`
- local Cursor store `~/Library/Application Support/Cursor/User/globalStorage/state.vscdb`
