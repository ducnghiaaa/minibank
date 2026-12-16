import { useState, type FormEvent } from "react";
import { createPin, PinError } from "./api";

export const PinField = ({ label, value, onChange }: { label: string; value: string; onChange: (v: string) => void }) => (
  <label className="field">
    <span>{label}</span>
    <input
      className="pin"
      type="password"
      inputMode="numeric"
      autoComplete="off"
      maxLength={6}
      value={value}
      onChange={(e) => onChange(e.target.value.replace(/\D/g, "").slice(0, 6))}
    />
  </label>
);

export function pinMessage(err: PinError): string {
  if (err.code === "wrong_pin") return `Sai PIN. Còn ${err.remaining} lần thử.`;
  if (err.code === "pin_locked" && err.lockedUntil) {
    const until = new Date(err.lockedUntil).toLocaleTimeString("vi-VN", { hour: "2-digit", minute: "2-digit" });
    return `PIN bị khoá do nhập sai nhiều lần. Thử lại sau ${until}.`;
  }
  if (err.code === "weak_pin") return "PIN quá dễ đoán (số lặp hoặc liên tiếp). Chọn PIN khác.";
  return "Chưa xử lý được PIN. Vui lòng thử lại.";
}

// shown instead of the transfer form until the customer has a PIN
export function SetPin({ onDone }: { onDone: () => void }) {
  const [pin, setPin] = useState("");
  const [again, setAgain] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const mismatch = again.length === 6 && again !== pin;

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      await createPin(pin);
      onDone();
    } catch (err) {
      // set from another tab or device meanwhile: carry on, the PIN is asked at confirm
      if (err instanceof PinError && err.code === "pin_already_set") return onDone();
      setError(err instanceof PinError ? pinMessage(err) : "Chưa đặt được PIN. Vui lòng thử lại.");
      setBusy(false);
    }
  };

  return (
    <form className="card form" onSubmit={submit}>
      <h3>Đặt PIN giao dịch</h3>
      <p className="muted">Gồm 6 chữ số, dùng để xác nhận mỗi lần chuyển tiền. Không chia sẻ cho ai.</p>
      <PinField label="PIN mới" value={pin} onChange={setPin} />
      <PinField label="Nhập lại PIN" value={again} onChange={setAgain} />
      {mismatch && <p className="hint bad">Hai lần nhập chưa khớp.</p>}
      {error && <p className="hint bad">{error}</p>}
      <button className="btn" disabled={busy || pin.length !== 6 || again !== pin}>
        {busy ? "Đang lưu…" : "Đặt PIN"}
      </button>
    </form>
  );
}
