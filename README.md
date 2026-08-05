# UIT Announcement Bot

Bot theo dõi trang [Thông báo chung](https://sdh.uit.edu.vn/thong-bao-chung) của Phòng ĐTSĐH & KHCN - Trường ĐH Công nghệ Thông tin (UIT) và gửi thông báo mới vào Telegram.

## Cách hoạt động

- Cứ mỗi **5 phút** (có thể cấu hình `POLL_INTERVAL`), bot thực hiện 2 việc:
  1. **Fetch thông báo** từ `https://sdh.uit.edu.vn/thong-bao-chung`
  2. **Đọc email chưa đọc** từ Gmail (Inbox + Spam) — nếu đã cấu hình
- So sánh với danh sách đã gửi trước đó, chỉ gửi **thông báo mới**
- Email được đánh dấu đã đọc sau khi gửi để tránh trùng

## Yêu cầu

- **Go** 1.21+ — [Tải Go](https://go.dev/dl/)
- Một **Telegram Bot Token** (tạo miễn phí)
- Một **Chat ID** (group hoặc cá nhân)

## Hướng dẫn từng bước

### Bước 1: Tạo Telegram Bot

1. Mở Telegram, tìm [@BotFather](https://t.me/BotFather)
2. Gõ `/newbot` và làm theo hướng dẫn
3. Đặt tên bot (VD: `UIT Notify Bot`)
4. Đặt username bot (VD: `uit_notify_bot` — phải kết thúc bằng `bot`)
5. Sau khi tạo, BotFather sẽ gửi cho bạn **token** — giữ kỹ, có dạng:
   ```
   8676555434:AAHYMxTY5_dQipO75wg4QzEjiaJj2weFGcI
   ```

### Bước 2: Lấy Chat ID

**Cách 1: Dùng bot @userinfobot** (cho chat cá nhân)

1. Tìm [@userinfobot](https://t.me/userinfobot)
2. Gõ `/start` — nó gửi lại ID của bạn

**Cách 2: Tạo group và lấy ID** (khuyên dùng)

1. Tạo **group mới** trên Telegram
2. Thêm bot bạn vừa tạo vào group với quyền Admin
3. Gửi 1 tin nhắn bất kỳ trong group (VD: "test")
4. Chạy lệnh sau để lấy ID group (thay `BOT_TOKEN` bằng token của bạn):
   ```bash
   curl -s "https://api.telegram.org/botBOT_TOKEN/getUpdates" | python3 -m json.tool
   ```
5. Tìm dòng `"chat": {"id": -100xxxxxxxxx, "title": "...", "type": "supergroup"}`
   - ID group là số có dấu `-` ở trước, VD: `-1003986448291`

> **Lưu ý:** Nếu kết quả trả về `result: []` (rỗng), hãy gửi thêm 1 tin nhắn trong group rồi chạy lại.

### Bước 3: Cài đặt Go

**macOS (Homebrew):**

```bash
brew install go
```

**Ubuntu/Debian:**

```bash
sudo apt install golang-go
```

**Windows:** Tải installer từ [go.dev/dl](https://go.dev/dl/)

Kiểm tra:

```bash
go version
# go version go1.21.x ...
```

### Bước 4: Tải source và build

```bash
# Clone hoặc cd vào thư mục project
cd auto-get-mails

# Tải dependencies
go mod tidy

# Build binary
go build -o uit-bot ./cmd/bot/
```

Sau bước này sẽ có file `uit-bot` trong thư mục hiện tại.

### Bước 5: Chạy thử

```bash
# Chạy trực tiếp (dùng source)
TELEGRAM_BOT_TOKEN=xxxx:yyyy \
TELEGRAM_CHAT_ID=-1003986448291 \
go run ./cmd/bot/

# Hoặc chạy binary đã build
TELEGRAM_BOT_TOKEN=xxxx:yyyy \
TELEGRAM_CHAT_ID=-1003986448291 \
./uit-bot
```

Lần chạy đầu tiên, bot sẽ gửi **tất cả thông báo hiện tại** vào Telegram. Các lần sau chỉ gửi thông báo mới.

### Bước 6: (Tùy chọn) Theo dõi Gmail

Bot có thể đọc email chưa đọc từ **Inbox** và **Spam** của Gmail, gửi kèm tiêu đề + người gửi + nội dung vào Telegram.

**Cách hoạt động:**

- Mỗi chu kỳ (mặc định 5 phút), bot kết nối Gmail qua IMAP
- Tìm tất cả email **chưa đọc** trong Inbox và Spam
- Gửi vào Telegram group (email từ Spam có prefix `💰 [SPAM]`) kèm theo **link để mở trực tiếp email đó trong ứng dụng/trình duyệt Gmail**.
- Sau khi gửi, email được **đánh dấu đã đọc** để không gửi lại

**Yêu cầu:** Tài khoản Gmail phải bật **xác thực 2 bước (2FA)**.

**Cách tạo App Password:**

1. Vào https://myaccount.google.com/security → bật **Xác thực 2 bước** (nếu chưa)
2. Vào https://myaccount.google.com/apppasswords
3. Chọn **Mail** → **Other (Tự đặt tên)**, nhập `UIT Bot`
4. Google tạo mật khẩu **16 ký tự** (VD: `abcd efgh ijkl mnop`) — copy lại
5. Thêm vào `.env`:
   ```bash
   GMAIL_USER=email@gmail.com
   GMAIL_APP_PASSWORD=xxxx
   ```

> **Lưu ý:** Sau khi gửi vào Telegram, email sẽ được **đánh dấu đã đọc** trên Gmail để tránh gửi lại ở chu kỳ sau.

### Bước 7: Chạy nền (daemon)

#### nohup (đơn giản — Linux/macOS)

```bash
# Dùng nohup (đơn giản)
nohup ./uit-bot > bot.log 2>&1 &

# Kiểm tra log
tail -f bot.log

# Dừng bot
pkill uit-bot
```

> **Lưu ý:** nếu `nohup ... &` vẫn bị tắt khi đóng terminal, thêm `disown` (hoá/dừng việc terminal theo dõi tiến trình):
> ```bash
> nohup ./uit-bot > bot.log 2>&1 & disown
> ```

#### tmux (khuyên dùng — chạy nền bền bỉ trên macOS, terminal tắt vẫn chạy)

```bash
brew install tmux
tmux new -s bot
./uit-bot
# Rời khỏi session mà bot vẫn chạy: Ctrl+B rồi nhấn D
# Quay lại session: tmux attach -t bot
# Dừng bot (trong session): Ctrl+C
# Xem danh sách session: tmux ls
```

#### systemd (Linux — chạy tự động khi reboot):

> **Hệ điều hành của bạn là Linux hay macOS?** (`launchd` là bản tương đương cho macOS, tự chạy lại khi reboot — xem bên dưới.)

Tạo file `/etc/systemd/system/uit-bot.service`:

Tạo file `/etc/systemd/system/uit-bot.service`:

```ini
[Unit]
Description=UIT Announcement Bot
After=network.target

[Service]
Type=simple
User=ubuntu
WorkingDirectory=/home/ubuntu/auto-get-mails
ExecStart=/home/ubuntu/auto-get-mails/uit-bot
Environment="TELEGRAM_BOT_TOKEN=your_token_here"
Environment="TELEGRAM_CHAT_ID=your_chat_id_here"
Environment="POLL_INTERVAL=5m"
Environment="STORE_PATH=data/seen.json"
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable uit-bot
sudo systemctl start uit-bot
sudo systemctl status uit-bot
```

#### launchd (macOS — tương đương systemd, tự chạy khi reboot)

Tạo file `~/Library/LaunchAgents/com.uit-bot.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.uit-bot</string>
    <key>ProgramArguments</key>
    <array>
        <string>/Users/your_user/auto-get-mails/uit-bot</string>
    </array>
    <key>WorkingDirectory</key>
    <string>/Users/your_user/auto-get-mails</string>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardOutPath</key>
    <string>/Users/your_user/auto-get-mails/bot.log</string>
    <key>StandardErrorPath</key>
    <string>/Users/your_user/auto-get-mails/bot.log</string>
</dict>
</plist>
```

```bash
# Nạp và chạy
launchctl load ~/Library/LaunchAgents/com.uit-bot.plist

# Dừng và gỡ bỏ
launchctl unload ~/Library/LaunchAgents/com.uit-bot.plist

# Xem trạng thái
launchctl list | grep uit-bot
```

## Cấu hình (Biến môi trường)

| Biến                 | Bắt buộc | Mặc định         | Mô tả                                                    |
| -------------------- | -------- | ---------------- | -------------------------------------------------------- |
| `TELEGRAM_BOT_TOKEN` | ✅       | —                | Token bot từ BotFather                                   |
| `TELEGRAM_CHAT_ID`   | ✅       | —                | ID group/cá nhân để gửi tin                              |
| `POLL_INTERVAL`      | ❌       | `5m`             | Thời gian giữa các lần kiểm tra (VD: `10m`, `30s`, `1h`) |
| `STORE_PATH`         | ❌       | `data/seen.json` | Nơi lưu danh sách ID đã gửi                              |
| `GMAIL_USER`         | ❌       | —                | Địa chỉ Gmail (để bật tính năng đọc email)               |
| `GMAIL_APP_PASSWORD` | ❌       | —                | Mật khẩu ứng dụng Gmail (App Password)                   |

Hoặc dùng file `.env`:

```bash
cp .env.example .env
# Sửa .env với token và chat ID của bạn
source .env && ./uit-bot
```

## Cấu trúc project

```
auto-get-mails/
├── cmd/bot/main.go           # Entry point, vòng lặp chính
├── internal/
│   ├── scraper/scraper.go    # Fetch & parse HTML
│   ├── email/reader.go       # Đọc email Gmail qua IMAP
│   ├── notifier/telegram.go  # Gửi Telegram message
│   └── store/store.go        # Quản lý trạng thái đã gửi
├── data/
│   └── seen.json             # (Tự tạo) ID các thông báo đã gửi
├── .env.example              # File cấu hình mẫu
├── go.mod / go.sum
├── uit-bot                   # Binary đã build
└── README.md
```

## Xử lý sự cố

**Bot không gửi tin nhắn:**

- Kiểm tra token đúng chưa — thử: `curl -s "https://api.telegram.org/botTOKEN/getMe"`
- Kiểm tra bot đã được thêm vào group chưa
- Kiểm tra chat ID đúng chưa (nhất là dấu `-` ở trước ID group)

**Không fetch được trang:**

- Kiểm tra kết nối internet: `curl -s https://sdh.uit.edu.vn/thong-bao-chung | head -5`
- Trang có thể thay đổi cấu trúc HTML — cần cập nhật `internal/scraper/scraper.go`

**Email không gửi được:**

- Kiểm tra `GMAIL_USER` và `GMAIL_APP_PASSWORD` trong `.env`
- App Password có chứa khoảng trắng thì giữ nguyên (VD: `abcd efgh ijkl mnop`)
- Đảm bảo tài khoản đã bật 2FA tại https://myaccount.google.com/security
- Nếu Gmail báo "login failed", hãy vào https://myaccount.google.com/apppasswords tạo lại mật khẩu mới
