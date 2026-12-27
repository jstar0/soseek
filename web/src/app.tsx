import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { AskPage, resetAsk } from "@/components/ask";
import { Button, Code, Problem, TextButton } from "@/components/bits";
import { Emblem, Spot, StageSurface } from "@/components/drops";
import { LogPage, resetLog } from "@/components/log";
import { SettingsPage } from "@/components/settings";
import { SetupPage } from "@/components/setup";
import { SpendingPage } from "@/components/spending";
import { TaskPage } from "@/components/task";
import { api, type APIError, type Principal } from "@/lib/api";
import type { Drop } from "@/lib/drops";
import { setLanguage, t, useLanguage } from "@/lib/i18n";
import { go, link, useRoute, type Page } from "@/lib/router";
import { useTheme } from "@/lib/theme";
import { forget } from "@/lib/use-resource";
import { cn } from "@/lib/utils";

/** Reads a one-time sign-in link from "soseek open" and removes it at once. */
function takeTicket() {
  const [, ticket, page] = /^#ticket=([\w-]+)(?:\/(setup))?$/.exec(location.hash) ?? [];
  if (ticket) history.replaceState(null, "", `${location.pathname}#/${page ?? ""}`);
  return ticket;
}
const ticket = takeTicket();

const pair: Drop[] = [
  { id: "so", label: "", weight: 1, ink: 1, with: [1] },
  { id: "seek", label: "", weight: 0.62, ink: 0 },
];

export function App() {
  const language = useLanguage();
  useTheme();
  const [me, setMe] = useState<Principal | null | undefined>(undefined);
  const [problem, setProblem] = useState<APIError | null>(null);
  useEffect(() => setLanguage(language), [language]);
  useEffect(() => {
    const enter = (ticket?: string) => {
      const start = ticket ? api<{ principal: Principal }>("/session", { method: "POST", body: { ticket }, notifyUnauthorized: false }) : api<{ principal: Principal }>("/session", { notifyUnauthorized: false });
      start.then((s) => (setProblem(null), setMe(s.principal))).catch((e: APIError) => (setMe(null), (ticket || e.status !== 401) && setProblem(e)));
    };
    enter(ticket);
    // The link may also be opened in a tab that already shows the console, which does not load again.
    const linked = () => {
      const ticket = takeTicket();
      if (ticket) enter(ticket);
    };
    const ended = () => setMe(null);
    addEventListener("hashchange", linked);
    addEventListener("soseek:unauthorized", ended);
    return () => {
      removeEventListener("hashchange", linked);
      removeEventListener("soseek:unauthorized", ended);
    };
  }, []);
  useEffect(() => {
    if (me !== null) return;
    forget(); // nothing of one person is left for the next
    resetLog();
    resetAsk();
  }, [me]);
  return (
    <>
      <StageSurface />
      {me === undefined ? <div aria-busy className="h-svh" /> : me ? <Console me={me} signOut={() => (setProblem(null), setMe(null))} /> : <SignIn key={problem?.message} problem={problem} done={setMe} />}
    </>
  );
}

const Mark = () => (
  <span className="flex items-center gap-2 text-[21px] font-semibold tracking-[-0.045em]">
    <Emblem drops={pair} seed="mark" size={30} />
    soseek
  </span>
);

function Console({ me, signOut }: { me: Principal; signOut: () => void }) {
  const { page, id } = useRoute();
  const [notice, setNotice] = useState("");
  const main = useRef<HTMLElement>(null);
  const started = useRef(false);
  const notify = useCallback((text: string) => setNotice(text), []);
  const pages: { id: Page; name: string }[] = [
    { id: "tasks", name: t("Log", "记录") },
    { id: "spending", name: t("Spending", "花费") },
    { id: "settings", name: t("Settings", "设置") },
  ];
  const place = `${page}/${page === "tasks" ? (id ?? "") : ""}`;
  useEffect(() => {
    if (!notice) return;
    const timer = setTimeout(() => setNotice(""), 3500);
    return () => clearTimeout(timer);
  }, [notice]);
  useLayoutEffect(() => {
    const name = page === "setup" ? t("Search services", "搜索服务") : pages.find((p) => p.id === page)?.name;
    document.title = `${name ? `${name} · ` : ""}soseek`;
    if (place !== "tasks/") scrollTo(0, 0); // the log goes back to where it was by itself
    if (started.current && page !== "ask") main.current?.focus({ preventScroll: true });
    started.current = true;
  }, [place]);
  useEffect(() => {
    const press = (e: KeyboardEvent) => {
      if (e.metaKey || e.ctrlKey || e.altKey || (e.target as HTMLElement).closest("input,textarea,select,[role=dialog],[role=alertdialog],[role=listbox]")) return;
      if (e.key === "n") go("ask");
      else if (e.key === "/") {
        if (place !== "tasks/") go("tasks");
        setTimeout(() => document.getElementById("find")?.focus(), 30);
      } else if (e.key === "Escape" && page === "tasks" && id) go("tasks");
      else return;
      e.preventDefault();
    };
    addEventListener("keydown", press);
    return () => removeEventListener("keydown", press);
  }, [place]);
  return (
    <>
      <a href="#main" onClick={(e) => (e.preventDefault(), main.current?.focus())} className="sr-only z-50 rounded-full bg-ink px-4 py-2 text-ground focus:not-sr-only focus:fixed focus:top-3 focus:left-3">{t("Skip to content", "跳到内容")}</a>
      <header className="absolute inset-x-0 top-0 z-10 flex items-center justify-between px-[var(--pad)] py-6">
        <a href={link("ask")} aria-label={t("soseek, ask something", "soseek，去提问")} aria-current={page === "ask" ? "page" : undefined}><Mark /></a>
        <nav aria-label={t("Pages", "页面")} className="flex gap-8 max-[860px]:gap-6">
          {pages.map((p) => (
            <a key={p.id} href={link(p.id)} aria-current={page === p.id || (page === "setup" && p.id === "settings") ? "page" : undefined} className="relative font-medium text-ink-2 transition-colors after:absolute after:-inset-x-3 after:-inset-y-3 hover:text-ink aria-[current=page]:text-ink">{p.name}</a>
          ))}
        </nav>
      </header>
      <main ref={main} id="main" key={place} tabIndex={-1} className={cn("outline-none", !(page === "tasks" && id) && "appear")}>
        {page === "ask" && <AskPage />}
        {page === "tasks" && (id ? <TaskPage id={id} /> : <LogPage />)}
        {page === "spending" && <SpendingPage />}
        {page === "setup" && <SetupPage part={id} notify={notify} />}
        {page === "settings" && <SettingsPage me={me} part={id} notify={notify} signOut={signOut} />}
      </main>
      <div role="status" aria-live="polite" className="pointer-events-none fixed inset-x-0 bottom-7 z-50 flex justify-center">
        {notice && <p className="in rounded-full bg-ink px-5 py-2.5 text-ground">{notice}</p>}
      </div>
    </>
  );
}

function SignIn({ problem, done }: { problem: APIError | null; done: (p: Principal) => void }) {
  const [token, setToken] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(problem);
  const language = useLanguage();
  return (
    <>
      <header className="absolute inset-x-0 top-0 z-10 flex items-center justify-between px-[var(--pad)] py-6">
        <Mark />
        <TextButton className="font-medium text-ink-2" onClick={() => setLanguage(language === "zh" ? "en" : "zh")}>{language === "zh" ? "English" : "中文"}</TextButton>
      </header>
      <main className="pair appear min-h-svh">
        <div className="lead flex flex-col justify-center max-[860px]:block">
          <h1 className="title">{t("Sign in", "登录")}</h1>
          <p className="mt-6 max-w-[27em] text-lg text-ink-2">{t("Run", "在终端运行")} <Code>soseek open</Code>{t(" in your terminal, or enter an administrator's token.", "，或输入管理员的令牌。")}</p>
          <form
            className="mt-8 flex max-w-md items-center gap-2"
            onSubmit={async (e) => {
              e.preventDefault();
              if (!token.trim()) return;
              setBusy(true);
              setError(null);
              try {
                const session = await api<{ principal: Principal }>("/session", { method: "POST", body: { token: token.trim() }, notifyUnauthorized: false });
                setToken("");
                done(session.principal);
              } catch (e) {
                setError(e as APIError);
              } finally {
                setBusy(false);
              }
            }}
          >
            <label htmlFor="token" className="sr-only">{t("Access token", "访问令牌")}</label>
            <input id="token" type="password" autoFocus autoComplete="current-password" spellCheck={false} placeholder={t("Access token", "访问令牌")} value={token} onChange={(e) => setToken(e.target.value)} className="h-12 min-w-0 flex-1 rounded-full bg-panel px-5 outline-offset-2" />
            <Button type="submit" disabled={busy || !token.trim()} className="h-12 px-6 text-base">{t("Sign in", "登录")}</Button>
          </form>
          <div className="mt-4 min-h-7">{error && <Problem error={error} />}</div>
        </div>
        <div className="side"><Spot drops={pair} seed="mark" className="size-full" /></div>
      </main>
    </>
  );
}
