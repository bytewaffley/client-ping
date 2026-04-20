# Go-Notion Contact Bridge

![Version](https://img.shields.io/github/v/release/bytewaffley/client-ping)
![License](https://img.shields.io/github/license/bytewaffley/client-ping)
![Issues](https://img.shields.io/github/issues/bytewaffley/client-ping)
![Pull Requests](https://img.shields.io/github/issues-pr/bytewaffley/client-ping)
![Last Commit](https://img.shields.io/github/last-commit/bytewaffley/client-ping)
![Go Version](https://img.shields.io/github/go-mod/go-version/bytewaffley/client-ping)
![Code Size](https://img.shields.io/github/languages/code-size/bytewaffley/client-ping)
![Contributors](https://img.shields.io/github/contributors/bytewaffley/client-ping)
[![Follow @wafley](https://img.shields.io/badge/Follow-%40wafley-blue?style=social&logo=github)](https://github.com/wafley)

**Go-Notion Contact Bridge** (Internal Project: _Client Ping_) is an efficient third-party API service designed to handle contact forms on portfolio or static websites. This service bridges frontend submissions directly to a Notion database asynchronously using a robust concurrency system.

---

## Why This Exists

Built to solve a simple problem:
**handle contact forms without relying on paid services or slowing down the frontend.**

- No third-party form services (self-hosted)
- Notion as a centralized inbox
- Instant response to users (non-blocking API)

---

## API

### `POST /api/contact`

Submit a contact message.

**Request Body**

```json
{
    "name": "Wafley",
    "email": "wafley@example.com",
    "message": "Hello, I'm interested in collaborating on a Go project!"
}
```

**Responses**

- `202 Accepted` → queued successfully
- `422 Unprocessable Entity` → missing fields
- `400 Bad Request` → invalid JSON

---

## Architecture

- **Go (Golang)**
- **Clean Architecture**
- **Worker Pool (Goroutines + Channels)**
- **Notion API Integration**

### How It Works

1. Request hits the API
2. Data is pushed into a **buffered channel**
3. API responds immediately (`202`)
4. Workers process and send data to Notion in parallel

No blocking. No waiting. No degraded UX.

---

## Project Structure

```text
.
├── cmd/api/        # Entry point
├── internal/
│   ├── app/        # Worker & dispatcher logic
│   ├── handler/    # HTTP layer & validation
│   ├── model/      # Data structures
│   └── service/    # Notion integration
└── logs/           # Logs & error tracking
```

---

## Getting Started

```bash
git clone https://github.com/wafley/client-ping.git
cd client-ping
```

Copy `.env.example` to `.env` and fill in your credentials::

```env
PORT=3030
NOTION_TOKEN=your_secret_token
NOTION_DATABASE_ID=your_db_id
```

Run:

```bash
go run cmd/api/main.go
```

---

## Testing

```bash
go test -v -cover ./...
```

~90% coverage including concurrency and external API mocking.

---

## Support & Feedback

- **Report bugs or request features**: open an issue on GitHub → [issues](https://github.com/<your-username>/gh-art/issues)
- **Discuss ideas and roadmap**: GitHub Discussions (if enabled) → [discussions](https://github.com/<your-username>/gh-art/discussions)

---

Created with ❤️ by [wafley](https://github.com/wafley/)
