import type { Found } from "./drops.ts";
import { t } from "./i18n.ts";

export type Principal = { id: string; name: string; daily_micros?: number; allowed_providers?: string[]; admin?: boolean; revoked?: boolean };
export type Person = Principal & { activity: { today_micros: number; today_tasks: number; last_active_at?: string } };
export type Usage = { reported_micros?: number; estimated_micros?: number; reserved_micros?: number; unsettled_attempts?: number; input_tokens?: number; output_tokens?: number };
export type Overview = {
  version?: string;
  limits?: { daily_micros?: number };
  principal?: Principal;
  setup?: boolean;
  statistics?: { today_runs?: number; active_runs?: number; queued_runs?: number };
  usage?: Usage;
};
export type Step = { operation: string; provider: string; status: string; start_ms: number; length_ms: number };
export type Status = "queued" | "running" | "succeeded" | "partial" | "failed" | "cancelled";
export type Task = {
  run_id: string;
  principal_id: string;
  principal_name: string;
  operation: string;
  query?: string;
  url?: string;
  status: Status;
  created_at: string;
  updated_at: string;
  usage: Usage;
  expired?: boolean;
  providers?: string[];
  sources: number;
  problem?: string;
  trace: Step[];
  drops: Found[];
};
export type Source = { source_id?: string; title?: string; url?: string; snippet?: string; content?: string; published_at?: string; found_by?: string[]; truncated?: boolean };
export type Attempt = {
  id: string;
  provider: string;
  channel: string;
  operation: string;
  status: string;
  cached?: boolean;
  started_at: string;
  finished_at?: string;
  error?: { code?: string; message?: string };
  usage?: Usage;
};
export type Run = {
  run_id: string;
  principal_name?: string;
  status: Status;
  created_at: string;
  updated_at: string;
  request: { operation: string; query?: string; url?: string; provider?: string; providers?: string[]; mode?: string };
  result?: { answer?: string; results?: Source[]; warnings?: string[]; forgotten?: string[]; gaps?: string[]; stop_reason?: string; usage?: Usage; attempts?: Attempt[] };
  attempts?: Attempt[];
  error?: { code?: string; message?: string };
  drops: Found[];
};
export type Credential = { id: string; channels?: string[]; source?: "file" | "environment"; configured?: boolean; disabled?: boolean; overridden?: boolean };
export type Service = {
  id: string;
  provider: string;
  model?: string;
  host: string;
  operations: string[];
  state: string;
  role?: "leading" | "fallback";
  statistics: { calls: number; failed: number; median_ms: number; micros: number; last_error?: string; last_failed_at?: string; last_used_at?: string };
  credential?: Credential;
};
/** A service on the setup page of the user's own computer. */
export type SetupService = {
  name: string;
  title: string;
  state: "key" | "keyless" | "off";
  needs_no_key: boolean;
  operations: string[];
  key_url: string;
  free_en: string;
  free_zh: string;
  card: string;
  buy_url: string;
};
export type Spending = {
  today: string;
  days: { date: string; principal_id: string; tasks: number; reported_micros: number; estimated_micros: number; reserved_micros: number }[];
  services: { date: string; principal_id: string; provider: string; calls: number; micros: number }[];
};
export type Audit = { id: number; actor_id: string; actor_name: string; action: string; target: string; created_at: string };
export type Page<T> = { items: T[]; next_cursor?: string };

export class APIError extends Error {
  status: number;
  code: string;
  constructor(status: number, message: string, code = "") {
    super(message);
    this.status = status;
    this.code = code;
  }
}

/** Messages people can act on. Anything else keeps the text of the service. */
function explain(status: number, code = "", message = "") {
  switch (code) {
    case "budget_exceeded":
      return t("This would go over a daily limit. Raise the limit or wait until midnight UTC.", "这会超出每日限额。请提高限额，或等到 UTC 零点。");
    case "budget_exhausted":
      return t("The limit for one task is too low for this.", "单个任务的限额太低，不够执行。");
    case "queue_full":
      return t("Too many tasks are waiting. Try again in a moment.", "等待中的任务太多，请稍后再试。");
    case "planner_unavailable":
      return t("No research model is ready. Look at Settings.", "没有可用的研究模型，请到“设置”里看看。");
    case "no_available_channel":
      return t("No service is ready for this. Look at Settings.", "没有可用的服务，请到“设置”里看看。");
    case "rate_limited":
      return t("Too many attempts. Wait one minute.", "尝试次数太多，请等一分钟。");
    case "gone":
      return t("The content of this task has expired and was deleted.", "这个任务的内容已过期并删除。");
    case "not_found":
      return t("This no longer exists.", "它已经不存在了。");
  }
  if (status === 401) return message.includes("link") ? t("This sign-in link was used or has expired. Run soseek open again.", "登录链接已使用或过期，请重新运行 soseek open。") : t("This token is not valid, or your session has ended.", "令牌无效，或登录已过期。");
  if (status === 403) return t("This token may not manage the service. Use an administrator's token.", "这个令牌没有管理权限，请使用管理员的令牌。");
  return message || t("That did not work. Try again.", "操作没有完成，请重试。");
}

export async function api<T>(endpoint: string, options: { method?: string; body?: unknown; signal?: AbortSignal; key?: string; notifyUnauthorized?: boolean } = {}): Promise<T> {
  const method = options.method ?? "GET";
  const headers: Record<string, string> = { Accept: "application/json" };
  if (method !== "GET") headers["X-Soseek-Admin"] = "1";
  if (options.body !== undefined) headers["Content-Type"] = "application/json";
  if (options.key) headers["Idempotency-Key"] = options.key;
  let response: Response;
  try {
    response = await fetch(`/admin/api${endpoint}`, { method, headers, credentials: "same-origin", cache: "no-store", signal: options.signal, body: options.body === undefined ? undefined : JSON.stringify(options.body) });
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw error;
    throw new APIError(0, t("The service does not answer.", "服务没有响应。"), "unreachable");
  }
  const text = await response.text();
  let data: unknown = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    if (response.ok) throw new APIError(response.status, t("The service sent an unreadable answer. Reload the page.", "服务返回了无法读取的内容，请刷新页面。"));
  }
  if (!response.ok) {
    const error = (data as { error?: { message?: string; code?: string } } | null)?.error;
    if (response.status === 401 && options.notifyUnauthorized !== false) window.dispatchEvent(new Event("soseek:unauthorized"));
    throw new APIError(response.status, explain(response.status, error?.code, error?.message), error?.code);
  }
  return data as T;
}

export function safeLink(value?: string) {
  if (!value) return undefined;
  try {
    const url = new URL(value);
    return ["http:", "https:"].includes(url.protocol) ? url.href : undefined;
  } catch {
    return undefined;
  }
}
