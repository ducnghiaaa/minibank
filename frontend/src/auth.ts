// Sign-in with Cognito: authorization code + PKCE. Only the access token is kept, for one tab.
import { cognito } from "./config";

const TOKEN = "mb.token";
const VERIFIER = "mb.verifier";
const STATE = "mb.state";

const redirectUri = () => `${window.location.origin}/callback`;

const base64url = (bytes: Uint8Array) =>
  btoa(String.fromCharCode(...bytes)).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");

const random = () => base64url(crypto.getRandomValues(new Uint8Array(32)));

export const getToken = () => sessionStorage.getItem(TOKEN);

// the customer id (`sub`) inside the access token
export const getSub = (): string => {
  const payload = getToken()!.split(".")[1].replace(/-/g, "+").replace(/_/g, "/");
  return JSON.parse(atob(payload)).sub;
};

export async function signIn(page: "authorize" | "signup" = "authorize") {
  const verifier = random();
  const state = random();
  sessionStorage.setItem(VERIFIER, verifier);
  sessionStorage.setItem(STATE, state);
  const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(verifier));
  const path = page === "signup" ? "/signup" : "/oauth2/authorize";
  const query = new URLSearchParams({
    client_id: cognito.clientId,
    response_type: "code",
    scope: cognito.scope,
    redirect_uri: redirectUri(),
    state,
    code_challenge_method: "S256",
    code_challenge: base64url(new Uint8Array(digest)),
  });
  window.location.assign(`${cognito.domain}${path}?${query}`);
}

let pending: Promise<void> | undefined;

// finishSignIn swaps the code for a token. It runs once, even if React mounts twice.
export function finishSignIn(): Promise<void> {
  pending ??= (async () => {
    const url = new URL(window.location.href);
    if (url.pathname !== "/callback") return;
    const code = url.searchParams.get("code");
    const state = url.searchParams.get("state");
    window.history.replaceState(null, "", "/");
    const verifier = sessionStorage.getItem(VERIFIER);
    if (!code || !verifier || state !== sessionStorage.getItem(STATE)) return;
    sessionStorage.removeItem(VERIFIER);
    sessionStorage.removeItem(STATE);

    const res = await fetch(`${cognito.domain}/oauth2/token`, {
      method: "POST",
      headers: { "Content-Type": "application/x-www-form-urlencoded" },
      body: new URLSearchParams({
        grant_type: "authorization_code",
        client_id: cognito.clientId,
        code,
        redirect_uri: redirectUri(),
        code_verifier: verifier,
      }),
    });
    if (!res.ok) throw new Error("sign-in failed");
    const body = (await res.json()) as { access_token: string };
    sessionStorage.setItem(TOKEN, body.access_token);
  })();
  return pending;
}

export function signOut() {
  sessionStorage.removeItem(TOKEN);
  const query = new URLSearchParams({ client_id: cognito.clientId, logout_uri: `${window.location.origin}/` });
  window.location.assign(`${cognito.domain}/logout?${query}`);
}

// the token expired or was refused: back to the sign-in screen
export function dropSession() {
  sessionStorage.removeItem(TOKEN);
  window.location.assign("/");
}
