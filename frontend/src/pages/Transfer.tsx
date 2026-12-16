import { useEffect, useState, type FormEvent } from "react";
import { ApiError, lookup, PinError, transfer, type Order, type Receipt } from "../api";
import { Network } from "../components";
import { accountNumber, dateTime, initials, money, moneyWords, recentRecipients } from "../format";
import { Icon } from "../icons";
import { PinField, pinMessage, SetPin } from "../pin";
import type { OverviewData } from "./Overview";

// the server enforces both limits; checking here too just answers sooner
const MIN = 1_000;
const MAX = 50_000_000;
const QUICK = [100_000, 200_000, 500_000, 1_000_000];

// refusals from the server, shown under the field they are about
const REFUSALS: Record<string, { field: "to" | "amount" | "form"; text: string }> = {
  recipient_not_found: { field: "to", text: "Không tìm thấy tài khoản này." },
  self_transfer: { field: "to", text: "Đây là tài khoản của bạn." },
  insufficient_funds: { field: "amount", text: "Số dư không đủ." },
  daily_limit_exceeded: { field: "amount", text: "Vượt hạn mức 100.000.000 đ/ngày." },
};
const OTHER_REFUSAL = { field: "form", text: "Chưa chuyển được. Vui lòng thử lại." } as const;

type Step =
  | { name: "edit"; refusal?: (typeof REFUSALS)[string] }
  // unknown: an attempt was sent but no answer came back, so the money may or may not have moved
  | { name: "confirm"; order: Order; busy: boolean; unknown: boolean; pinError?: string }
  | { name: "done"; order: Order; receipt: Receipt };

export function Transfer({ data, to: prefill, onDone }: { data: OverviewData; to: string; onDone: () => void }) {
  const { account, month, pinSet } = data;
  const [to, setTo] = useState(prefill);
  const [amount, setAmount] = useState(0);
  const [note, setNote] = useState("");
  const [step, setStep] = useState<Step>({ name: "edit" });
  const recipient = useRecipient(to, account.number);
  // kept only while this order is on screen, so "Thử lại" can sign again
  const [pin, setPin] = useState("");
  // unknown (undefined) shows the form: the server still refuses without a PIN
  const [needPin, setNeedPin] = useState(pinSet === false);

  const refusal = step.name === "edit" ? step.refusal : undefined;
  const amountError =
    amount > MAX || (amount > 0 && amount < MIN)
      ? "Nhập từ 1.000 đến 50.000.000 đ."
      : amount > account.balance
        ? "Số dư không đủ."
        : refusal?.field === "amount"
          ? refusal.text
          : "";
  const toError = recipient.error || (refusal?.field === "to" ? refusal.text : "");
  const ready = recipient.name !== "" && amount >= MIN && amount <= MAX && amount <= account.balance;

  // editing clears the last refusal
  const edit = () => setStep({ name: "edit" });

  const review = (e: FormEvent) => {
    e.preventDefault();
    if (!ready) return;
    // one key per confirmed order: retries reuse it
    const order = { to, amount, note: note.trim(), key: crypto.randomUUID() };
    setPin("");
    setStep({ name: "confirm", order, busy: false, unknown: false });
  };

  const send = async (order: Order, unknown: boolean) => {
    setStep({ name: "confirm", order, busy: true, unknown });
    try {
      const receipt = await transfer(order, pin);
      setPin("");
      setStep({ name: "done", order, receipt });
      onDone();
    } catch (err) {
      if (err instanceof PinError) {
        if (err.code === "pin_not_set" && !unknown) {
          setNeedPin(true);
          return edit();
        }
        // no token was signed; `unknown` stays as it was, since an earlier attempt may have paid
        setPin("");
        return setStep({ name: "confirm", order, busy: false, unknown, pinError: pinMessage(err) });
      }
      // only a 4xx from the server proves that nothing moved
      if (err instanceof ApiError && err.status >= 400 && err.status < 500) {
        setStep({ name: "edit", refusal: REFUSALS[err.code] ?? OTHER_REFUSAL });
      } else {
        setStep({ name: "confirm", order, busy: false, unknown: true });
      }
    }
  };

  const reset = () => {
    setTo("");
    setAmount(0);
    setNote("");
    setStep({ name: "edit" });
  };

  const recipients = recentRecipients(month);

  return (
    <>
      <header className="page-head">
        <h1>Chuyển tiền</h1>
        <p className="muted">
          <span className="only-wide">Trong hệ thống minibank, miễn phí</span>
          <span className="only-narrow">Số dư {money(account.balance)} đ</span>
        </p>
      </header>
      <div className="grid">
        {needPin ? (
          <SetPin
            onDone={() => {
              setNeedPin(false);
              onDone();
            }}
          />
        ) : (
        <form className="card form" onSubmit={review}>
          <label className={`field ${toError ? "bad" : ""}`}>
            <span>Số tài khoản người nhận</span>
            <input
              inputMode="numeric"
              autoComplete="off"
              value={accountNumber(to)}
              onChange={(e) => {
                setTo(e.target.value.replace(/\D/g, "").slice(0, 10));
                edit();
              }}
            />
          </label>
          {toError ? (
            <p className="hint bad">{toError}</p>
          ) : recipient.name ? (
            <p className="hint">
              <Icon name="check" />
              {recipient.name}
            </p>
          ) : (
            recipient.searching && <p className="hint">Đang tìm người nhận…</p>
          )}
          <label className={`field ${amountError ? "bad" : ""}`}>
            <span>Số tiền (đ)</span>
            <input
              className="big"
              inputMode="numeric"
              autoComplete="off"
              placeholder="0"
              value={amount ? money(amount) : ""}
              onChange={(e) => {
                setAmount(Number(e.target.value.replace(/\D/g, "").slice(0, 9)));
                edit();
              }}
            />
          </label>
          {amountError && <p className="hint bad">{amountError}</p>}
          <div className="quick">
            {QUICK.map((q) => (
              <button
                type="button"
                key={q}
                onClick={() => {
                  setAmount(q);
                  edit();
                }}
              >
                {money(q)}
              </button>
            ))}
          </div>
          <label className="field">
            <span>Nội dung</span>
            <input maxLength={140} value={note} onChange={(e) => setNote(e.target.value)} />
          </label>
          {refusal?.field === "form" && <p className="hint bad">{refusal.text}</p>}
          <button className="btn" disabled={!ready}>
            Tiếp tục
          </button>
        </form>
        )}
        <div className="stack">
          <section className="card only-wide">
            <h3>Từ tài khoản</h3>
            <dl className="rows">
              <Row label="Số tài khoản" value={accountNumber(account.number)} />
              <Row label="Số dư" value={`${money(account.balance)} đ`} />
            </dl>
          </section>
          {recipients.length > 0 && (
            <section className="card">
              <h3>Người nhận gần đây</h3>
              {recipients.map((r) => (
                <button
                  type="button"
                  className="person"
                  key={r.counterparty_number}
                  onClick={() => {
                    setTo(r.counterparty_number);
                    edit();
                  }}
                >
                  <span className="avatar soft">{initials(r.counterparty_name)}</span>
                  <span>
                    <strong>{r.counterparty_name}</strong>
                    <small>{accountNumber(r.counterparty_number)}</small>
                  </span>
                </button>
              ))}
            </section>
          )}
        </div>
      </div>

      {step.name === "confirm" && (
        <div className="shade">
          <div className="modal" role="dialog" aria-modal="true" aria-label="Xác nhận chuyển tiền">
            <div className="modal-top">
              <small>Xác nhận chuyển</small>
              <strong>{money(step.order.amount)} đ</strong>
              <small>{moneyWords(step.order.amount)}</small>
            </div>
            <div className="modal-body">
              <dl className="rows">
                <Details order={step.order} name={recipient.name} />
                <Row label="Phí" value="Miễn phí" />
              </dl>
              <PinField label="PIN giao dịch" value={pin} onChange={setPin} />
              {step.pinError && <p className="hint bad">{step.pinError}</p>}
              {step.unknown && !step.busy && (
                <p>
                  Chưa nhận được kết quả.
                  <br />
                  Bấm <b>Thử lại</b>: tiền không bị trừ hai lần.
                </p>
              )}
              <div className="actions">
                {step.unknown ? (
                  // no "back" here: a new order would get a new key and could pay twice
                  <a className="btn ghost" href="#/history">
                    Xem lịch sử
                  </a>
                ) : (
                  <button className="btn ghost" disabled={step.busy} onClick={edit}>
                    Quay lại
                  </button>
                )}
                <button className="btn" disabled={step.busy || pin.length !== 6} onClick={() => send(step.order, step.unknown)}>
                  {step.busy ? "Đang chuyển…" : step.unknown ? "Thử lại" : "Xác nhận"}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      {step.name === "done" && (
        <div className="shade done">
          <div className="modal" role="dialog" aria-modal="true" aria-label="Chuyển tiền thành công">
            <div className="aurora modal-top">
              <Network />
              <div className="tick">
                <Icon name="check" />
              </div>
              <p>Chuyển tiền thành công</p>
              <strong>{money(step.order.amount)} đ</strong>
            </div>
            <div className="modal-body">
              <dl className="rows">
                <Details order={step.order} name={recipient.name} />
                <Row label="Thời gian" value={dateTime(step.receipt.created_at)} />
                <Row label="Mã giao dịch" value={`MB-${String(step.receipt.transaction_id).padStart(6, "0")}`} />
              </dl>
              <div className="actions">
                <button className="btn ghost" onClick={reset}>
                  Giao dịch mới
                </button>
                <a className="btn" href="#/">
                  Về tổng quan
                </a>
              </div>
            </div>
          </div>
        </div>
      )}
    </>
  );
}

// looks up the recipient name as soon as the number is complete
function useRecipient(number: string, own: string) {
  const [found, setFound] = useState({ number: "", name: "", error: "" });
  const complete = number.length === 10 && number !== own;

  useEffect(() => {
    if (!complete) return;
    let stale = false;
    lookup(number).then(
      (name) => !stale && setFound({ number, name, error: "" }),
      (err) => {
        const unknown = err instanceof ApiError && (err.status === 400 || err.status === 404);
        const error = unknown ? REFUSALS.recipient_not_found.text : "Chưa tra được người nhận. Vui lòng nhập lại.";
        if (!stale) setFound({ number, name: "", error });
      },
    );
    return () => {
      stale = true;
    };
  }, [number, complete]);

  if (number === own) return { name: "", error: REFUSALS.self_transfer.text, searching: false };
  if (!complete || found.number !== number) return { name: "", error: "", searching: complete };
  return { name: found.name, error: found.error, searching: false };
}

const Row = ({ label, value }: { label: string; value: string }) => (
  <div>
    <dt>{label}</dt>
    <dd>{value}</dd>
  </div>
);

const Details = ({ order, name }: { order: Order; name: string }) => (
  <>
    <Row label="Người nhận" value={name} />
    <Row label="Số tài khoản" value={accountNumber(order.to)} />
    <Row label="Nội dung" value={order.note || "—"} />
  </>
);
