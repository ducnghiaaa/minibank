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

Calls to `/api/*` are proxied to the account service on `localhost:8080`, and `/signer/*` to the
security service on `localhost:8081` (both started by the same compose command; security uses
in-memory keys, `SOFT_KMS`).

## Against the cluster

Stop compose, then forward both ports and run `npm run dev` as above:

```sh
kubectl -n minibank port-forward svc/account 8080:80
kubectl -n minibank port-forward svc/security 8081:80   # in another terminal
```

## Public site

After a merge to `main`, CI builds the app and copies it to the S3 bucket behind
<https://bank.andrewnguyen.cloud> (job `site`, ADR 0008). It works only while the cluster is up:
`/api/*` and `/signer/*` go to the load balancer that `up` creates.

## Build

```sh
npm run build   # type check, then bundle into dist/
```
