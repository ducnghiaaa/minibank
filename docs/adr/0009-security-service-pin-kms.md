# 0009. Service `security`: PIN và token giao dịch dùng KMS

- **Ngày:** 2026-12-16
- **Trạng thái:** Đã chốt **[user]**; thay ADR 0007
- **Domain SAA-C03:** 1 — Design Secure Architectures
- **Spec:** app design §6.2–6.4

## Bối cảnh

Signer tạm ký token mà không hỏi PIN. PIN chỉ có 10^6 khả năng, nên lưu hash thường là vô nghĩa
khi database bị sao chép.

## Các phương án

| Phương án giữ bí mật | Chi phí/tháng | Ưu | Nhược |
|---|---|---|---|
| A. KMS: HMAC key (pepper) + ECC P-256 (ký) | ~$2 | Khoá không rời KMS; quyền theo IAM; có CloudTrail | Mỗi lần kiểm PIN và ký gọi KMS |
| B. Pepper và khoá ký trong Secrets Manager | ~$0.80 | Rẻ hơn | Khoá nằm trong RAM của pod, lộ pod là lộ khoá |
| C. Chỉ argon2id, không pepper | $0 | Đơn giản | Bản sao database bị dò hết 10^6 PIN |

## Quyết định

Phương án A.

- `argon2id(HMAC_KMS(pepper, pin), salt)`; m=19 MiB, t=2, p=1 (mức tối thiểu OWASP), lưu tham số
  và key theo từng dòng. Tối đa 2 hash chạy cùng lúc trong một pod.
- Sai 5 lần liên tiếp khoá 15 phút. Đọc dòng PIN bằng `FOR UPDATE` để đoán song song không vượt
  được giới hạn (bỏ khoá này thì test thấy 12/12 lần đoán lọt).
- Sai PIN trả `403`, không phải `401`: web đăng xuất khi gặp `401`.
- Token ES256 sống 60 giây, gắn đúng một giao dịch. KMS trả chữ ký DER, service đổi sang R‖S.
- Đường dẫn công khai vẫn là `/signer/*` để không phải sửa CloudFront.

## Đã hoãn

Đổi PIN, quên PIN, bảng `signing_keys` và xoay khoá, rehash khi đổi pepper. Đợt này có một khoá
ký và một khoá pepper.

## Rủi ro chấp nhận

- Tra cứu người nhận trả **tên đầy đủ** **[user]** (để người gửi xác nhận đúng người). Người đã
  đăng nhập có thể dò tên theo số tài khoản; chưa có rate limit.
- Kẻ có access token của khách chưa đặt PIN có thể đặt PIN thay. Chỉ xảy ra trước lần đặt đầu.
