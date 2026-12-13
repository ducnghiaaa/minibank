import type { Item } from "./api";

export const money = (n: number) => new Intl.NumberFormat("vi-VN").format(Math.abs(n));

export const signed = (n: number) => `${n < 0 ? "−" : "+"}${money(n)}`;

// 7020113549 -> 7020 1135 49
export const accountNumber = (n: string) => n.replace(/(\d{4})(\d{4})(\d+)/, "$1 $2 $3");

export const dateTime = (iso: string) =>
  new Date(iso).toLocaleString("vi-VN", { day: "2-digit", month: "2-digit", hour: "2-digit", minute: "2-digit" });

export const counterparty = (it: Item) => (it.type === "OPENING" ? "Quà mở tài khoản" : it.counterparty_name);

export const initials = (name: string) =>
  name.trim().split(/\s+/).slice(-2).map((w) => w[0]).join("").toUpperCase();

export const greeting = (now = new Date()) =>
  now.getHours() < 11 ? "Chào buổi sáng" : now.getHours() < 18 ? "Chào buổi chiều" : "Chào buổi tối";

export const firstName = (name: string) => name.trim().split(/\s+/).pop() ?? name;

// the latest few people the customer sent money to
export const recentRecipients = (items: Item[]) =>
  [
    ...new Map(
      items.filter((i) => i.direction === "out" && i.type === "TRANSFER").map((i) => [i.counterparty_number, i]),
    ).values(),
  ].slice(0, 3);

const DIGITS = ["không", "một", "hai", "ba", "bốn", "năm", "sáu", "bảy", "tám", "chín"];

// 0..999; `full` keeps the hundreds, as inside a longer number: "không trăm linh năm"
function threeDigits(n: number, full: boolean): string {
  const hundreds = Math.floor(n / 100);
  const tens = Math.floor(n / 10) % 10;
  const units = n % 10;
  const words: string[] = [];
  if (full || hundreds) words.push(DIGITS[hundreds], "trăm");
  if (tens === 1) words.push("mười");
  else if (tens > 1) words.push(DIGITS[tens], "mươi");
  else if (units && words.length) words.push("linh");
  if (units === 1 && tens > 1) words.push("mốt");
  else if (units === 5 && tens > 0) words.push("lăm");
  else if (units) words.push(DIGITS[units]);
  return words.join(" ");
}

// amount in words for the confirm screen, 1 to 999,999,999
export function moneyWords(n: number): string {
  const groups = [Math.floor(n / 1_000_000), Math.floor(n / 1000) % 1000, n % 1000];
  const words: string[] = [];
  ["triệu", "nghìn", ""].forEach((unit, i) => {
    if (groups[i]) words.push(threeDigits(groups[i], words.length > 0), unit);
  });
  const text = words.filter(Boolean).join(" ");
  return `${text.charAt(0).toUpperCase()}${text.slice(1)} đồng`;
}
