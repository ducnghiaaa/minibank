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
