# 0006. Vòng đời cụm: role `lifecycle` và tự tắt hai lớp

- **Ngày:** 2026-12-10
- **Trạng thái:** Đã chốt **[user]** (duyệt preview 3 PR); policy `Deny` là **[claude]**
- **Domain SAA-C03:** 4 — Design Cost-Optimized Architectures (và 1 — least privilege)
- **Spec:** infra design §10, §11

## Bối cảnh

Cụm bật tốn khoảng $0.16/giờ (khoảng $115/tháng nếu quên tắt), ngân sách $40/tháng. `up`/`down`
phải chạy được từ CI, và lúc 01:00 không có ai bấm duyệt.

## Các phương án

| Phương án | Chi phí/tháng | Ưu | Nhược |
|---|---|---|---|
| A. Chỉ lịch GitHub 01:00 | $0 | Đơn giản | Lịch có thể trễ, bị bỏ, hoặc bị tắt sau 60 ngày repo im |
| B. Lịch GitHub + EventBridge Scheduler → CodeBuild 02:00 | < $0.30 | Hai nơi độc lập, cùng một script | Thêm một stack persistent |
| C. Chỉ phía AWS | < $0.30 | Một cơ chế | `up`/`down` tay không còn nằm trong GitHub |

Giá CodeBuild `general1.small` khoảng $0.005/phút (10/12/2026, kiểm lại bằng Pricing
Calculator); mỗi đêm không có gì để xoá chỉ chạy 1–2 phút.

## Quyết định

Phương án B. Cả hai lớp chạy `scripts/auto-down.sh`: không có gì tính tiền thì thoát, ngược lại
chạy `down.sh`. Một role `lifecycle` cho cả GitHub (chỉ nhánh `main`) và CodeBuild (chỉ đúng một
project), quyền `AdministratorAccess` kèm `Deny` xoá Aurora, Cognito, hosted zone, KMS, state
bucket và các role CI.

## Lý do

- Rủi ro lớn nhất của đồ án về chi phí là quên tắt cụm.
- Viết policy tối thiểu cho EKS + VPC + IAM tốn nhiều ngày thử sai mà chỉ có một người dùng.

## Hệ quả

- `Deny` chỉ chống thao tác nhầm: role vẫn là admin nên có thể tạo role mới để vượt qua. Không
  trình bày nó là lớp chống tấn công. Việc cần làm cho prod: permission boundary hoặc SCP.
- Ai đẩy được code lên `main` của `minibank-infra` thì chạy được lệnh với role này.
- Làm việc qua 01:00 thì cụm bị tắt giữa chừng; phải `up` lại (~15 phút).
- CodeBuild lỗi thì không ai được báo; thêm cảnh báo "cụm còn sống sau 01:00" ở phần Grafana.
