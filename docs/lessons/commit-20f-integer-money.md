# Commit 20f — Tiền bằng số nguyên (cents) và công thức VAT

- **Commit:** (chờ commit)
- **Kiến thức:** [docs/go/06-mongodb.md](../go/06-mongodb.md) (mục Commit 20f: tiền bằng số nguyên và công thức VAT)

## Mục tiêu

Sửa lỗi tiền ở invoice: `totalAmount` thiếu VAT, và VAT làm tròn trên tổng dòng nên `total/quantity` không chia hết, Stripe sẽ lệch vài cent.

## Đã làm

- `service.go`: hàm thuần `calcAmounts` thay `buildItems` và `vatOf`; `Create` và `Edit` đều gọi. `unitVatOf` dùng `decimal.DivRound` để làm tròn VAT.
- `go.mod`: `shopspring/decimal v1.6.0` (trước đó chỉ là indirect).
- `dto.go`: `toResponse` tính `subtotal = totalAmount - vatAmount`.
- `libs/invoiceapi`: `Invoice.Subtotal`; comment `Total` là dòng gross.
- Hai file openapi của bff: thêm `subtotal`, ghi đơn vị cents, ví dụ `1000/10%/3`.
- `docs/go/06-mongodb.md`: công thức và hai ví dụ.

## Quyết định

- Công thức: `unitVat=unitPrice*vatRate/100` làm tròn half up (`DivRound`), `unitGross=unitPrice+unitVat`, `total=unitGross*quantity`, `lineVat=unitVat*quantity`, `totalAmount=sum(total)`, `vatAmount=sum(lineVat)`.
- Làm tròn VAT theo đơn giá trước khi nhân quantity, để Stripe `unit_amount = total/quantity` luôn chính xác. Bỏ phương án VAT trên tổng dòng (lệch cent).
- Bạn chọn `shopspring/decimal` cho phép làm tròn (thay `+ 50` là số magic); phần còn lại `int64`. Không `float64`.
- `subtotal` tính khi trả response, không lưu (tránh dữ liệu trùng).
- Không migration: bạn tự drop collection `invoice`. Invoice cũ hiện `subtotal` sai.
- Bỏ debug log "client total ignored" để `calcAmounts` thuần (không ctx, không log). Tên `calcAmounts` thay `calc` (đọc rõ hơn).
- Overflow: giới hạn ở `request.go` cho worst case 2e17, nhỏ hơn int64 max 9.2e18.

## Pitfall

- `decimal.Div` mặc định 16 chữ số thập phân và `DivisionPrecision` là biến global: dùng `DivRound(x, 0)`. Với số âm `DivRound` làm tròn ra xa số 0 (`unitPrice gte=0` nên chưa gặp). Cần kiểm range trước `IntPart()` nếu đầu vào không bị chặn.

## Test (skip until commit 53)

Chưa có. `calcAmounts` thuần nên commit 53 test dạng bảng với hai ví dụ trong docs.

## Quan sát

Drop collection `invoice`, chạy `make run-all`, `POST /api/invoices` một item `unitPrice 1000, vatRate 10, quantity 3`: `items[0].total 3300`, `totalAmount 3300`, `vatAmount 300`, `subtotal 3000`. Với `unitPrice 999`: `3297 / 300 / 2997`. Chưa chạy live (Docker tắt).

## Câu hỏi trong buổi

Không có.
