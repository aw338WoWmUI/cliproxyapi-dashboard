---
title: xAI billing omits zero creditUsagePercent and Cursor quota 401 means the session is dead
author: Aw338WoWmUI
date: 2026-12-26
branch: main
id: l-38b1a602
scope: repo
status: active
src: agent
touches:
  - plugins/cursor-quota/quota.go
  - plugins/xai-quota/quota.go
  - plugins/xai-quota/quota_test.go
---

## Decided
- Treat an omitted `creditUsagePercent` on a complete xAI weekly/monthly window as 0% used. The billing JSON is proto3, so a genuine zero is dropped. The live Free account payload on 2026-12-26 had a weekly window and no percent, and the Management Center card had been showing "未提供比例".
- Keep a present but unusable percent, or a missing percent beside product contributions, as unreported.
- Cursor quota 401 is an expired/signed-out session. Refresh currently returns HTTP 401 / `shouldLogout`, so the card cannot recover until Cursor is signed in again.

## Tried and ruled out
- Reusing the local Cursor keychain token: it was also expired, and refresh returned `shouldLogout: true`.
- Refreshing the CLIProxy Cursor credential in place: `/v8/management/credentials/refresh` returned `Cursor token refresh returned HTTP 401`.

## Watch out
- Management Center xAI cards parse `/v1/billing?format=credits` themselves; fixing only the xai-quota plugin does not change that card.
- Do not refresh Cursor tokens inside cursor-quota without persisting them; a rotated refresh token that is not saved will break the next refresh.

In the code:
- Cli-Proxy-API-Management-Center `src/utils/quota/builders.ts` `resolveXaiCreditUsagePercent`
- cliproxyapi-dashboard `plugins/xai-quota/quota.go` `readBilling`
- cliproxyapi-dashboard `plugins/cursor-quota/quota.go` 401 message
- live auth files `xai-jp918898@gmail.com.json`, `cursor-6a184c25f9ee1936.json`
