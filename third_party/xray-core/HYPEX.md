Bản chép của `github.com/wyx2685/xray-core v0.0.0-20251202200223-63db1dc9e9e2` (bỏ file thử), `go.mod` gốc trỏ `replace` vào đây.

Khác bản gốc 3 chỗ, đều ở `transport/internet/splithttp/`.

**1. `upload_queue.go`**, lấy từ XTLS/Xray-core `c412e77a` (PR #6372).
Bản cũ: `Push` giữ khoá trong lúc chờ chỗ trống. Khách gửi POST mà không mở được GET thì hàng chờ đầy, `Close` không lấy được khoá, phiên kẹt mãi và giữ RAM (một máy thật 30/12/2026: 45 phiên, 2.563 luồng).

**2. `hub.go`**, một dòng `SessionTicketsDisabled = false` ở nhánh HTTP/3. Build bằng Go 1.27 thì quic-go v0.56 panic ("where's my session ticket"), khách HTTP/3 đầu tiên làm sập cả V2bX. Hysteria2 không dính.

**3. `client.go`, `dialer.go`**, lấy từ PR #6665. Chỉ dùng khi node nối tiếp sang máy khác bằng xhttp. Bản cũ thỉnh thoảng lặp một khối 8 KB lúc tải lên (thử 27/4.000 lượt hỏng, bản sửa 0/4.000).

Nâng lõi Xray lên bản đã có PR #6372, #6665 và quic-go hợp Go 1.27 thì xoá thư mục này và trả `replace` về bản phát hành.
