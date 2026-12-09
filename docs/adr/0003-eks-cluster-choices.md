# 0003. Cụm EKS 1.37: endpoint public, một node không HA, không KMS riêng

- **Ngày:** 2026-12-07
- **Trạng thái:** Đã chốt **[user]** (duyệt preview 2026-12-07)
- **Domain SAA-C03:** 1 — Design Secure Architectures (access entries, endpoint, mã hoá); liên quan 2 (độ sẵn sàng) và 4 (chi phí)
- **Spec:** infra design §6 (EKS và compute), §13 (chi phí)

## Bối cảnh

Stack ephemeral `eks` dựng cụm `minibank-dev` và một node hệ thống, bật bằng `up`, xoá bằng `down`.
Dev không chứa dữ liệu (dữ liệu nằm ở Aurora), ngân sách $40/tháng, chạy khoảng 30 giờ/tuần.
Có bốn lựa chọn không hiển nhiên, ghi chung một ADR.

Giá lấy từ AWS Pricing API, `ap-southeast-1`, ngày 2026-12-07; kiểm lại bằng Pricing Calculator
trước khi đưa vào báo cáo.

## Các lựa chọn

### 1. Phiên bản Kubernetes

| Phương án | Chi phí control plane | Ghi chú |
|---|---|---|
| 1.37 (standard support đến 2027-12-01) | $0.10/giờ | Bản mới nhất, đúng spec §6 |
| 1.36 (standard đến 2027-08-02) | $0.10/giờ | Lùi về nếu một add-on chưa hỗ trợ 1.37 |
| 1.34 (đã sang extended support) | **$0.50/giờ** | Gấp 5 lần, không dùng |

### 2. Endpoint API

| Phương án | Ưu | Nhược |
|---|---|---|
| Public, mở mọi IP, xác thực bằng IAM + access entries | Runner GitHub (hàng nghìn IP đổi liên tục) gọi được; không cần runner trong VPC | API server lộ ra Internet (vẫn cần credential IAM hợp lệ) |
| Chỉ private | Chặt nhất | Cần runner/bastion trong VPC: tốn tiền và vướng ở bước `up` |

### 3. Node hệ thống

| Phương án | Chi phí | Ghi chú |
|---|---|---|
| 1 × `t4g.medium` On-Demand, một AZ | $0.0424/giờ | Không HA ở tầng hệ thống |
| 2 node, 2 AZ | $0.0848/giờ | Chịu được mất một AZ, gấp đôi tiền |

### 4. KMS key riêng cho secrets của cụm

| Phương án | Chi phí | Ghi chú |
|---|---|---|
| Không (module `create_kms_key = false`) | $0 | etcd vẫn mã hoá bằng khoá do AWS quản |
| Key riêng do module tạo | ~$1/tháng, mỗi lần `down` key chờ xoá 7–30 ngày | Stack hay xoá/tạo lại sẽ vướng alias và để lại key chờ xoá |

## Quyết định

1.37; endpoint public mở mọi IP; 1 node `t4g.medium` On-Demand đặt cùng AZ với NAT (1a);
không tạo KMS key riêng. Dùng module `terraform-aws-modules/eks/aws` 21.30.2, access entries
(`authentication_mode = "API"`), Pod Identity (không IRSA), log control plane tắt.

## Lý do

- Giữ cụm trong standard support: extended support đắt gấp 5 lần.
- Endpoint public là cách duy nhất không tốn tiền cho runner; rủi ro được giới hạn vì cụm dev không chứa dữ liệu
  và mọi lời gọi đều cần credential IAM + access entry.
- Node đặt cùng AZ với NAT để traffic ra Internet không đi qua AZ khác (tránh phí data transfer chéo AZ).
- Không KMS riêng vì ephemeral phải tạo lại được nhiều lần mà không để lại tài nguyên chờ xoá.

## Hệ quả

- **Điểm yếu có chủ ý:** mất node hoặc AZ-a thì cụm không có chỗ chạy pod hệ thống; chạy lại `up`.
  Control plane do AWS quản lý, vẫn multi-AZ.
- Access entry của role CI (`lifecycle`) phải thêm sau; hiện chỉ người chạy `apply` là admin.
- Log control plane tắt, nên chưa có dấu vết audit của API server. Bật `enabled_log_types`
  khi làm observability, và tính thêm phí CloudWatch.
- Với prod: đổi sang endpoint private + runner trong VPC, node 2 AZ, KMS key cho secrets.
- Xem lại phiên bản trước 2027-08 (hết standard support của 1.36) và 2027-12 (1.37).
