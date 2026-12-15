# minibank — Handoff

Where the project is and what to do next. Update this file at the end of each work session.
Public repo: no secrets here.

_Last updated: 2026-12-13_

## Status

| Part | State |
|---|---|
| App / infra design specs | Approved / draft (domain set) |
| Part 0 — accounts, state, org, CI login | **Done** |
| Persistent — `ci-oidc`, `dns`, `network`, `registry`, `messaging` | **Done** |
| Persistent — `identity` (Cognito) | **Done** (PR infra #6) — lab done by hand, then Terraform |
| Persistent — `data` (Aurora) | **Done** (PR infra #7) — KMS/Secrets for `security` not yet |
| Ephemeral — `nat` | **Done** (PR infra #10, ADR 0002) — applied once by hand, route `active`, destroyed |
| Ephemeral — `eks` | **Done** (PR infra #11, ADR 0003) |
| `account` on EKS | **Done 2026-12-10** — real Cognito token → pod → Pod Identity → Aurora (IAM auth): account opened with 10,000,000 gift. Persistent `iam` stack (PR infra #12), manifests (gitops PR #1) |
| GitOps — ArgoCD | **Done 2026-12-10** — `ephemeral/argocd-bootstrap` (GitHub App, root app); `root` and `account` `Synced`/`Healthy`, selfHeal tested. ADR 0004 |
| App CI | **Done 2026-12-10** — PR: lint, tests with Postgres, build, Trivy; `main`: scan, push multi-arch image tagged with the SHA, `minibank-ci[bot]` bumps `newTag` in gitops. Role `app-ci` (infra PR #14), ADR 0005 |
| `up` / `down` | **Done 2026-12-10** (infra PR #15 role `lifecycle` + access entries; scripts and workflows) — baseline: `up` 15m26s from nothing to `account` Healthy (eks ~12m), `down` ~15m (eks ~12m), orphan check clean. CI-built image deployed by ArgoCD |
| App — `account` | **Done** PR 1–6: skeleton, ledger, opening, transfers, lookup + history, AWS-ready (IAM DB auth, Aurora wake-up, userInfo) |
| Auto-down | **Done 2026-12-13** (infra PR #17) — GitHub cron 01:00 + EventBridge Scheduler → CodeBuild 02:00; CodeBuild tested once. ADR 0006 |
| App — `frontend` | Sign-in, overview, history merged (PR #13). Transfer screen: branch `ui-transfer`, tested locally. Not hosted yet (S3 + CloudFront later) |
| Stand-in signer | Written, not merged: `cmd/devtoken` with `TXN_ONLY` in the cluster instead of `security`, no PIN. ADR 0007 |
| Front door (ADR 0008) | **Written 2026-12-15, not applied**: CloudFront + S3 + ALB, `edge` stack, add-ons in gitops, signer checks the Cognito token. Not proven on a live cluster |
| App — merchant payments, `security`, `notification` | Not started |

**Running cost:** nothing billed per hour (checked after the `down` workflow, 2026-12-10 15:00).
`up` / `down`: `gh workflow run up|down` in `minibank-infra`. Auto-down at 01:00 and 02:00 if you forget.
Always-on: hosted zone ~$0.50/month, Aurora storage + its RDS-managed secret (~$1.5/month,
compute sleeps at 0 ACU), ECR, SNS/SQS and Cognito within free tiers.

## Prototype (preview of everything)

`docs/superpowers/specs/2026-11-20-minibank-prototype.html` — one HTML file, open it in a browser.
Tabs: App (clickable mock), Hạ tầng (status colours), Việc sắp làm (next-task previews),
Lab SNS/SQS. Also published as a private claude.ai artifact (link in `CLAUDE.md`). **Update it
after every finished task.**

## Repos

| Repo | Visibility | What |
|---|---|---|
| [`minibank`](https://github.com/ducnghiaaa/minibank) | public | App code, specs, ADRs, prototype, this file, `CLAUDE.md`, skills |
| [`minibank-infra`](https://github.com/ducnghiaaa/minibank-infra) | public | Terraform, own `CLAUDE.md` |
| [`minibank-gitops`](https://github.com/ducnghiaaa/minibank-gitops) | private | Kubernetes manifests; CI of `minibank` bumps the image tag |

## Key facts

| Item | Value |
|---|---|
| Accounts | management `722433231642`, workload `701254204984` |
| Login | `aws sso login --sso-session minibank`; profiles `minibank-mgmt`, `minibank-workload` |
| Region | `ap-southeast-1` |
| Domain / zone | `andrewnguyen.cloud` / `Z0524474HG5AIAQLAIUA` (`prevent_destroy`) |
| VPC | `minibank-dev` `vpc-0fb4a5696500bc462`, `10.0.0.0/16`, 2 AZ |
| ECR | `minibank/{security,account,notification}` — immutable tags, scan on push |
| Messaging | SNS `minibank-dev-transactions` → SQS `minibank-dev-notification` (+ `-dlq`, 5 receives) |
| Cognito | pool `minibank-dev` `ap-southeast-1_Nt248wQyb`; clients `web` (code + PKCE, scopes openid profile email), `e2e-test` (admin auth); Managed Login `minibank-andrewnguyen` |
| Aurora | `minibank-dev-aurora.cluster-c7qecqocg74h.ap-southeast-1.rds.amazonaws.com`, PG 16.15, 0–2 ACU, IAM auth, encrypted, master `minibank_admin` (secret managed by RDS) |
| DB access | attach SG `minibank-dev-db-clients` to anything that must reach Aurora (5432) |
| State bucket | `minibank-tfstate-701254204984` |
| Budget | $40/month |

## What is in `minibank-infra`

```
bootstrap/{management,workload}      S3 state buckets
management/organization              budget, Workloads OU, guardrail SCP
workload/dev/persistent/ci-oidc      GitHub OIDC provider, tf-plan, tf-apply, app-ci
workload/dev/persistent/dns          hosted zone (imported)
workload/dev/persistent/network      VPC module 6.7.3, S3 gateway endpoint
workload/dev/persistent/registry     ECR repos + lifecycle (plain resources)
workload/dev/persistent/messaging    SNS → SQS + DLQ, queue policy Service sns + SourceArn
workload/dev/persistent/identity     Cognito pool (Essentials), web + e2e-test clients, Managed Login v2
workload/dev/persistent/data         Aurora Serverless v2, SG aurora + SG db-clients (badge)
workload/dev/ephemeral/argocd-bootstrap  ArgoCD 3.6.3 (chart 10.20.0), repo credential (write-only), root app
workload/dev/ephemeral/nat           fck-nat t4g.nano + EIP + SG + 0.0.0.0/0 route (plain resources, apply/destroy by hand)
workload/dev/ephemeral/eks           EKS 1.37 (module 21.30.2), 4 add-ons, 1 × t4g.medium node `system` in 1a with SG db-clients
.github/workflows/terraform-pr.yml   fmt + plan on PR, one job per stack (matrix)
```

## What is in `minibank` (app)

```
frontend/                        React web app (see its README)
compose.cognito.yaml             local stack that trusts the real Cognito pool
compose.yaml                     postgres:16, account-migrate (one-shot), account, devtoken
cmd/devtoken/                    fake Cognito (RS256 access tokens) + fake security (ES256 txn tokens)
internal/platform/               logging, httpserver (graceful SIGTERM), auth (JWT), dbtest
services/account/
  migrations/                    0001 ledger tables, 0002 BANK_FUNDING + 5 merchants
  internal/ledger/               ledger.Lock, ledger.Post, CheckInvariants
  internal/accounts/             lazy opening, 10M gift, Luhn numbers, display names
  internal/transfers/            POST /transfers — spec §5.2, idempotency, jti, daily limit
  internal/txntoken/             ES256 transaction-token verifier
  internal/history/              GET /transactions — keyset cursor, filters
  internal/api/                  /healthz, /readyz, /accounts/me, /accounts/lookup, /transfers, /transactions
```

AWS mode (env): `DB_IAM_AUTH=true` (+ `AWS_REGION`, optional `DB_IAM_ENDPOINT` when tunnelling),
`AUTH_ISSUER` / `AUTH_JWKS_URL` from the `identity` outputs, `AUTH_USERINFO_URL`. Unset = local mode.

Run: `docker compose up --build`. DB tests: `docker compose up -d postgres` then
`TEST_DATABASE_URL='postgres://minibank:local-only@localhost:5432/account?sslmode=disable' go test -race ./...`.
Libraries: pgx v5.12.0, goose v3.29.0, golang-jwt v5.3.1, keyfunc v3.9.1, AWS SDK config v1.33.14 + rds/auth v1.7.9.

## How we work

1. **Preview first:** every task gets a preview in the prototype; the user approves, then we build.
2. **Two tracks in parallel:** A = infra labs (user builds, Claude guides), B = app code (Claude writes, user reviews).
3. **Infra:** the lab builds the **real minibank resource** by hand (real names and settings) and
   proves it with the real app → cleanup (Claude deletes when asked) → Terraform rebuilds it identically.
   No toy labs. The user may skip a lab and go straight to Terraform. `import` only for `dns`.
4. Claude writes code; the user reviews, commits, pushes, merges. Small PRs.
5. Explanations and labs in Vietnamese; code, comments and commits in English.
6. Skills in `.claude/skills/`: `aws-lab`, `codify`, `handoff`, `adr`.

## Lessons learned

- **GitHub OIDC immutable subject:** `repo:ducnghiaaa@129480468/minibank-infra@1459049748:...`.
- **`DependencyViolation`:** delete in reverse build order (route table associations, detach IGW). Same in `down`.
- **VPC module trick:** `enable_nat_gateway = false` + `single_nat_gateway = true` → one private route table.
- **ECR multi-arch:** one tag = an image index + one image per CPU + attestations. Lifecycle rules
  never expire images an index still points to. A failed push can leave untagged attestations.
- **SQS vs RabbitMQ:** SNS ≈ exchange, SQS ≈ queue, delete = ack, visibility timeout instead of
  nack, DLQ after maxReceiveCount; DLQ retention must be longer than the source queue.
- **Queue policy:** console writes `Principal "*"` + `aws:SourceArn`; Terraform uses `Service sns` + SourceArn.
- **Parallel retries:** two requests waiting on the same `jti` must re-check idempotency after
  the first commits (READ COMMITTED) — found by a test, not by hand.
- **Tokens:** code flow + PKCE for the SPA (no client secret in a browser); APIs accept access
  tokens only (ID tokens carry PII and are for the frontend); Cognito access tokens have no name → userInfo.
- **Aurora by hand missed IAM auth and encryption** — encryption at rest can only be set at creation
  (fix = snapshot → encrypted copy → restore). In Terraform both are fixed in code.
- **Deletion layers:** `prevent_destroy` (Terraform plan) + `deletion_protection` (AWS API) +
  final snapshot + backups + apply only via reviewed PR.
- **Two GitHub accounts:** `gh`/git may be logged in as the company account (`nghiand21`); a push
  then fails with 403 and `gh pr create` silently makes a **fork PR**, which gets no CI (OIDC trust
  is for `ducnghiaaa/minibank-infra` only). Run `gh auth switch --user ducnghiaaa` before pushing.
- **NAT route ownership:** the route
  lives in the persistent route table but is owned by the `nat` state, so `destroy` removes it.
- **NAT proven with real traffic (2026-12-07):** a pod on the `system` node ran
  `wget https://checkip.amazonaws.com` and got the NAT's Elastic IP. Same path pulled the image
  from `public.ecr.aws`.
- **EKS stack facts:** apply `nat` first, destroy `eks` first. Module needs `create_kms_key = false`
  **and** `encryption_config = null` together. `terraform plan` hides the `db-clients` SG on the node
  (`known after apply`); check it with `aws ec2 describe-instances` after apply — it was attached.
  Extended support is $0.50/h vs $0.10/h, so never pin an old version.
- **GitHub App secret** `minibank/dev/argocd-github-app` is created by hand (persistent, ~$0.40/month);
  fix a wrong value with `put-secret-value`.
- **CI release facts:** GitHub environment `release` (branch `main` only) holds `CI_APP_ID` and
  `CI_APP_PRIVATE_KEY` (app `minibank-ci`). Publishes only when `services/account`, `internal`,
  `go.mod`, `go.sum` or `ci.yml` change; by hand: `gh workflow run ci`. Database tests skip silently
  without `TEST_DATABASE_URL`.
- **Run terraform inside the stack folder:** from the repo root it says `No configuration files`.
- **`admin-initiate-auth` tokens cannot call `userInfo`** (401: no `openid` scope), so opening an
  account fails with `customer name`. Use a code-flow token from the `web` client. E2E scripts need
  another way to open accounts.
- **DB bootstrap is per Aurora cluster, not per `up`:** the `account` DB user survives `down`.
- **Pasting a block with `read` in it:** `read` swallows the next line as the password. Run it alone.
- **Running `account` keeps Aurora awake** (readiness pings): scale to 0 when idle.
- **ArgoCD order:** `PreSync` runs before the ConfigMap exists, so the migrate Job is a `Sync` hook with
  sync waves. ArgoCD's selfHeal also undoes `kubectl scale`, so Aurora cannot be put to sleep that way.
- **`down` order:** `argocd-bootstrap` → `eks` → `nat`.
- **Check `git status` before pushing:** untracked `kustomization.yaml` files were left out once.
- **SG as a badge:** Aurora allows 5432 from SG `db-clients`; ephemeral nodes attach the badge,
  so persistent never references ephemeral security groups. SGs are stateful; NACLs are not.

## Next steps

1. **Lecturer demo 2026-12-17, from the Internet.** Order matters:
   1. `minibank-infra` PR 1 (`edge`, `iam`, `ci-oidc`): `terraform apply` the three stacks in that
      order `edge` → `iam` → `ci-oidc`, then merge.
   2. `terraform output` in `edge`: put `origin_certificate_arn` and `alb_security_group_id` into
      `minibank-gitops/services/edge/kustomization.yaml` (they are `REPLACE_…` now).
   3. Merge `minibank-gitops` PR (add-ons, Ingress, signer config), then `minibank-infra` PR 2
      (`eks`: Pod Identity + node rules, `down.sh` removes the ALB first), then the `minibank` PR
      (its CI publishes the web app to S3 and a new signer image).
   4. `up`, open <https://bank.andrewnguyen.cloud>, sign up two customers, transfer, `down`.
   Fallback if it fails: `frontend/README.md` (port-forward). Start `up` 30 minutes early.
2. After the demo: GitOps Bridge (AWS values are still typed by hand in the dev overlay, spec §9.2),
   then `edge` (S3 + CloudFront) and `security` (PIN), which replaces the stand-in signer.
3. **Open decision:** guardrail layer 6 — an SCP denying deletes of Aurora / Cognito / hosted zone /
   KMS / state bucket to everyone except role `tf-apply`.

## Roadmap — left for phase 1 (~end of 12/2026)

**Persistent infra:** `data` part 2 (KMS, Secrets for `security`) · `edge` (ACM, S3 SPA,
CloudFront) · workload IAM roles · CI roles done.
**Ephemeral infra:** `addons-iam` · `argocd-bootstrap` done.
**GitOps:** add-ons, service manifests, DB bootstrap Job.
**App:** merchant payments · `security` · `notification` · SPA publish in CI.
**Infra CI / lifecycle:** tflint, trivy, Infracost, apply on merge, drift, Cost Anomaly Detection.
**Observability:** Grafana Cloud + 4 alerts.

## Open cleanups

- Spec §9.1 folder tree: add `dns/`, `registry/`, `messaging/`, `identity/`, `data/`.
- `ci-oidc` and `dns` providers: add `env=dev` and `component=<folder>` tags.
- `dns/main.tf`: the `import` block is done; keep as record or remove.
- Default VPC (`172.31.0.0/16`) still exists in Singapore — decide keep or delete.
