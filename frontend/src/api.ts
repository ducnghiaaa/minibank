import { dropSession, getToken } from "./auth";

export type Account = { number: string; display_name: string; balance: number };

export type Item = {
  transaction_id: number;
  type: string;
  direction: "in" | "out";
  amount: number;
  counterparty_number: string;
  counterparty_name: string;
  note?: string;
  balance_after: number;
  created_at: string;
};

export type Page = { items: Item[]; next_cursor?: string };

async function get<T>(path: string): Promise<T> {
  const res = await fetch(`/api${path}`, { headers: { Authorization: `Bearer ${getToken()}` } });
  if (res.status === 401) {
    dropSession();
  }
  if (!res.ok) throw new Error(`${path}: ${res.status}`);
  return (await res.json()) as T;
}

// the first call opens the account
export const getAccount = () => get<Account>("/accounts/me");

export function getTransactions(params: Record<string, string> = {}): Promise<Page> {
  return get<Page>(`/transactions?${new URLSearchParams(params)}`);
}

// every transaction since `from`, for monthly totals
export async function getTransactionsSince(from: Date): Promise<Item[]> {
  const items: Item[] = [];
  let cursor = "";
  do {
    const page = await getTransactions({ from: from.toISOString(), limit: "100", ...(cursor && { cursor }) });
    items.push(...page.items);
    cursor = page.next_cursor ?? "";
  } while (cursor);
  return items;
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
  ) {
    super(code);
  }
}

async function failure(res: Response): Promise<ApiError> {
  if (res.status === 401) dropSession();
  const body = (await res.json().catch(() => ({}))) as { error?: string };
  return new ApiError(res.status, body.error ?? "");
}

export async function lookup(number: string): Promise<string> {
  const res = await fetch(`/api/accounts/lookup?number=${number}`, {
    headers: { Authorization: `Bearer ${getToken()}` },
  });
  if (!res.ok) throw await failure(res);
  return ((await res.json()) as { name: string }).name;
}

export type Order = { to: string; amount: number; note: string; key: string };

export type Receipt = { transaction_id: number; created_at: string; balance_after: number };

// the security service is reached under /signer (CloudFront strips the prefix)
const security = (path: string, init?: RequestInit) =>
  fetch(`/signer${path}`, {
    ...init,
    headers: { Authorization: `Bearer ${getToken()}`, "Content-Type": "application/json" },
  });

// a refusal from the security service: nothing was signed, so this attempt moved no money
export class PinError extends Error {
  constructor(
    readonly code: string,
    readonly remaining?: number,
    readonly lockedUntil?: string,
  ) {
    super(code);
  }
}

async function pinFailure(res: Response): Promise<Error> {
  if (res.status === 401) dropSession();
  const body = (await res.json().catch(() => ({}))) as { error?: string; remaining?: number; locked_until?: string };
  // a server fault says nothing about an earlier attempt: a plain Error, so the screen offers a retry
  if (res.status >= 500 || !body.error) return new Error(`security: ${res.status}`);
  return new PinError(body.error, body.remaining, body.locked_until);
}

export async function getPinSet(): Promise<boolean> {
  const res = await security("/pin");
  if (!res.ok) throw await pinFailure(res);
  return ((await res.json()) as { set: boolean }).set;
}

export async function createPin(pin: string): Promise<void> {
  const res = await security("/pin", { method: "PUT", body: JSON.stringify({ pin }) });
  if (!res.ok) throw await pinFailure(res);
}

// Safe to call again with the same order: the key makes the server move the money only once.
export async function transfer({ to, amount, note, key }: Order, pin: string): Promise<Receipt> {
  // the PIN buys a token that approves exactly this transaction for 60 seconds (app spec §6.3)
  const signed = await security("/transaction-tokens", {
    method: "POST",
    body: JSON.stringify({ pin, type: "TRANSFER", to_account: to, amount, idempotency_key: key }),
  });
  if (!signed.ok) throw await pinFailure(signed);
  const { token } = (await signed.json()) as { token: string };

  const res = await fetch("/api/transfers", {
    method: "POST",
    headers: {
      Authorization: `Bearer ${getToken()}`,
      "Content-Type": "application/json",
      "Idempotency-Key": key,
      "X-Transaction-Token": token,
    },
    body: JSON.stringify({ to_account: to, amount, note }),
  });
  if (!res.ok) throw await failure(res);
  return (await res.json()) as Receipt;
}
