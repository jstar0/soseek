import { hash, INKS } from "./drops.ts";
import { t } from "./i18n.ts";

const names: Record<string, string> = { exa: "Exa", tavily: "Tavily", firecrawl: "Firecrawl", serper: "Serper", brave: "Brave", searxng: "SearXNG", jina: "Jina", grok: "Grok", openai: "OpenAI" };
export const providerName = (id: string) => names[id] ?? id;

const inks: Record<string, number> = { exa: 1, tavily: 2, firecrawl: 0, openai: 5, grok: 4, brave: 6, jina: 7, serper: 3, searxng: 4 };
/** A service has its own fixed color, like a website. */
export const providerInk = (id: string) => inks[id] ?? hash(id) % INKS.length;

/** The three kinds of upstream work. */
export type Kind = "search" | "read" | "model";
export function kindOf(operation: string): Kind {
  if (operation === "planner" || operation === "answer") return "model";
  if (/^(read|contents|extract|scrape|map|crawl)$/.test(operation)) return "read";
  return "search";
}
export const kindName = (kind: Kind) => ({ search: t("Search", "搜索"), read: t("Read", "阅读"), model: t("Model", "模型") })[kind];

export function operationName(operation: string) {
  switch (operation) {
    case "search":
      return t("Search", "搜索");
    case "read":
      return t("Read", "阅读");
    case "answer":
      return t("Answer", "回答");
    case "research":
      return t("Research", "研究");
    case "planner":
      return t("Research", "研究");
  }
  return operation;
}

export const statusName = (status: string) =>
  ({
    queued: t("Waiting", "等待中"),
    running: t("Running", "进行中"),
    succeeded: t("Done", "完成"),
    partial: t("Incomplete", "没查全"),
    failed: t("Failed", "没查成"),
    cancelled: t("Cancelled", "已取消"),
  })[status] ?? status;

/** Why a task ended early, in a few words. */
export function problemName(code?: string) {
  if (!code) return "";
  const known: Record<string, string> = {
    no_answer: t("no answer could be written", "没能写出答案"),
    evidence_incomplete: t("some parts not covered", "部分内容没查到"),
    planner_failed: t("research model failed", "研究模型出错"),
    synthesis_failed: t("writing the answer failed", "写答案时出错"),
    execution_failed: t("a service failed", "有服务出错"),
    deadline_exceeded: t("ran out of time", "超时"),
    budget_exhausted: t("reached its spending limit", "达到花费上限"),
    call_limit: t("reached its call limit", "达到调用上限"),
    round_limit: t("reached its round limit", "达到轮次上限"),
    no_progress: t("found nothing new", "没有新发现"),
    service_interrupted: t("the service was stopped", "服务中途停止"),
    configuration_changed: t("settings changed first", "设置已变更"),
    cancelled: "",
    upstream_authentication: t("key rejected", "密钥被拒"),
    upstream_rate_limited: t("rate limited", "被限流"),
    upstream_timeout: t("no answer in time", "没有及时响应"),
    upstream_unavailable: t("could not connect", "连接不上"),
    upstream_error: t("service error", "服务出错"),
    upstream_quota: t("out of credit", "额度用完"),
    upstream_forbidden: t("access refused", "拒绝访问"),
    upstream_invalid_request: t("request refused", "请求被拒"),
    quota_cooling_down: t("rate limited", "被限流"),
    credential_quarantined: t("key rejected", "密钥被拒"),
    unsafe_url: t("address not allowed", "地址不允许访问"),
  };
  return known[code] ?? code.replaceAll("_", " ");
}

/** The reasons that the server writes among the gaps, in a few words; empty for a gap in the content. */
export function gapName(gap: string) {
  const known: [string, string][] = [
    ["The planner stopped before", t("the model stopped early", "模型没查完就停了")],
    ["Planner ended without retrieving", t("the model did not look anything up", "模型没有去查")],
    ["Invalid planner output", t("the model gave an unreadable reply", "模型的回复无法读取")],
    ["Two planner rounds produced no", t("more searches found nothing new", "继续查也没有新内容")],
    ["The planner reached its configured", t("it reached the limit of rounds", "查询轮数到了上限")],
    ["No external evidence", t("nothing usable was found", "没有找到能用的资料")],
    ["No sources were found", t("nothing usable was found", "没有找到能用的资料")],
    ["The generated answer did not pass", t("the answer named sources that do not exist, so it is not shown", "答案引用了不存在的来源，所以没有显示")],
    ["The answer reached the model's output", t("the answer was too long and is cut off", "答案太长，被截断了")],
    ["Upstream reported native tool usage", t("a service did more than allowed and was stopped", "有服务超出允许的用量，已停止")],
    ["Upstream usage exceeded", t("a service cost more than allowed and was stopped", "有服务超出费用上限，已停止")],
  ];
  return known.find(([start]) => gap.startsWith(start))?.[1] ?? "";
}
