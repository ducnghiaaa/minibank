import { useEffect, useState } from "react";
import { getTransactions, type Item } from "../api";
import { Failed, Loading, TxList } from "../components";
import { counterparty, dateTime, money, signed } from "../format";

const filters = [
  { value: "", label: "Tất cả" },
  { value: "in", label: "Tiền vào" },
  { value: "out", label: "Tiền ra" },
];

export function History() {
  const [direction, setDirection] = useState("");
  const [items, setItems] = useState<Item[]>();
  const [cursor, setCursor] = useState("");
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);

  useEffect(() => {
    let stale = false;
    setItems(undefined);
    setFailed(false);
    getTransactions(direction ? { direction } : {}).then(
      (page) => {
        if (stale) return;
        setItems(page.items);
        setCursor(page.next_cursor ?? "");
      },
      () => !stale && setFailed(true),
    );
    return () => {
      stale = true;
    };
  }, [direction, attempt]);

  const more = async () => {
    const page = await getTransactions({ cursor, ...(direction && { direction }) });
    setItems((old = []) => [...old, ...page.items]);
    setCursor(page.next_cursor ?? "");
  };

  return (
    <>
      <header className="page-head">
        <h1>Lịch sử giao dịch</h1>
      </header>
      <div className="tabs">
        {filters.map((f) => (
          <button key={f.value} className={direction === f.value ? "on" : ""} onClick={() => setDirection(f.value)}>
            {f.label}
          </button>
        ))}
      </div>
      {failed ? (
        <Failed retry={() => setAttempt(attempt + 1)} />
      ) : !items ? (
        <Loading />
      ) : (
        <section className="card">
          <div className="only-narrow">
            <TxList items={items} />
          </div>
          <table className="only-wide">
            <thead>
              <tr>
                <th>Thời gian</th>
                <th>Đối tác</th>
                <th>Nội dung</th>
                <th>Số tiền</th>
                <th>Số dư sau</th>
              </tr>
            </thead>
            <tbody>
              {items.map((it) => (
                <tr key={it.transaction_id}>
                  <td>{dateTime(it.created_at)}</td>
                  <td>
                    <strong>{counterparty(it)}</strong>
                  </td>
                  <td>{it.type === "OPENING" ? "—" : it.note || "—"}</td>
                  <td className={it.direction === "in" ? "up" : ""}>{signed(it.amount)}</td>
                  <td>{money(it.balance_after)}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {items.length === 0 && <p className="empty only-wide">Chưa có giao dịch nào.</p>}
          {cursor && (
            <button className="btn ghost more" onClick={more}>
              Tải thêm
            </button>
          )}
        </section>
      )}
    </>
  );
}
