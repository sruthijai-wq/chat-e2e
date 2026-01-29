# Chat E2E - Real-Time Chat with Voting System

A real-time multi-user chat application with integrated voting system, built with Go Fiber and WebSockets.

## Features

- 🎭 **Nickname Generation**: Fun, deterministic nicknames for privacy
- 💬 **Real-time Chat**: WebSocket-based instant messaging
- 🗳️ **Voting System**: Automatic voting after chat period
- 👥 **5-User Lobbies**: Exactly 5 users per session
- 🔄 **Reconnection Support**: Rejoin with full message history
- 📝 **Message Persistence**: Redis-backed chat history

---

## Prerequisites

Before running this project, ensure you have the following installed:

### 1. Go (1.21 or higher)

**macOS:**
```bash
# Using Homebrew
brew install go

# Verify installation
go version
```

**Linux (Ubuntu/Debian):**
```bash
# Download and install
wget https://go.dev/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz

# Add to PATH (add to ~/.bashrc or ~/.zshrc)
export PATH=$PATH:/usr/local/go/bin

# Verify installation
go version
```

**Windows:**
- Download installer from: https://go.dev/dl/
- Run the MSI installer
- Verify: `go version` in Command Prompt

### 2. Redis

**macOS:**
```bash
# Using Homebrew
brew install redis

# Start Redis
brew services start redis

# Or run in foreground
redis-server
```

**Linux (Ubuntu/Debian):**
```bash
# Install
sudo apt update
sudo apt install redis-server

# Start Redis
sudo systemctl start redis-server

# Enable auto-start on boot
sudo systemctl enable redis-server

# Check status
sudo systemctl status redis-server
```

**Windows:**
```bash
# Using WSL2 (recommended)
wsl --install
# Then follow Linux instructions

# Or download Redis for Windows from:
# https://github.com/microsoftarchive/redis/releases
```

---

## Installation & Setup

### 1. Clone the Repository (if not already done)

```bash
cd /Users/workspace/ai-among-us/chat-e2e
```

### 2. Install Go Dependencies

```bash
go mod download
```

This will install:
- Fiber web framework (v2.52.10)
- WebSocket library (gofiber/websocket/v2)
- Redis client (go-redis/v9)

### 3. Verify Redis is Running

```bash
# Test Redis connection
redis-cli ping
# Should return: PONG
```

If not running:
```bash
# macOS
brew services start redis

# Linux
sudo systemctl start redis-server

# Manual start
redis-server
```

---

## Running the Application

### Method 1: Using `go run` (Development)

```bash
cd /Users/workspace/ai-among-us/chat-e2e
go run main.go
```

### Method 2: Build and Run (Production)

```bash
# Build the binary
go build -o chat-server

# Run the binary
./chat-server
```

### Expected Output

You should see:
```
✅ Connected to Redis successfully
🚀 Fiber server starting on http://localhost:8080
```

---

## Accessing the Application

Once the server is running:

1. **Open your browser** and navigate to:
   ```
   http://localhost:8080
   ```

2. **Open multiple tabs/windows** (up to 5) to simulate multiple users

3. **Enter different email addresses** in each tab:
   - `alice@example.com`
   - `bob@example.com`
   - `charlie@example.com`
   - `diana@example.com`
   - `eve@example.com`

4. **Join the lobby** - Each user will get a fun nickname like "Swift Eagle" or "Brave Wolf"

5. **Wait for all 5 users** to join

6. **Chat for 2 minutes** - The session starts automatically

7. **Vote** - After 2 minutes, voting UI appears

8. **See results** - Winner announced after 1 minute or when all vote

---

## Testing the Application

### Test Scenario 1: Basic Flow

1. Open 5 browser tabs
2. Login with different emails in each tab
3. Observe nicknames generated (e.g., "Swift Eagle")
4. Chat in the lobby
5. Wait for voting to start
6. Cast votes
7. See winner announcement

### Test Scenario 2: Reconnection

1. Login with `alice@example.com`
2. Close the browser tab
3. Re-open and login with same email
4. Verify you see all previous messages

### Test Scenario 3: Multiple Sessions

1. Complete a full session (login → chat → vote → results)
2. Wait for lobby to close (5 seconds after results)
3. Refresh and start a new session

---

## Configuration

All configuration is in `config/config.go`:

```go
const (
    MaxUsersPerLobby = 5              // Users per lobby
    ServerPort       = ":8080"        // Server port
    RedisAddr        = "localhost:6379" // Redis address
    RedisDB          = 0              // Redis database
)
```

To change settings, edit this file and rebuild.

---

## Project Structure

```
chat-e2e/
├── main.go                    # Application entry point
├── go.mod                     # Go dependencies
├── config/
│   └── config.go             # Configuration constants
├── models/
│   ├── user.go               # User with Nickname
│   ├── message.go            # Message types
│   └── lobby.go              # Lobby management
├── handlers/
│   ├── auth_handler.go       # Login + nickname generation
│   ├── status_handler.go     # Lobby status
│   └── ws_handler.go         # WebSocket handling
├── services/
│   ├── lobby_service.go      # Lobby & voting logic
│   └── redis_service.go      # Message persistence
├── controllers/
│   └── response_controller.go # HTTP responses
├── middleware/
│   └── cors.go               # CORS handling
├── utils/
│   └── nickname.go           # Nickname generation
└── static/
    └── index.html            # Frontend SPA
```

---

## API Endpoints

### HTTP Endpoints

**POST /api/login**
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com"}'
```

Response:
```json
{
  "success": true,
  "message": "User registered successfully",
  "lobby_id": "lobby-1768424871",
  "email": "alice@example.com",
  "nickname": "Swift Eagle"
}
```

**GET /api/status**
```bash
curl http://localhost:8080/api/status
```

Response:
```json
{
  "current_users": 3,
  "max_users": 5,
  "lobby_id": "lobby-1768424871",
  "users": ["alice@example.com", "bob@example.com", "charlie@example.com"]
}
```

### WebSocket Endpoint

**ws://localhost:8080/ws?email={email}&lobby_id={lobby_id}**

---

## Troubleshooting

### Issue: "Failed to connect to Redis"

**Solution:**
```bash
# Check if Redis is running
redis-cli ping

# If not running, start it
brew services start redis        # macOS
sudo systemctl start redis-server # Linux
redis-server                     # Manual
```

### Issue: "Port 8080 already in use"

**Solution:**
```bash
# Find process using port 8080
lsof -i :8080

# Kill the process
kill -9 <PID>

# Or change port in config/config.go
ServerPort = ":8081"
```

### Issue: "go: command not found"

**Solution:**
Install Go following the Prerequisites section above.

### Issue: Build errors

**Solution:**
```bash
# Clean module cache
go clean -modcache

# Re-download dependencies
go mod download

# Verify go.mod
go mod tidy
```

### Issue: WebSocket won't connect

**Solution:**
1. Check browser console for errors
2. Verify server is running (check terminal logs)
3. Ensure you logged in first via HTTP POST
4. Try incognito/private mode to clear cache

---

## Development Tips

### Running with Auto-Reload

Install `air` for live reload during development:
```bash
# Install air
go install github.com/cosmtrek/air@latest

# Run with auto-reload
air
```

### Viewing Logs

Server logs show emojis for easy reading:
- 📧 Login events
- 🎭 Nickname generation
- 🔌 WebSocket connections
- 💬 Chat messages
- 🗳️ Voting events
- ✅ Success operations
- ❌ Errors

### Checking Redis Data

```bash
# Connect to Redis CLI
redis-cli

# View all keys
KEYS *

# View user-lobby mappings
GET user:lobby:alice@example.com

# View lobby users
HGETALL lobby:lobby-1768424871:users

# View chat messages
LRANGE chat:lobby:lobby-1768424871:messages 0 -1

# Clear all data (caution!)
FLUSHALL
```

---

## Performance

**Current Capacity:**
- Max users per lobby: 5
- Max concurrent lobbies: 1 (Phase 1)
- WebSocket connections: 5 active
- Message buffer: 256 messages per client
- Message broadcast latency: < 10ms

---

## Future Enhancements

- [ ] Multiple concurrent lobbies
- [ ] Redis-based lobby persistence
- [ ] JWT authentication
- [ ] Rate limiting
- [ ] PostgreSQL for user profiles
- [ ] Docker deployment
- [ ] Kubernetes scaling

---

## Documentation

For detailed documentation, see:
- `ARCHITECTURE.md` - System architecture
- `API_DOCUMENTATION.md` - Complete API reference
- `GO_CONCEPTS.md` - Go & Fiber concepts

---

## Support

For issues or questions:
1. Check the Troubleshooting section
2. Review server logs
3. Check browser console
4. Verify Redis is running

---

## License

MIT License - See LICENSE file for details

---

## Quick Start (TL;DR)

```bash
# 1. Install prerequisites
brew install go redis        # macOS
brew services start redis

# 2. Install dependencies
cd /Users/workspace/ai-among-us/chat-e2e
go mod download

# 3. Run the server
go run main.go

# 4. Open browser
open http://localhost:8080

# 5. Test with 5 tabs, different emails
# Enjoy chatting with fun nicknames! 🎉
```
