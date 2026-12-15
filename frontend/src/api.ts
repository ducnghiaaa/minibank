import { dropSession, getSub, getToken } from "./auth";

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
  return ((await res.json()) as { masked_name: string }).masked_name;
}

export type Order = { to: string; amount: number; note: string; key: string };

export type Receipt = { transaction_id: number; created_at: string; balance_after: number };

// Safe to call again with the same order: the key makes the server move the money only once.
export async function transfer({ to, amount, note, key }: Order): Promise<Receipt> {
  // stand-in signer until the security service checks a PIN (ADR 0007, 0008); it signs for the
  // customer in the token, whatever `sub` says
  const query = new URLSearchParams({ sub: getSub(), to, amount: String(amount), key });
  const signed = await fetch(`/signer/txn-token?${query}`, { headers: { Authorization: `Bearer ${getToken()}` } });
  // an expired session is refused here too
  if (signed.status === 401) dropSession();
  // a signer failure says nothing about an earlier attempt: not an ApiError, so the screen offers a retry
  if (!signed.ok) throw new Error(`signer: ${signed.status}`);

  const res = await fetch("/api/transfers", {
    method: "POST",
    headers: {
      Authorization: `Bearer ${getToken()}`,
      "Content-Type": "application/json",
      "Idempotency-Key": key,
      "X-Transaction-Token": (await signed.text()).trim(),
    },
    body: JSON.stringify({ to_account: to, amount, note }),
  });
  if (!res.ok) throw await failure(res);
  return (await res.json()) as Receipt;
}
