# minibank web

React + Vite + TypeScript single-page app. Design mockup: [`docs/design/mockup.png`](../docs/design/mockup.png).

## Run locally

Needs Docker and Node 24. Sign-in uses the real Cognito pool; the API and the database run on your machine.

```sh
# from the repo root: API + Postgres, trusting Cognito tokens
docker compose -f compose.yaml -f compose.cognito.yaml up --build

# in another terminal
cd frontend
npm ci
npm run dev
```

Open <http://localhost:5173>. The port is fixed because it is registered as a Cognito callback URL.

Calls to `/api/*` are proxied to the account service on `localhost:8080`.

## Build

```sh
npm run build   # type check, then bundle into dist/
```
