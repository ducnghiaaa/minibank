# 0004. ArgoCD đọc repo gitops private bằng GitHub App, key không nằm trong Terraform state

- **Ngày:** 2026-12-10
- **Trạng thái:** Đã chốt **[user]** (duyệt preview 2026-12-10); phần write-only là **[claude]**
- **Domain SAA-C03:** 1 — Design Secure Architectures (quản lý secret, least privilege)
- **Spec:** infra design §8 (secret, ngoại lệ "con gà – quả trứng"), §9.2

## Bối cảnh

`minibank-gitops` là repo private. ArgoCD cần credential để đọc nó **trước khi** cài được
External Secrets Operator, nên credential đầu tiên phải do Terraform đưa vào cụm. Cụm bị xoá
và dựng lại thường xuyên.

## Các phương án

| Phương án | Chi phí/tháng | Ưu | Nhược |
|---|---|---|---|
| A. GitHub App (chỉ `Contents: Read`, một repo) | $0.40 (Secrets Manager) | Quyền hẹp, token ngắn hạn, không gắn với người dùng | Tạo tay một lần |
| B. Personal access token | $0.40 | Nhanh | Gắn với tài khoản cá nhân, hết hạn, quyền thường rộng hơn |
| C. SSH deploy key | $0.40 | Đơn giản, một repo | Key không hết hạn; CI cần thêm quyền ghi bằng cơ chế khác |

Với A, cách đưa key vào cụm bằng Terraform:

| Cách | Key nằm trong state? |
|---|---|
| `data` source + `kubernetes_secret_v1.data` (spec §8) | Có |
| `ephemeral` resource + `data_wo` (write-only, Terraform ≥ 1.11) | **Không** |

## Quyết định

GitHub App; private key lưu ở Secrets Manager `minibank/dev/argocd-github-app` (tạo tay, giữ qua
`down`); stack `argocd-bootstrap` đọc bằng `ephemeral` và ghi vào cụm bằng `data_wo`.
Application gốc do chart `argocd-apps` tạo, nên `plan` không cần CRD của ArgoCD.

## Lý do

- Quyền nhỏ nhất: chỉ đọc đúng một repo.
- Bỏ được đánh đổi "key trong state" mà spec §8 đã chấp nhận.

## Hệ quả

- Xoay key: ghi giá trị mới vào Secrets Manager rồi tăng `data_wo_revision`.
- Key vẫn nằm trong etcd của cụm (Kubernetes Secret); cụm là ephemeral.
- Stack này chỉ `plan` được khi cụm đang chạy; CI chỉ `validate`.
- `down`: destroy `argocd-bootstrap` trước `eks`.
- Khi làm CI cho app sẽ cần quyền **ghi** repo gitops: dùng GitHub App riêng, không nới quyền app này.
