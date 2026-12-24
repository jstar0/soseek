import { useCallback, useEffect, useState } from "react";
import { ChartColumn, History, Languages, ListTree, LogOut, Moon, Server, Sun, Users } from "lucide-react";
import { Code, Problem } from "@/components/bits";
import { HistoryPage } from "@/components/history";
import { PeoplePage } from "@/components/people";
import { ServicesPage } from "@/components/services";
import { SpendingPage } from "@/components/spending";
import { TasksPage } from "@/components/tasks";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { TooltipProvider } from "@/components/ui/tooltip";
import { api, type APIError, type Overview, type Principal } from "@/lib/api";
import { setLanguage, t, useLanguage } from "@/lib/i18n";
import { link, useRoute, type Page } from "@/lib/router";
import { useTheme } from "@/lib/theme";
import { useResource } from "@/lib/use-resource";
import { cn } from "@/lib/utils";

const navigation = (): { id: Page; name: string; icon: typeof Server }[] => [
  { id: "tasks", name: t("Tasks", "任务"), icon: ListTree },
  { id: "spending", name: t("Spending", "花费"), icon: ChartColumn },
  { id: "services", name: t("Services", "服务"), icon: Server },
  { id: "people", name: t("People", "成员"), icon: Users },
  { id: "history", name: t("History", "操作记录"), icon: History },
];

/** Reads a one-time sign-in link from "soseek open" and removes it at once. */
function takeTicket() {
  const ticket = /^#ticket=([\w-]+)$/.exec(location.hash)?.[1];
  if (ticket) history.replaceState(null, "", location.pathname + "#/tasks");
  return ticket;
}
const ticket = takeTicket();

export function App() {
  const language = useLanguage();
  const [me, setMe] = useState<Principal | null | undefined>(undefined);
  const [problem, setProblem] = useState<APIError | null>(null);
  useEffect(() => setLanguage(language), [language]);
  useEffect(() => {
    const start = ticket ? api<{ principal: Principal }>("/session", { method: "POST", body: { ticket }, notifyUnauthorized: false }) : api<{ principal: Principal }>("/session", { notifyUnauthorized: false });
    start.then((s) => setMe(s.principal)).catch((e: APIError) => (setMe(null), (ticket || e.status !== 401) && setProblem(e)));
    const ended = () => setMe(null);
    addEventListener("soseek:unauthorized", ended);
    return () => removeEventListener("soseek:unauthorized", ended);
  }, []);
  if (me === undefined) return <div className="h-dvh bg-ground" aria-busy />;
  return <TooltipProvider delayDuration={150}>{me ? <Console me={me} signOut={() => setMe(null)} /> : <SignIn problem={problem} done={setMe} />}</TooltipProvider>;
}

const Brand = ({ className }: { className?: string }) => (
  <span className={cn("text-lg leading-none font-bold tracking-[-0.03em] text-white", className)}>
    so<span className="rounded-[3px] bg-mark px-[3px] py-px text-mark-ink">seek</span>
  </span>
);

function Console({ me, signOut }: { me: Principal; signOut: () => void }) {
  const { page, id } = useRoute();
  const { dark, toggle } = useTheme();
  const language = useLanguage();
  const overview = useResource<Overview>("/overview", 5000);
  const [notice, setNotice] = useState("");
  const items = navigation();
  const title = items.find((i) => i.id === page)!.name;
  const notify = useCallback((text: string) => setNotice(text), []);
  useEffect(() => {
    if (!notice) return;
    const timer = setTimeout(() => setNotice(""), 4000);
    return () => clearTimeout(timer);
  }, [notice]);
  useEffect(() => void (document.title = `${title} · soseek`), [title]);
  const running = (overview.data?.statistics?.active_runs ?? 0) + (overview.data?.statistics?.queued_runs ?? 0);
  return (
    <div className="flex h-dvh flex-col bg-ground max-md:pb-[calc(3.5rem+env(safe-area-inset-bottom))] md:flex-row">
      <a href="#main" onClick={(e) => (e.preventDefault(), document.getElementById("main")?.focus())} className="sr-only z-50 rounded-md bg-mark px-3 py-2 text-mark-ink focus:not-sr-only focus:fixed focus:top-2 focus:left-2">{t("Skip to content", "跳到内容")}</a>
      <header className="flex shrink-0 items-center gap-1 bg-rail text-rail-ink max-md:h-12 max-md:justify-between max-md:pr-1 max-md:pl-4 md:w-52 md:flex-col md:items-stretch md:gap-0 md:px-3 md:py-5">
        <a href={link("tasks")} className="md:mb-6 md:px-2.5" aria-label="soseek"><Brand /></a>
        <nav aria-label={t("Pages", "页面")} className="flex gap-0.5 max-md:fixed max-md:inset-x-0 max-md:bottom-0 max-md:z-30 max-md:bg-rail max-md:px-2 max-md:pt-1.5 max-md:pb-[calc(0.375rem+env(safe-area-inset-bottom))] md:flex-col">
          {items.map(({ id, name, icon: Icon }) => (
            <a key={id} href={link(id)} aria-current={page === id ? "page" : undefined} className="flex items-center gap-2.5 rounded-md px-2.5 font-medium hover:bg-white/8 hover:text-white aria-[current=page]:bg-mark aria-[current=page]:text-mark-ink max-md:h-11 max-md:min-w-0 max-md:flex-1 max-md:flex-col max-md:justify-center max-md:gap-0.5 max-md:px-0 max-md:text-[11px] max-md:leading-4 md:h-9">
              <Icon aria-hidden className="size-4 max-md:size-[18px]" />
              {name}
              {id === "tasks" && running > 0 && <span className="ml-auto text-xs tabular-nums max-md:hidden" title={t(`${running} running`, `${running} 个进行中`)}>{running}</span>}
            </a>
          ))}
        </nav>
        <div className="md:mt-auto">
          <div className="flex md:gap-0.5 md:px-1">
            <RailButton label={dark ? t("Light theme", "浅色主题") : t("Dark theme", "深色主题")} onClick={toggle}>{dark ? <Sun /> : <Moon />}</RailButton>
            <RailButton label={language === "zh" ? "English" : "中文"} onClick={() => setLanguage(language === "zh" ? "en" : "zh")}><Languages /></RailButton>
            <RailButton label={t("Sign out", "退出登录")} onClick={() => void api("/session", { method: "DELETE" }).finally(signOut)}><LogOut /></RailButton>
          </div>
          <p className="mt-3 truncate px-2.5 text-xs max-md:hidden">{me.name}</p>
          <p className="px-2.5 text-xs opacity-70 max-md:hidden">{overview.data?.version ?? ""}</p>
        </div>
      </header>
      <main id="main" tabIndex={-1} className="relative min-h-0 min-w-0 flex-1 outline-none">
        {page === "tasks" && <TasksPage id={id} overview={overview.data} />}
        {page === "spending" && <SpendingPage />}
        {page === "services" && <ServicesPage notify={notify} />}
        {page === "people" && <PeoplePage me={me} limit={overview.data?.limits?.daily_micros || undefined} notify={notify} />}
        {page === "history" && <HistoryPage />}
      </main>
      <div role="status" aria-live="polite" className="pointer-events-none fixed inset-x-0 bottom-6 z-50 flex justify-center max-md:bottom-20">
        {notice && <p className="animate-in rounded-md bg-rail px-4 py-2.5 text-sm text-white shadow-float fade-in slide-in-from-bottom-2 dark:bg-ink dark:text-ground">{notice}</p>}
      </div>
    </div>
  );
}

const RailButton = ({ label, ...props }: { label: string } & React.ComponentProps<"button">) => <button type="button" title={label} aria-label={label} className="grid size-8 place-items-center rounded-md hover:bg-white/8 hover:text-white [&_svg]:size-4" {...props} />;

function SignIn({ problem, done }: { problem: APIError | null; done: (p: Principal) => void }) {
  const [token, setToken] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(problem);
  const language = useLanguage();
  return (
    <div className="flex min-h-dvh flex-col bg-rail text-rail-ink">
      <div className="flex items-center justify-between px-6 py-5"><Brand /><RailButton label={language === "zh" ? "English" : "中文"} onClick={() => setLanguage(language === "zh" ? "en" : "zh")}><Languages /></RailButton></div>
      <main className="m-auto w-full max-w-sm px-6 pb-24">
        <h1 className="text-2xl font-semibold tracking-[-0.02em] text-white">{t("Sign in", "登录")}</h1>
        <p className="mt-2 mb-6">{t("Run", "在终端运行")} <code className="rounded-sm bg-mark px-1.5 py-0.5 font-mono text-[0.92em] text-mark-ink">soseek open</code> {t("in your terminal and this page opens signed in. Or enter an administrator's access token.", "，即可直接登录并打开本页。也可以输入管理员的访问令牌。")}</p>
        <form
          className="grid gap-4"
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
          <div className="grid gap-2">
            <Label htmlFor="token" className="text-white">{t("Access token", "访问令牌")}</Label>
            <Input id="token" type="password" autoFocus autoComplete="current-password" spellCheck={false} value={token} onChange={(e) => setToken(e.target.value)} className="h-10 border-rail-line bg-white/6 text-white" />
          </div>
          {error && <Problem error={error} className="bg-white/8 text-white" />}
          <Button type="submit" disabled={busy || !token.trim()} className="h-10 bg-mark text-mark-ink hover:bg-mark/90">{busy ? t("Signing in…", "正在登录…") : t("Sign in", "登录")}</Button>
        </form>
      </main>
    </div>
  );
}
