import { useEffect, useState } from "react";
import type { Item } from "./api";
import { counterparty, dateTime, signed } from "./format";
import { Icon } from "./icons";

export const Logo = () => (
  <div className="logo">
    <b>m</b>minibank
  </div>
);

const NODES = [[190, 30], [250, 66], [318, 40], [352, 108], [288, 140], [230, 178], [300, 206], [172, 140]];

// decorative network behind the violet panels
export const Network = () => (
  <svg className="art" viewBox="0 0 360 240" preserveAspectRatio="xMaxYMin meet" aria-hidden="true">
    <path d="M190 30 250 66 318 40 352 108 288 140 250 66M288 140 318 40M288 140 230 178 300 206 352 108M230 178 172 140 250 66M172 140 190 30" />
    {NODES.map(([x, y]) => (
      <circle key={`${x}-${y}`} cx={x} cy={y} r="3" />
    ))}
  </svg>
);

export function TxList({ items }: { items: Item[] }) {
  if (items.length === 0) return <p className="empty">Chưa có giao dịch nào.</p>;
  return (
    <ul className="txlist">
      {items.map((it) => (
        <li key={it.transaction_id} className={`tx ${it.direction}`}>
          <span className="tx-icon">
            <Icon name={it.direction === "in" ? "arrowIn" : "arrowOut"} />
          </span>
          <span className="tx-text">
            <strong>{counterparty(it)}</strong>
            <small>
              {dateTime(it.created_at)}
              {it.note && it.type !== "OPENING" ? ` · ${it.note}` : ""}
            </small>
          </span>
          <b>{signed(it.amount)}</b>
        </li>
      ))}
    </ul>
  );
}

// The database sleeps when idle, so the first request can take ~15 s: say so instead of looking stuck.
export function Loading() {
  const [slow, setSlow] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setSlow(true), 3000);
    return () => clearTimeout(timer);
  }, []);
  return (
    <div className="state">
      <span className="spinner" />
      <p>{slow ? "Hệ thống đang khởi động, bạn chờ một chút nhé…" : "Đang tải…"}</p>
    </div>
  );
}

export const Failed = ({ retry }: { retry: () => void }) => (
  <div className="state">
    <p>Không tải được dữ liệu. Vui lòng thử lại.</p>
    <button className="btn" onClick={retry}>
      Thử lại
    </button>
  </div>
);
