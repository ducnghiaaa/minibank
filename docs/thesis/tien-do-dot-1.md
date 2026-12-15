# Báo cáo tiến độ đợt 1 (ngày 14/12/2026)

**Đề tài:** Xây dựng hệ thống ngân hàng số theo kiến trúc microservices trên Amazon EKS ứng dụng
IaC, GitOps và AI
**Sinh viên:** Nguyễn Đức Nghĩa

## 1. Tóm tắt

Phần nền tảng đã xong: hạ tầng dựng bằng Terraform, merge code là có image mới cho ArgoCD triển
khai, cụm bật/tắt bằng một lệnh. Dịch vụ chính `account` đã chạy trên EKS với Cognito và Aurora.
Phần còn lại chủ yếu là hai dịch vụ `security`, `notification`, đường truy cập công khai và giám
sát.

## 2. Tiến độ theo đề cương

| Nội dung đợt 1 | Trạng thái | Chi tiết |
|---|---|---|
| Hạ tầng AWS bằng Terraform | Gần xong | VPC, EKS, Aurora, Cognito, SNS/SQS, ECR, IAM. Còn CloudFront/S3, KMS |
| CI/CD và GitOps | Xong phần triển khai app | GitHub Actions (test, Trivy, OIDC) → ECR → ArgoCD. CI hạ tầng mới có `plan` trên PR |
| Dịch vụ `account` | Xong phần chính | Mở tài khoản, sổ cái kép, chuyển tiền, lịch sử. Còn thanh toán merchant |
| Giao diện web | Đang làm | Đăng nhập, tổng quan, chuyển tiền, lịch sử chạy trên máy cá nhân; chưa đưa lên AWS |
| Dịch vụ `security` (PIN, token) | Chưa làm | Đang dùng tạm một dịch vụ ký token giả lập, chưa hỏi PIN |
| Dịch vụ `notification` | Chưa làm | SNS/SQS đã tạo sẵn |
| Observability | Chưa làm | Grafana Cloud, cảnh báo |
| Bật/tắt cụm và đo chi phí | Một phần | Bật/tắt và tự tắt ban đêm đã có; chưa tổng hợp chi phí thực tế |

## 3. Kết quả đã kiểm chứng

- Dựng cụm từ đầu đến khi ứng dụng sẵn sàng: **15 phút 26 giây**; xoá cụm khoảng **15 phút**.
- Trên EKS: đăng nhập Cognito → mở tài khoản trong Aurora, kết nối bằng IAM, không dùng mật khẩu.
- Chuyển tiền (kiểm thử trên máy cá nhân): bấm hai lần hoặc mất phản hồi rồi thử lại, tiền chỉ trừ
  **một lần**.
- CI không dùng access key AWS dài hạn.

**Chưa kiểm chứng:** chuyển tiền trên EKS (đã triển khai cấu hình, chưa chạy thử).

## 4. Kiến trúc đích đợt 1

![Kiến trúc đích đợt 1](so-do-dot-1.png)

## 5. Kế hoạch đến cuối 12/2026

| Thời gian | Công việc |
|---|---|
| 14–20/12 | Chạy thử chuyển tiền trên EKS; dịch vụ `security` (PIN Argon2id, ký token bằng KMS) |
| 21–27/12 | Đường truy cập công khai (CloudFront, S3, NLB, Envoy); dịch vụ `notification` |
| 28–31/12 | Observability; đo độ trễ, thông lượng, chi phí làm số liệu nền |

Trợ lý AI và AIOps thuộc đợt 2 (đến khoảng 04/2027).
