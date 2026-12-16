# 0007. Signer tạm trong cụm, thay cho service `security`

- **Ngày:** 2026-12-13
- **Đã được thay bằng ADR 0009 (2026-12-16).**
- **Trạng thái:** Đã chốt **[user]** (chọn để kịp demo giảng viên)
- **Domain SAA-C03:** 1 — Design Secure Architectures
- **Spec:** app design §6.3

## Bối cảnh

`account` chỉ chuyển tiền khi có transaction token do service `security` ký sau khi kiểm PIN.
`security` chưa được viết, nên trên EKS mọi giao dịch đều bị từ chối.

## Các phương án

| Phương án | Chi phí/tháng | Ưu | Nhược |
|---|---|---|---|
| A. Viết `security` (PIN + KMS) trước demo | ~$2 (2 KMS key) | Đúng thiết kế | Không kịp 3 ngày |
| B. Chạy `cmd/devtoken` trong cụm làm signer | $0 | Demo được chuyển tiền thật trên EKS; `account` không đổi | Không có PIN |
| C. Tắt kiểm token trong `account` | $0 | Nhanh nhất | Phá luôn lớp bảo vệ cần trình bày |

## Quyết định

Phương án B. Signer chạy với `TXN_ONLY=true` (không phát login token), Service `ClusterIP`, không
có đường vào từ Internet; máy demo gọi qua `kubectl port-forward`. Image nằm ở ECR
`minibank/security`.

> **Cập nhật 2026-12-15 (ADR 0008):** để web công khai gọi được, signer nay kiểm access token
> Cognito và chỉ ký cho đúng `sub` trong token. Dòng "chỉ gọi được trong cụm" bên dưới không còn
> đúng; rủi ro thực tế vẫn là chưa có PIN.

## Rủi ro chấp nhận

- Ai gọi được signer đều xin được token cho bất kỳ `sub` nào. Muốn chuyển tiền vẫn cần access
  token Cognito của đúng khách hàng đó.
- Không có PIN: access token bị lộ là đủ để chuyển tiền (kèm quyền vào cụm).

## Khi nào bỏ

Khi có service `security`: đổi `TXN_ISSUER` / `TXN_JWKS_URL` trong gitops, xoá Application
`signer`. Định dạng token giữ nguyên nên `account` không phải sửa. Không mở cụm ra Internet
(CloudFront) khi signer này còn chạy.
