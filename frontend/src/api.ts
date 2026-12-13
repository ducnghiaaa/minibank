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
