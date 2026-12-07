# minibank — Handoff

Where the project is and what to do next. Update this file at the end of each work session.
Public repo: no secrets here.

_Last updated: 2026-12-07_

## Status

| Part | State |
|---|---|
| App / infra design specs | Approved / draft (domain set) |
| Part 0 — accounts, state, org, CI login | **Done** |
| Persistent — `ci-oidc`, `dns`, `network`, `registry`, `messaging` | **Done** |
| Persistent — `identity` (Cognito) | **Done** (PR infra #6) — lab done by hand, then Terraform |
| Persistent — `data` (Aurora) | **Done** (PR infra #7) — KMS/Secrets for `security` not yet |
| Ephemeral — `nat` | **Done** (PR infra #10, ADR 0002) — applied once by hand, route `active`, destroyed |
| Ephemeral — `eks` | **Done, PR not opened yet** — stack written and applied once by hand (36 resources, `No changes` on re-plan), destroyed; ADR 0003. Commit + PR from branch `eks` still to do |
| App — `account` | **Done** PR 1–6: skeleton, ledger, opening, transfers, lookup + history, AWS-ready (IAM DB auth, Aurora wake-up, userInfo) |
| App — merchant payments, `security`, `notification`, `frontend` | Not started (payments postponed until `account` runs on the cluster) |

**Running cost:** nothing billed per hour (checked 2026-12-07 after the `eks` test: 0 EKS, 0 EC2, 0 EIP, no `0.0.0.0/0` route, no leftover SG/ENI except Aurora's). The test ran ~4.5 h for roughly $0.7.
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
| [`minibank-gitops`](https://github.com/ducnghiaaa/minibank-gitops) | private | Kubernetes manifests (empty) |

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
workload/dev/persistent/ci-oidc      GitHub OIDC provider, tf-plan, tf-apply
workload/dev/persistent/dns          hosted zone (imported)
workload/dev/persistent/network      VPC module 6.7.3, S3 gateway endpoint
workload/dev/persistent/registry     ECR repos + lifecycle (plain resources)
workload/dev/persistent/messaging    SNS → SQS + DLQ, queue policy Service sns + SourceArn
workload/dev/persistent/identity     Cognito pool (Essentials), web + e2e-test clients, Managed Login v2
workload/dev/persistent/data         Aurora Serverless v2, SG aurora + SG db-clients (badge)
workload/dev/ephemeral/nat           fck-nat t4g.nano + EIP + SG + 0.0.0.0/0 route (plain resources, apply/destroy by hand)
workload/dev/ephemeral/eks           EKS 1.37 (module 21.30.2), 4 add-ons, 1 × t4g.medium node `system` in 1a with SG db-clients (not merged yet)
.github/workflows/terraform-pr.yml   fmt + plan on PR, one job per stack (matrix)
```

## What is in `minibank` (app)

```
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
- **Ephemeral stacks have no `up`/`down` yet:** `nat` was applied and destroyed by hand. The route
  lives in the persistent route table but is owned by the `nat` state, so `destroy` removes it.
- **NAT proven with real traffic (2026-12-07):** a pod on the `system` node ran
  `wget https://checkip.amazonaws.com` and got the NAT's Elastic IP. Same path pulled the image
  from `public.ecr.aws`.
- **EKS stack facts:** apply `nat` first, destroy `eks` first. Module needs `create_kms_key = false`
  **and** `encryption_config = null` together. `terraform plan` hides the `db-clients` SG on the node
  (`known after apply`); check it with `aws ec2 describe-instances` after apply — it was attached.
  Extended support is $0.50/h vs $0.10/h, so never pin an old version.
- **Run terraform inside the stack folder:** from the repo root it says `No configuration files`.
- **SG as a badge:** Aurora allows 5432 from SG `db-clients`; ephemeral nodes attach the badge,
  so persistent never references ephemeral security groups. SGs are stateful; NACLs are not.

## Next steps

1. **Housekeeping:** commit + PR for `eks` (branch `eks` in `minibank-infra`, `gh auth switch --user ducnghiaaa`
   first); commit ADR 0003 and the prototype in `minibank`; merge docs PR #7.
2. **Track B — `account` on EKS:** Kubernetes manifests (Deployment, Service, migrate Job), IAM role
   for the pod via Pod Identity (`rds-db:connect` on `cluster_resource_id`/`account`), DB bootstrap
   (create user `account` with `rds_iam` using the master secret). Needs ECR image push first (repos are empty).
   Needs a preview before starting.
3. **Open decision:** guardrail layer 6 — an SCP denying deletes of Aurora / Cognito / hosted zone /
   KMS / state bucket to everyone except role `tf-apply`.

## Roadmap — left for phase 1 (~end of 12/2026)

**Persistent infra:** `data` part 2 (KMS, Secrets for `security`) · `edge` (ACM, S3 SPA,
CloudFront) · workload IAM roles · CI roles `lifecycle`, `app-ci`.
**Ephemeral infra:** `addons-iam` · `argocd-bootstrap` · `up`/`down` workflows.
**GitOps:** add-ons, service manifests, DB bootstrap Job.
**App:** merchant payments · `security` · `notification` · `frontend` · app CI.
**Infra CI / lifecycle:** tflint, trivy, Infracost, apply on merge, drift, `up`/`down`, auto-off at 01:00, Cost Anomaly Detection.
**Observability:** Grafana Cloud + 4 alerts.

## Open cleanups

- Spec §9.1 folder tree: add `dns/`, `registry/`, `messaging/`, `identity/`, `data/`.
- `ci-oidc` and `dns` providers: add `env=dev` and `component=<folder>` tags.
- `dns/main.tf`: the `import` block is done; keep as record or remove.
- Default VPC (`172.31.0.0/16`) still exists in Singapore — decide keep or delete.
