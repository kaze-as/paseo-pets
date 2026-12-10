import type { PluginHandlerContext } from "@getpaseo/plugin/server";

export type Paseo = PluginHandlerContext["paseo"];
type UsageResult = Awaited<ReturnType<Paseo["providers"]["listUsage"]>>;

/** 送給桌寵的精簡額度資料。 */
export interface PetUsage {
  name: string;
  plan?: string;
  error?: boolean;
  windows: { label: string; usedPct: number; resetsAt?: string; tone?: string }[];
}

/** 每個 provider 只留摘要視窗（沒標摘要就全留），用量不明的略過。 */
export function toPetUsage(result: UsageResult): PetUsage[] {
  return result.providers.map((p) => {
    const marked = p.windows.filter((w) => w.summary);
    const windows = (marked.length ? marked : p.windows).flatMap((w) => {
      const used = w.usedPct ?? (w.remainingPct != null ? 100 - w.remainingPct : null);
      if (used == null) return [];
      return [{ label: w.shortLabel || w.label, usedPct: Math.round(used), resetsAt: w.resetsAt ?? undefined, tone: w.tone }];
    });
    // displayName 會帶帳號（email），桌寵上只顯示來源名稱。
    const name = p.sourceLabel || p.displayName.replace(/\s*\(.*\)$/, "");
    return { name, plan: p.planLabel ?? undefined, error: p.status !== "available", windows };
  });
}
