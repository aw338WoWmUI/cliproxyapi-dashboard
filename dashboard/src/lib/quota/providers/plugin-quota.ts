import { z } from "zod";
import { getManagementUrl } from "@/lib/management-url";
import type { QuotaGroup } from "@/lib/model-first-monitoring";

const quotaSchema = z.object({
  groups: z.array(z.object({
    displayName: z.string().min(1),
    buckets: z.array(z.object({
      window: z.string().min(1),
      remainingFraction: z.number().min(0).max(1),
      resetTime: z.string().datetime({ offset: true }).optional(),
    })).min(1),
  })).min(1),
});

export async function fetchPluginQuota(provider: "cursor" | "xai", authIndex: string): Promise<QuotaGroup[] | { error: string }> {
  try {
    const response = await fetch(`${getManagementUrl()}/quota/fetch`, {
      method: "POST",
      headers: {
        Authorization: `Bearer ${process.env.MANAGEMENT_API_KEY}`,
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ auth_index: authIndex, provider }),
      signal: AbortSignal.timeout(30_000),
    });
    if (!response.ok) {
      const body = await response.json().catch(() => null);
      return { error: typeof body?.error === "string" ? body.error : `${provider} quota HTTP ${response.status}` };
    }
    const result = quotaSchema.safeParse(await response.json());
    if (!result.success) return { error: `${provider} returned no valid quota windows` };
    return result.data.groups.flatMap((group) => group.buckets.map((bucket) => ({
      id: bucket.window,
      label: group.displayName,
      remainingFraction: bucket.remainingFraction,
      resetTime: bucket.resetTime ?? null,
      models: [],
    })));
  } catch (error) {
    return { error: error instanceof Error ? error.message : `Unable to fetch ${provider} quota` };
  }
}
