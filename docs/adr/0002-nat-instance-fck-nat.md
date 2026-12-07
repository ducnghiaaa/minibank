# 0002. NAT dùng một instance fck-nat `t4g.nano`, không dùng NAT Gateway

- **Ngày:** 2026-12-07
- **Trạng thái:** Đã chốt **[user]**
- **Domain SAA-C03:** 4 — Design Cost-Optimized Architectures (NAT instance vs NAT Gateway); liên quan 2 (độ sẵn sàng)
- **Spec:** infra design §5 (mạng), §13 (chi phí)

## Bối cảnh

Node EKS nằm ở subnet private và cần ra Internet (kéo image ngoài ECR, gọi dịch vụ ngoài).
NAT thuộc stack **ephemeral**: bật bằng `up`, xoá bằng `down`, nên mỗi giờ chạy đều tính tiền.
Ngân sách cả dự án là $40/tháng và dự kiến chạy khoảng 30 giờ/tuần (~130 giờ/tháng).

## Các phương án

Giá lấy từ AWS Pricing API, region `ap-southeast-1`, ngày 2026-12-07. Cần kiểm lại bằng
Pricing Calculator trước khi dùng làm số chính thức trong báo cáo.

| Phương án | Giá theo giờ | 130 giờ/tháng | 730 giờ/tháng (chạy 24/7) | Ưu | Nhược |
|---|---|---|---|---|---|
| A. NAT Gateway (1 cái) | $0.059 + EIP $0.005 = **$0.064** + **$0.059/GB** | ~$8.3 + phí GB | ~$46.7 + phí GB | AWS quản lý, tự co giãn băng thông (đến 100 Gbps), HA trong một AZ | Phí theo giờ gấp ~6 lần; phí xử lý mỗi GB; chạy 24/7 đã vượt $40 |
| B. fck-nat `t4g.nano` (1 instance) | $0.0053 + EIP $0.005 = **$0.0103** | ~$1.3 | ~$7.5 | Rẻ nhất; không phí theo GB (chỉ tính data transfer ra Internet như mọi instance); AMI dựng sẵn | Một instance, một AZ; băng thông bị giới hạn theo kích cỡ instance; tự vá AMI |
| C. NAT instance tự cài trên AMI thường | như B | như B | như B | Như B | Phải tự cấu hình `iptables` và sysctl, dễ sai; không có lý do hơn B |

## Quyết định

Chọn **B**: một EC2 `t4g.nano` chạy AMI fck-nat, đặt ở subnet public `ap-southeast-1a`, có Elastic IP,
`source_dest_check = false`. Stack `nat` thêm route `0.0.0.0/0` vào route table private.

## Lý do

- Chi phí thấp hơn khoảng 6 lần mỗi giờ, và không có phí theo GB. Chạy 24/7 vẫn dưới $8/tháng,
  còn NAT Gateway một mình đã vượt cả ngân sách $40.
- Tải của dự án nhỏ: vài node, kéo image và gọi API ngoài. `t4g.nano` đủ dùng.
- Dev không cần HA: nếu AZ-a hỏng, chạy lại `up` là xong (spec §5).
- S3 đã đi qua gateway endpoint (miễn phí) nên không đi qua NAT.

## Hệ quả

- **Một điểm lỗi:** instance hoặc AZ-a hỏng thì cả hai subnet private mất đường ra Internet.
  Chấp nhận ở môi trường dev. Nếu lên môi trường thật, đổi sang NAT Gateway mỗi AZ.
- `t4g` mặc định ở chế độ `unlimited` credit nên stack đặt `cpu_credits = "standard"` để
  không bị tính thêm khi CPU chạm trần.
- Không mở SSH và chưa gắn SSM: instance không có cách đăng nhập. Chấp nhận vì AMI chạy không cần cấu hình.
- Bắt buộc `down` sau khi thử. Quên một tháng ≈ $7.5.
- Nên xem xét lại khi: lưu lượng ra Internet tăng rõ rệt (băng thông `t4g.nano` thành nút thắt),
  hoặc cần HA ở phase 2 (khi đó so sánh lại với NAT Gateway, kể cả loại regional).
