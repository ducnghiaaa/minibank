import { useState } from "react";
import type { Account, Item } from "../api";
import { Network, TxList } from "../components";
import { accountNumber, greeting, firstName, initials, money, recentRecipients, signed } from "../format";
import { Icon } from "../icons";

export type OverviewData = { account: Account; recent: Item[]; month: Item[]; pinSet?: boolean };

export function Overview({ data }: { data: OverviewData }) {
  const { account, recent, month, pinSet } = data;
  const sum = (dir: Item["direction"]) => month.filter((i) => i.direction === dir).reduce((s, i) => s + i.amount, 0);
  const recipients = recentRecipients(month);

  return (
    <>
      <header className="page-head">
        <h1>
          {greeting()}, {firstName(account.display_name)}
        </h1>
        <p className="muted">{new Date().toLocaleDateString("vi-VN", { weekday: "long", day: "numeric", month: "long" })}</p>
      </header>
      {pinSet === false && (
        <a className="notice" href="#/transfer">
          Bạn chưa đặt PIN giao dịch. <b>Đặt PIN</b> để chuyển tiền.
        </a>
      )}
      <div className="grid">
        <BalanceCard account={account} />
        <section className="card">
          <h3>Tháng này</h3>
          <dl className="rows">
            <div>
              <dt>Tiền vào</dt>
              <dd className="up">{signed(sum("in"))}</dd>
            </div>
            <div>
              <dt>Tiền ra</dt>
              <dd>−{money(sum("out"))}</dd>
            </div>
            <div>
              <dt>Số giao dịch</dt>
              <dd>{month.length}</dd>
            </div>
          </dl>
        </section>
        <section className="card recent">
          <div className="card-head">
            <h3>Giao dịch gần đây</h3>
            <a href="#/history">Xem tất cả</a>
          </div>
          <TxList items={recent} />
        </section>
        <div className="stack">
          <section className="card">
            <h3>Biến động số dư</h3>
            <BalanceChart items={recent} />
          </section>
          {recipients.length > 0 && (
            <section className="card">
              <h3>Người nhận gần đây</h3>
              {recipients.map((r) => (
                <a className="person" key={r.counterparty_number} href={`#/transfer?to=${r.counterparty_number}`}>
                  <span className="avatar soft">{initials(r.counterparty_name)}</span>
                  <span>
                    <strong>{r.counterparty_name}</strong>
                    <small>{accountNumber(r.counterparty_number)}</small>
                  </span>
                </a>
              ))}
            </section>
          )}
        </div>
      </div>
    </>
  );
}

function BalanceCard({ account }: { account: Account }) {
  const [hidden, setHidden] = useState(false);
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    await navigator.clipboard.writeText(account.number);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };
  return (
    <section className="aurora balance">
      <Network />
      <div className="balance-label">
        Số dư khả dụng
        <button className="chip" onClick={() => setHidden(!hidden)} aria-label={hidden ? "Hiện số dư" : "Ẩn số dư"}>
          <Icon name={hidden ? "eyeOff" : "eye"} />
        </button>
      </div>
      <strong className="amount">{hidden ? "••••••••" : `${money(account.balance)} đ`}</strong>
      <a className="cta only-wide" href="#/transfer">
        <Icon name="send" />
        Chuyển tiền
      </a>
      <div>
        <small>Số tài khoản</small>
        <div className="number">
          {accountNumber(account.number)}
          <button className="chip" onClick={copy} aria-label="Sao chép số tài khoản">
            <Icon name={copied ? "check" : "copy"} />
          </button>
        </div>
      </div>
    </section>
  );
}

// balance after each of the latest transactions, oldest first
function BalanceChart({ items }: { items: Item[] }) {
  if (items.length < 2) return <p className="empty">Biểu đồ sẽ hiện khi bạn có thêm giao dịch.</p>;
  const values = [...items].reverse().map((i) => i.balance_after);
  const min = Math.min(...values);
  const range = Math.max(...values) - min || 1;
  const points = values.map((v, i) => `${(i / (values.length - 1)) * 320},${110 - ((v - min) / range) * 95}`);
  return (
    <svg className="chart" viewBox="0 0 320 130" role="img" aria-label="Số dư sau các giao dịch gần đây">
      <path className="chart-area" d={`M${points.join("L")}L320,130L0,130Z`} />
      <polyline points={points.join(" ")} />
    </svg>
  );
}
