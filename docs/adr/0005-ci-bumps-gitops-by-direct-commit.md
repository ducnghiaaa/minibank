# 0005. CI đưa image mới vào gitops bằng commit thẳng lên `main`

- **Ngày:** 2026-12-10
- **Trạng thái:** Đã chốt **[user]** (chọn phương án A khi duyệt preview)
- **Domain SAA-C03:** 1 — Design Secure Architectures (least privilege, credential ngắn hạn)
- **Spec:** infra design §9.3, §10

## Bối cảnh

Merge code vào `minibank` phải dẫn tới deploy mà không gõ tay. `minibank-gitops` là repo private
trên gói GitHub Free nên không bật được branch protection. Hiện chỉ có môi trường `dev`, một
người làm.

## Các phương án

| Phương án | Chi phí/tháng | Ưu | Nhược |
|---|---|---|---|
| A. Bot commit thẳng `main` | $0 | Ít bước nhất, đúng spec §9.3 | Không có cổng duyệt trước khi deploy |
| B. Bot mở PR, người merge | $0 | Có cổng duyệt | Thêm một bước tay mỗi lần release |
| C. ArgoCD Image Updater | $0 (chạy trên node sẵn có) | CI không cần quyền ghi gitops | Thêm một thành phần phải vận hành |

## Quyết định

Phương án A. Tag image = git SHA đầy đủ. CI dùng GitHub App riêng `minibank-ci`
(`Contents: Read and write`, chỉ repo `minibank-gitops`); key nằm trong GitHub Environment
`release` (chỉ nhánh `main`). AWS dùng role `app-ci` qua OIDC, chỉ push ECR `minibank/*`.

## Lý do

Review đã diễn ra ở PR code; test và Trivy chặn trước khi push. Thêm một lần duyệt không bắt
được thêm lỗi nào.

## Hệ quả

- Rollback = revert commit trong `minibank-gitops` (ECR giữ 20 image gần nhất).
- Ai sửa được workflow trên `main` của `minibank` thì ghi được gitops.
- Khi có môi trường thứ hai, chuyển môi trường đó sang phương án B.
