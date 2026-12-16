import { useEffect, useState } from "react";
import { getAccount, getPinSet, getTransactions, getTransactionsSince } from "./api";
import { finishSignIn, getToken, signOut } from "./auth";
import { Failed, Loading, Logo } from "./components";
import { initials } from "./format";
import { Icon, type IconName } from "./icons";
import { History } from "./pages/History";
import { Login } from "./pages/Login";
import { Overview, type OverviewData } from "./pages/Overview";
import { Transfer } from "./pages/Transfer";

const pages: { hash: string; label: string; icon: IconName }[] = [
  { hash: "#/", label: "Tổng quan", icon: "grid" },
  { hash: "#/transfer", label: "Chuyển tiền", icon: "send" },
  { hash: "#/history", label: "Lịch sử", icon: "clock" },
];

async function loadOverview(): Promise<OverviewData> {
  // first: this call opens the account for a new customer
  const account = await getAccount();
  const now = new Date();
  const [recent, month, pinSet] = await Promise.all([
    getTransactions({ limit: "5" }),
    getTransactionsSince(new Date(now.getFullYear(), now.getMonth(), 1)),
    // the security service being down must not take the balance with it
    getPinSet().catch(() => undefined),
  ]);
  return { account, recent: recent.items, month, pinSet };
}

export function App() {
  const [ready, setReady] = useState(false);
  const [signInFailed, setSignInFailed] = useState(false);

  useEffect(() => {
    finishSignIn()
      .catch(() => setSignInFailed(true))
      .finally(() => setReady(true));
  }, []);

  if (!ready) return <Loading />;
  return getToken() ? <Shell /> : <Login failed={signInFailed} />;
}

function Shell() {
  const [hash, setHash] = useState(window.location.hash || "#/");
  const [data, setData] = useState<OverviewData>();
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    const onChange = () => setHash(window.location.hash || "#/");
    window.addEventListener("hashchange", onChange);
    return () => window.removeEventListener("hashchange", onChange);
  }, []);

  // reload on each visit to the overview, so the balance is never stale
  useEffect(() => {
    if (hash !== "#/" && data) return;
    setFailed(false);
    loadOverview().then(setData, () => setFailed(true));
  }, [hash, attempt]);

  // after a transfer: refresh the balance behind the current screen, keep the old one if it fails
  const reload = () => void loadOverview().then(setData, () => {});

  const [page, query] = hash.split("?");
  const name = data?.account.display_name ?? "";
  const links = pages.map((p) => (
    <a key={p.hash} href={p.hash} className={page === p.hash ? "on" : ""}>
      <span>
        <Icon name={p.icon} />
      </span>
      {p.label}
    </a>
  ));

  return (
    <div className="shell">
      <aside className="side">
        <Logo />
        <nav>{links}</nav>
        <button className="me" onClick={signOut}>
          <span className="avatar">{initials(name)}</span>
          <span>
            <strong>{name}</strong>
            <small>Đăng xuất</small>
          </span>
          <Icon name="out" />
        </button>
      </aside>
      <header className="topbar">
        <Logo />
        <button className="avatar" onClick={signOut} aria-label="Đăng xuất">
          <Icon name="out" />
        </button>
      </header>
      <main>
        {failed ? (
          <Failed retry={() => setAttempt(attempt + 1)} />
        ) : !data ? (
          <Loading />
        ) : page === "#/history" ? (
          <History />
        ) : page === "#/transfer" ? (
          <Transfer key={hash} data={data} to={new URLSearchParams(query).get("to") ?? ""} onDone={reload} />
        ) : (
          <Overview data={data} />
        )}
      </main>
      <nav className="bottom-nav">{links}</nav>
    </div>
  );
}
