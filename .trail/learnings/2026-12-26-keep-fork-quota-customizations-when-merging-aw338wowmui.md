---
title: Keep fork quota customizations when merging a newer upstream
author: Aw338WoWmUI
date: 2026-12-26
branch: main
id: l-b09c1d96
scope: repo
status: active
src: agent
touches:
  - plugins/cursor-quota/quota.go
  - plugins/xai-quota/quota.go
  - plugins/xai-quota/quota_test.go
---

## Decided
- Keep the Management Center and dashboard quota customizations on the personal fork, and carry them through every upstream merge unless upstream already implements the same behavior or a better equivalent.
- Treat an omitted xAI `creditUsagePercent` on a complete weekly or monthly window as 0% used in both `src/utils/quota/builders.ts` and `plugins/xai-quota/quota.go`. proto3 JSON drops that default zero, and the live Free account card had been showing unreported usage.
- Keep the Grok Build / Cursor quota 401 message explicit that the stored session expired or signed out. Plugin IDs and auth filenames may still say `cursor`.

## Tried and ruled out
- Leaving Management Center customizations only on the local `release/v1.29.8-xai-*` and `release/v1.29.9-xai-*` branches. Those branches were never on a personal fork, so an upstream-only checkout would drop the xAI rate-limit card and the omitted-zero percent fix.
- Treating a missing xAI percent as unknown whenever proto3 omitted the field. That hid a real 0% used window.

## Watch out
- Management Center currently tracks `router-for-me/Cli-Proxy-API-Management-Center` as `origin` and has no `aw338WoWmUI` fork until one is created. Push custom release branches to the personal fork, not to upstream.
- When merging a newer Management Center or dashboard tag, re-apply the xAI rate-limit display, omitted-zero percent handling, and Grok Build quota error text unless the new upstream code already covers them.
- Dashboard `main` can be behind `origin/main`; fast-forward before pushing plugin fixes.

In the code:
- Cli-Proxy-API-Management-Center `src/utils/quota/builders.ts` `resolveXaiCreditUsagePercent`
- Cli-Proxy-API-Management-Center `src/features/quota/providers/xai/data.ts`
- cliproxyapi-dashboard `plugins/xai-quota/quota.go` `readBilling`
- cliproxyapi-dashboard `plugins/cursor-quota/quota.go` 401 message
