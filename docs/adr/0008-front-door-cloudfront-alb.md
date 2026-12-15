# 0008. Cổng vào Internet: CloudFront + S3 + ALB (hoãn Envoy), signer kiểm token

- **Ngày:** 2026-12-15
- **Trạng thái:** Đã chốt **[user]** (chọn phương án B khi duyệt preview); chi tiết kỹ thuật **[claude]**
- **Domain SAA-C03:** 1 — Design Secure Architectures; 3 — Design High-Performing Architectures
- **Spec:** infra design §7 (đổi từ NLB + Envoy sang ALB)

## Bối cảnh

Demo cho giảng viên cần truy cập từ Internet: web ở `bank.andrewnguyen.cloud`, gọi `account`
trong cụm. Cụm bật/tắt mỗi ngày nên địa chỉ của load balancer đổi mỗi lần `up`. Trình duyệt cũng
phải gọi được signer tạm (ADR 0007), mà signer đang chỉ có `ClusterIP`.

## Các phương án

| Phương án | Chi phí khi cụm bật | Ưu | Nhược |
|---|---|---|---|
| A. CloudFront → NLB → Envoy Gateway (đúng spec) | ~$0.04/giờ | Kiểm JWT, rate limit, header bí mật ngay ở cổng | Thêm Envoy Gateway, 4 loại CRD; 3–4 ngày |
| B. CloudFront → ALB (Ingress) | ~$0.04/giờ | Ít thành phần; ALB tự chia đường dẫn và có TLS | Chưa có kiểm JWT / rate limit ở cổng |

Giá tham khảo ở Singapore: ALB ~$0.025/giờ + LCU, hai IPv4 công khai ~$0.01/giờ. Kiểm lại bằng
Pricing Calculator. Cụm tắt thì ALB không còn, chi phí thêm bằng $0.

## Quyết định

Phương án B.

- **CloudFront** (`bank.andrewnguyen.cloud`, chứng chỉ ACM ở `us-east-1`): `/` đọc từ S3 riêng tư
  qua Origin Access Control; `/api/*` và `/signer/*` đi tới `origin.andrewnguyen.cloud`. Hai
  CloudFront Function: một đưa đường dẫn không có đuôi file (vd `/callback`) về `index.html`, một
  cắt tiền tố `/api` hoặc `/signer` trước khi tới service.
- **ALB** do AWS Load Balancer Controller tạo từ hai Ingress (cùng một group). Chỉ nhận HTTPS 443
  từ danh sách IP origin-facing của CloudFront; chứng chỉ ACM ở Singapore. `/txn-token` tới
  signer, còn lại tới `account`.
- **external-dns** trỏ `origin.andrewnguyen.cloud` về ALB mới mỗi lần `up`, chỉ được sửa đúng bản
  ghi đó (điều kiện IAM). CloudFront không bao giờ phải sửa.
- **Signer kiểm access token Cognito** và chỉ ký cho đúng `sub` trong token, bỏ qua `?sub`. Vì vậy
  mở signer ra Internet không cho ai chuyển tiền từ tài khoản của người khác.
- **Web** do CI đẩy lên S3 sau khi merge vào `main` (job `site`, role `app-ci`).

## Lý do

Hai service đã tự kiểm access token Cognito, nên bỏ Envoy chỉ mất lớp kiểm thứ hai và rate limit.
Đổi lại bớt một thành phần lớn đúng lúc còn hai ngày. Envoy có thể thêm sau mà không đổi CloudFront
hay S3.

## Hệ quả và rủi ro chấp nhận

- Không có header bí mật `X-Origin-Verify` (spec dùng Envoy kiểm header này). Danh sách IP của
  CloudFront cho phép **mọi** distribution; người ngoài gọi được ALB qua CloudFront của họ, nhưng
  vẫn cần token hợp lệ.
- Không có rate limit ở cổng. Cognito cho tự đăng ký, mỗi tài khoản mới nhận 10 triệu đồng giả và
  giữ Aurora thức. Cụm tự tắt ban đêm (ADR 0006).
- Chưa có PIN (ADR 0007): có access token là chuyển được tiền. Service `security` sẽ thay signer.
- ALB do controller tạo, không phải Terraform: `down.sh` xoá Ingress và đợi ALB biến mất **trước**
  khi huỷ cụm, và `check-orphans.sh` đã kiểm load balancer còn sót.
- Chứng chỉ ARN và security group của ALB gõ tay trong gitops cho tới khi có GitOps Bridge.
- Bản ghi `origin` có thể còn lại (trỏ ALB đã xoá) sau `down`; vô hại vì không ai gọi tới.
