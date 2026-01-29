# API and WebSocket Documentation

## Table of Contents
1. [Overview](#overview)
2. [HTTP REST API](#http-rest-api)
3. [WebSocket API](#websocket-api)
4. [Message Types Reference](#message-types-reference)
5. [Error Codes](#error-codes)
6. [Complete Examples](#complete-examples)

---

## Overview

**Base URL:** `http://localhost:8080`  
**WebSocket URL:** Provided by backend in login response (environment-flexible)  
**Protocol:** HTTP/1.1, WebSocket  
**Data Format:** JSON  
**Authentication:** Email-based (no password in Phase 1)

### Key Features
- Backend-controlled WebSocket endpoint (dynamic URL generation)
- Nickname-based user display (not emails)
- Real-time bidirectional communication
- No polling (WebSocket-only after login)

---

## HTTP REST API

### Common Headers

```
Content-Type: application/json
Access-Control-Allow-Origin: *
```

---

### 1. User Login / Registration

**Endpoint:** `POST /api/login`

**Description:** Register a new user or reconnect an existing user. Backend generates random nickname and provides WebSocket endpoint dynamically.

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
```json
{
  "email": "user@example.com"
}
```

**Field Validation:**
| Field | Type | Required | Validation |
|-------|------|----------|------------|
| email | string | Yes | Non-empty, basic format check |

---

#### Success Response - New User (200 OK)

```json
{
  "success": true,
  "message": "User registered successfully",
  "lobby_id": "lobby-1768493289",
  "email": "user@example.com",
  "nickname": "SwiftTiger",
  "websocket_endpoint": "ws://localhost:8080/ws?email=user%40example.com&lobby_id=lobby-1768493289"
}
```

**Response Fields:**
| Field | Type | Description |
|-------|------|-------------|
| success | boolean | Always true for success |
| message | string | Human-readable status |
| lobby_id | string | Assigned lobby identifier |
| email | string | User's email (internal ID) |
| nickname | string | Random generated nickname (display name) |
| websocket_endpoint | string | Full WebSocket URL to connect to |

**Nickname Examples:**
- `SwiftTiger`
- `MightyDragon`
- `GoldenEagle`
- `SilentWolf`
- `BravePhoenix`

---

#### Success Response - Reconnection (200 OK)

```json
{
  "success": true,
  "message": "Reconnecting to your lobby. You'll see all previous messages.",
  "lobby_id": "lobby-1768493289",
  "email": "user@example.com",
  "nickname": "SwiftTiger",
  "websocket_endpoint": "ws://localhost:8080/ws?email=user%40example.com&lobby_id=lobby-1768493289"
}
```

**Note:** User retains the same nickname from their original registration.

---

#### Error Response - Lobby Full (503 Service Unavailable)

```json
{
  "success": false,
  "message": "Lobby is full. Please wait."
}
```

**When:** 5 users already in lobby, 6th user attempts to join.

---

#### Error Response - Session In Progress (503 Service Unavailable)

```json
{
  "success": false,
  "message": "A chat session is currently in progress. Please wait."
}
```

**When:** Lobby exists and is full, user not previously in that lobby.

---

#### Error Response - Lobby Closed (403 Forbidden)

```json
{
  "success": false,
  "message": "This lobby session has ended. Please refresh to join a new session."
}
```

**When:** User tries to rejoin a lobby that has completed voting and closed.

---

#### Error Response - Invalid Email (400 Bad Request)

```json
{
  "success": false,
  "message": "Email is required"
}
```

**When:** Request body missing or email field empty.

---

#### Error Response - Invalid JSON (400 Bad Request)

```json
{
  "success": false,
  "message": "Invalid request body"
}
```

**When:** Request body is not valid JSON.

---

### 2. Serve Static Files

**Endpoint:** `GET /`

**Description:** Serves the single-page application (index.html)

**Response:** HTML document

**No authentication required.**

---

### Removed Endpoints

#### ❌ `GET /api/status` - REMOVED

**Reason:** Redundant with WebSocket `user_joined` messages. Login → WebSocket connection is instant, so pre-login status check is unnecessary.

---

## WebSocket API

### Connection

#### Connection URL

**Provided by backend in login response:**

```json
{
  "websocket_endpoint": "ws://localhost:8080/ws?email=user%40example.com&lobby_id=lobby-1768493289"
}
```

**Frontend usage:**
```javascript
const ws = new WebSocket(data.websocket_endpoint);
```

**Benefits:**
- ✅ No hardcoded URLs in frontend
- ✅ Easy environment switching (dev/staging/prod)
- ✅ Supports wss:// in production
- ✅ Backend controls routing

---

#### Query Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| email | string | Yes | User's email (URL encoded) |
| lobby_id | string | Yes | Lobby ID from login response |

---

#### Connection Validation

Backend validates:
1. Email and lobby_id are present
2. User exists in specified lobby
3. Lobby is not closed

**If validation fails:** WebSocket closes immediately with code 1000.

---

### WebSocket Events

#### 1. Connection Open

```javascript
ws.onopen = () => {
    console.log('✅ WebSocket connection opened');
};
```

**Backend actions:**
1. Creates Client struct with email, nickname, connection
2. Starts WritePump goroutine
3. Registers client with LobbyService
4. Starts ReadPump (blocking)

---

#### 2. Receive Message

```javascript
ws.onmessage = (event) => {
    const message = JSON.parse(event.data);
    console.log('📨 Received:', message);
};
```

**Message format:** See [Message Types Reference](#message-types-reference)

---

#### 3. Send Message

```javascript
ws.send(JSON.stringify({
    type: "message",
    content: "Hello everyone!",
    timestamp: new Date().toISOString()
}));
```

**Backend adds:**
- `username` (email)
- `nickname` (display name)
- `lobby_id`

---

#### 4. Connection Error

```javascript
ws.onerror = (error) => {
    console.error('❌ WebSocket error:', error);
};
```

---

#### 5. Connection Close

```javascript
ws.onclose = (event) => {
    console.log('🔌 WebSocket closed', event.code, event.reason);
};
```

**Close codes:**
| Code | Meaning |
|------|---------|
| 1000 | Normal closure |
| 1001 | Going away (client closed tab) |
| 1006 | Abnormal closure (network issue) |

**Backend actions on close:**
1. Unregister client from LobbyService
2. Mark user as inactive
3. Broadcast `user_left` to other clients
4. Clean up resources

---

## Message Types Reference

### Base Message Structure

All messages follow this structure:

```typescript
{
  type: "message" | "system_action" | "vote",
  system_action?: "welcome" | "user_joined" | "user_left" | "voting_start" | "voting_status" | "voting_result" | "error",
  username?: string,        // Email (backend internal)
  nickname?: string,        // Display name (shown to users)
  content: string,
  lobby_id: string,
  user_count?: number,
  max_users?: number,
  user_list?: string[],     // Emails (backend internal)
  nickname_list?: string[], // Display names (shown to users)
  timestamp: string,        // ISO 8601 format
  voted_for_nickname?: string,
  votes_count?: number,
  winner?: string,          // Nickname
  winner_votes?: number
}
```

---

### 1. Chat Messages

#### Outgoing (Client → Server)

```json
{
  "type": "message",
  "content": "Hello everyone!",
  "timestamp": "2026-01-15T10:00:00Z"
}
```

**Backend adds:** `username`, `nickname`, `lobby_id`

---

#### Incoming (Server → Client)

```json
{
  "type": "message",
  "username": "user@example.com",
  "nickname": "SwiftTiger",
  "content": "Hello everyone!",
  "lobby_id": "lobby-1768493289",
  "timestamp": "2026-01-15T10:00:00Z"
}
```

**Frontend displays:** Only the `nickname` (not email)

---

### 2. System Action Messages

#### Welcome Message

Sent to new client immediately after connection.

```json
{
  "type": "system_action",
  "system_action": "welcome",
  "content": "Welcome, SwiftTiger! 🎉",
  "lobby_id": "lobby-1768493289",
  "user_count": 1,
  "max_users": 5,
  "user_list": ["user@example.com"],
  "nickname_list": ["SwiftTiger"],
  "timestamp": "2026-01-15T10:00:00Z"
}
```

**Trigger:** Client successfully registers with LobbyService  
**Recipient:** Single client (not broadcast)

---

#### User Joined

Broadcast to all clients when new user connects.

```json
{
  "type": "system_action",
  "system_action": "user_joined",
  "username": "user2@example.com",
  "nickname": "MightyDragon",
  "content": "MightyDragon joined the chat",
  "lobby_id": "lobby-1768493289",
  "user_count": 2,
  "max_users": 5,
  "user_list": ["user@example.com", "user2@example.com"],
  "nickname_list": ["SwiftTiger", "MightyDragon"],
  "timestamp": "2026-01-15T10:00:05Z"
}
```

**Trigger:** New client registers OR reconnects  
**Recipients:** All clients in lobby

---

#### User Left

Broadcast when user disconnects.

```json
{
  "type": "system_action",
  "system_action": "user_left",
  "username": "user@example.com",
  "nickname": "SwiftTiger",
  "content": "SwiftTiger left the chat",
  "lobby_id": "lobby-1768493289",
  "user_count": 4,
  "max_users": 5,
  "user_list": ["user2@example.com", "user3@example.com", "user4@example.com", "user5@example.com"],
  "nickname_list": ["MightyDragon", "GoldenEagle", "SilentWolf", "BravePhoenix"],
  "timestamp": "2026-01-15T10:10:00Z"
}
```

**Trigger:** WebSocket connection closes  
**Recipients:** All remaining clients in lobby

---

### 3. Voting Messages

#### Voting Start

Sent 2 minutes after 5th user connects.

```json
{
  "type": "system_action",
  "system_action": "voting_start",
  "content": "Voting has started! Cast your vote.",
  "lobby_id": "lobby-1768493289",
  "user_list": [
    "first@example.com",
    "second@example.com",
    "third@example.com",
    "fourth@example.com",
    "fifth@example.com"
  ],
  "nickname_list": [
    "SwiftTiger",
    "MightyDragon",
    "GoldenEagle",
    "SilentWolf",
    "BravePhoenix"
  ],
  "timestamp": "2026-01-15T10:02:00Z"
}
```

**Trigger:** 2-minute timer expires  
**Recipients:** All clients in lobby  
**Frontend action:** Show voting UI with nicknames (excluding self)

---

#### Cast Vote (Client → Server)

```json
{
  "type": "vote",
  "voted_for_nickname": "MightyDragon",
  "timestamp": "2026-01-15T10:02:15Z"
}
```

**Important:** 
- Send **nickname**, not email
- Backend converts nickname → email internally
- Can only vote once
- Cannot vote for yourself

---

#### Voting Status

Broadcast after each vote is cast.

```json
{
  "type": "system_action",
  "system_action": "voting_status",
  "content": "3/5 users have voted",
  "lobby_id": "lobby-1768493289",
  "votes_count": 3,
  "max_users": 5,
  "timestamp": "2026-01-15T10:02:30Z"
}
```

**Trigger:** User casts valid vote  
**Recipients:** All clients in lobby  
**Note:** Does not reveal who voted for whom

---

#### Voting Result

Sent when all users vote OR 1-minute timeout expires.

**Single Winner:**
```json
{
  "type": "system_action",
  "system_action": "voting_result",
  "content": "🎉 SwiftTiger is the winner with 0 votes!",
  "lobby_id": "lobby-1768493289",
  "winner": "SwiftTiger",
  "winner_votes": 0,
  "user_list": ["SwiftTiger"],
  "user_count": 1,
  "timestamp": "2026-01-15T10:03:00Z"
}
```

**Tie (Multiple Winners):**
```json
{
  "type": "system_action",
  "system_action": "voting_result",
  "content": "🎉 It's a tie! SwiftTiger and GoldenEagle are the winners with 1 vote each!",
  "lobby_id": "lobby-1768493289",
  "winner": "SwiftTiger",
  "winner_votes": 1,
  "user_list": ["SwiftTiger", "GoldenEagle"],
  "user_count": 2,
  "timestamp": "2026-01-15T10:03:00Z"
}
```

**Trigger:** All voted OR 1-minute timeout  
**Recipients:** All clients in lobby  
**Followed by:** Automatic lobby closure after 5 seconds

---

### 4. Error Messages

#### Vote Failed

Sent to individual client if vote rejected.

```json
{
  "type": "system_action",
  "system_action": "error",
  "content": "Vote failed. You may have already voted or voting hasn't started.",
  "lobby_id": "lobby-1768493289",
  "timestamp": "2026-01-15T10:02:45Z"
}
```

**Possible reasons:**
- Already voted
- Voting not started yet
- Invalid nickname
- Tried to vote for self

---

## Error Codes

### HTTP Status Codes

| Code | Status | When |
|------|--------|------|
| 200 | OK | Successful request |
| 400 | Bad Request | Invalid JSON or missing email |
| 403 | Forbidden | Lobby is closed, cannot rejoin |
| 426 | Upgrade Required | WebSocket upgrade expected but not provided |
| 503 | Service Unavailable | Lobby full or session in progress |

---

### WebSocket Close Codes

| Code | Description | Reason |
|------|-------------|--------|
| 1000 | Normal Closure | Intentional disconnect (lobby closed) |
| 1001 | Going Away | Client closed browser tab |
| 1006 | Abnormal Closure | Network issue, no close frame sent |
| 1011 | Internal Error | Server error during processing |

---

## Complete Examples

### Example 1: Full User Flow (New User)

#### Step 1: Login

**Request:**
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"first@example.com"}'
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "User registered successfully",
  "lobby_id": "lobby-1768493289",
  "email": "first@example.com",
  "nickname": "SwiftTiger",
  "websocket_endpoint": "ws://localhost:8080/ws?email=first%40example.com&lobby_id=lobby-1768493289"
}
```

---

#### Step 2: Connect WebSocket

**JavaScript:**
```javascript
const data = /* login response */;
const ws = new WebSocket(data.websocket_endpoint);

ws.onopen = () => console.log('Connected');
ws.onmessage = (event) => {
  const msg = JSON.parse(event.data);
  console.log('Received:', msg);
};
```

---

#### Step 3: Receive Welcome Message

**Server → Client:**
```json
{
  "type": "system_action",
  "system_action": "welcome",
  "content": "Welcome, SwiftTiger! 🎉",
  "user_count": 1,
  "max_users": 5,
  "nickname_list": ["SwiftTiger"]
}
```

---

#### Step 4: Another User Joins

**Server → All Clients:**
```json
{
  "type": "system_action",
  "system_action": "user_joined",
  "nickname": "MightyDragon",
  "content": "MightyDragon joined the chat",
  "user_count": 2,
  "nickname_list": ["SwiftTiger", "MightyDragon"]
}
```

---

#### Step 5: Send Chat Message

**Client → Server:**
```javascript
ws.send(JSON.stringify({
  type: "message",
  content: "Hello!",
  timestamp: new Date().toISOString()
}));
```

---

#### Step 6: Receive Broadcast

**Server → All Clients:**
```json
{
  "type": "message",
  "nickname": "SwiftTiger",
  "content": "Hello!",
  "lobby_id": "lobby-1768493289",
  "timestamp": "2026-01-15T10:00:30Z"
}
```

---

### Example 2: Reconnection Flow

#### Step 1: User Disconnects

**Reason:** Browser closed or network issue

**Server logs:**
```
👋 Client disconnected: first@example.com (SwiftTiger) (4/5 remaining)
```

**Broadcast to others:**
```json
{
  "type": "system_action",
  "system_action": "user_left",
  "nickname": "SwiftTiger",
  "content": "SwiftTiger left the chat",
  "user_count": 4
}
```

---

#### Step 2: User Reopens Browser

**Request:**
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"first@example.com"}'
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Reconnecting to your lobby. You'll see all previous messages.",
  "lobby_id": "lobby-1768493289",
  "email": "first@example.com",
  "nickname": "SwiftTiger",
  "websocket_endpoint": "ws://localhost:8080/ws?email=first%40example.com&lobby_id=lobby-1768493289"
}
```

**Note:** Same nickname retained!

---

#### Step 3: Reconnect WebSocket

Receives:
1. Welcome message
2. **Full message history** from Redis
3. User joined broadcast to others

---

### Example 3: Complete Voting Flow

#### Step 1: Voting Starts (After 2 minutes)

**Server → All Clients:**
```json
{
  "type": "system_action",
  "system_action": "voting_start",
  "content": "Voting has started! Cast your vote.",
  "nickname_list": [
    "SwiftTiger",
    "MightyDragon",
    "GoldenEagle",
    "SilentWolf",
    "BravePhoenix"
  ]
}
```

---

#### Step 2: User Casts Vote

**Client → Server:**
```javascript
ws.send(JSON.stringify({
  type: "vote",
  voted_for_nickname: "GoldenEagle",
  timestamp: new Date().toISOString()
}));
```

---

#### Step 3: Voting Status Updates

**After 1st vote:**
```json
{
  "type": "system_action",
  "system_action": "voting_status",
  "content": "1/5 users have voted",
  "votes_count": 1,
  "max_users": 5
}
```

**After 2nd vote:**
```json
{
  "content": "2/5 users have voted",
  "votes_count": 2
}
```

**...continues until all vote or timeout**

---

#### Step 4: Winner Announcement

**Scenario:** SwiftTiger gets 0 votes (least)

**Server → All Clients:**
```json
{
  "type": "system_action",
  "system_action": "voting_result",
  "content": "🎉 SwiftTiger is the winner with 0 votes!",
  "winner": "SwiftTiger",
  "winner_votes": 0
}
```

---

#### Step 5: Automatic Disconnection

**After 5 seconds:**
- Server closes all WebSocket connections
- Lobby marked as closed
- Lobby deleted from memory

**WebSocket event:**
```javascript
ws.onclose = (event) => {
  console.log('Game ended, disconnected');
  // event.code === 1000 (Normal Closure)
};
```

---

### Example 4: Error Handling

#### Scenario 1: User Tries to Vote Twice

**First vote (Success):**
```javascript
ws.send(JSON.stringify({
  type: "vote",
  voted_for_nickname: "MightyDragon"
}));
// Status update broadcast: "1/5 users have voted"
```

**Second vote (Error):**
```javascript
ws.send(JSON.stringify({
  type: "vote",
  voted_for_nickname: "GoldenEagle"
}));
```

**Server → This Client Only:**
```json
{
  "type": "system_action",
  "system_action": "error",
  "content": "Vote failed. You may have already voted or voting hasn't started."
}
```

---

#### Scenario 2: 6th User Tries to Join

**Request:**
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"sixth@example.com"}'
```

**Response (503 Service Unavailable):**
```json
{
  "success": false,
  "message": "Lobby is full. Please wait."
}
```

---

#### Scenario 3: User Tries to Rejoin Closed Lobby

**Request:**
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"first@example.com"}'
```

**Response (403 Forbidden):**
```json
{
  "success": false,
  "message": "This lobby session has ended. Please refresh to join a new session."
}
```

---

## Testing with Tools

### Using curl

```bash
# Login
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com"}'

# Pretty print JSON
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com"}' | jq
```

---

### Using websocat (WebSocket CLI)

```bash
# Install
brew install websocat  # macOS
cargo install websocat  # Rust

# Connect (use endpoint from login response)
websocat "ws://localhost:8080/ws?email=test@example.com&lobby_id=lobby-123"

# Send message (type and press Enter)
{"type":"message","content":"Hello!","timestamp":"2026-01-15T10:00:00Z"}
```

---

### Using Browser Console

```javascript
// Login
fetch('http://localhost:8080/api/login', {
  method: 'POST',
  headers: {'Content-Type': 'application/json'},
  body: JSON.stringify({email: 'test@example.com'})
})
.then(r => r.json())
.then(data => {
  console.log('Login:', data);
  
  // Connect WebSocket
  const ws = new WebSocket(data.websocket_endpoint);
  ws.onmessage = (e) => console.log('Received:', JSON.parse(e.data));
  ws.onopen = () => console.log('Connected');
  
  // Send message
  setTimeout(() => {
    ws.send(JSON.stringify({
      type: 'message',
      content: 'Hello from console!',
      timestamp: new Date().toISOString()
    }));
  }, 2000);
});
```

---

## Best Practices

### 1. Always Use Backend-Provided WebSocket URL

```javascript
// ✅ Good: Use dynamic endpoint
const data = await loginResponse.json();
const ws = new WebSocket(data.websocket_endpoint);

// ❌ Bad: Hardcoded URL
const ws = new WebSocket('ws://localhost:8080/ws?...');
```

---

### 2. Handle All WebSocket Events

```javascript
ws.onopen = () => console.log('Connected');
ws.onclose = () => console.log('Disconnected');
ws.onerror = (err) => console.error('Error:', err);
ws.onmessage = (event) => handleMessage(JSON.parse(event.data));
```

---

### 3. Validate Messages Before Sending

```javascript
function sendMessage(content) {
  if (!content || !ws || ws.readyState !== WebSocket.OPEN) {
    console.error('Cannot send message');
    return;
  }
  
  ws.send(JSON.stringify({
    type: 'message',
    content: content.trim(),
    timestamp: new Date().toISOString()
  }));
}
```

---

### 4. Display Nicknames, Not Emails

```javascript
// ✅ Good: Show nickname
function displayMessage(msg) {
  const sender = msg.nickname || 'Unknown';
  console.log(`${sender}: ${msg.content}`);
}

// ❌ Bad: Show email
function displayMessage(msg) {
  const sender = msg.username;  // email
  console.log(`${sender}: ${msg.content}`);
}
```

---

### 5. Handle Vote Submission Properly

```javascript
let hasVoted = false;
let selectedNickname = null;

function submitVote() {
  if (hasVoted || !selectedNickname) return;
  
  ws.send(JSON.stringify({
    type: 'vote',
    voted_for_nickname: selectedNickname,  // Send nickname, not email!
    timestamp: new Date().toISOString()
  }));
  
  hasVoted = true;  // Prevent double voting
  disableVotingUI();
}
```

---

## Rate Limits

**Current:** None (Phase 1)

**Future (Phase 2):**
| Endpoint | Limit | Window |
|----------|-------|--------|
| POST /api/login | 10 requests | Per minute per IP |
| WebSocket messages | 100 messages | Per minute per user |

---

## Changelog

### v1.0.0 (Current)
- ✅ Backend-provided WebSocket endpoint
- ✅ Nickname-based user display
- ✅ Removed `/api/status` endpoint (redundant)
- ✅ Removed `status_update` system action
- ✅ Nickname-based voting
- ✅ Immediate winner announcement when all vote
- ✅ Automatic lobby closure

### v0.1.0 (Previous)
- ✅ Email-based display
- ✅ Hardcoded WebSocket URL
- ✅ Status polling
- ✅ Email-based voting

---

## Support & Troubleshooting

### Get Server Logs
```bash
go run main.go
# Look for emoji indicators:
# 📧 Login events
# 🔌 WebSocket events
# 📨 Message events
# 🗳️ Voting events
# ❌ Errors
```

### Check Redis Data
```bash
redis-cli
> KEYS chat:lobby:*
> LRANGE chat:lobby:1768493289:messages 0 -1
```

### Browser Console Debugging
```javascript
// Check WebSocket state
console.log(ws.readyState);
// 0: CONNECTING, 1: OPEN, 2: CLOSING, 3: CLOSED

// Check stored data
console.log('Email:', userEmail);
console.log('Nickname:', userNickname);
console.log('Lobby:', lobbyID);
console.log('WS Endpoint:', websocketEndpoint);
```

---

## Security Notes

### Current Implementation (Phase 1)
- ⚠️ No password authentication
- ⚠️ CORS open to all origins
- ⚠️ No rate limiting
- ⚠️ HTTP/WS (not HTTPS/WSS)

### For Production
- ✅ Add JWT authentication
- ✅ Restrict CORS origins
- ✅ Implement rate limiting
- ✅ Use HTTPS/WSS
- ✅ Validate all inputs
- ✅ Add CSRF protection

---

## Additional Resources

- [Go Fiber Documentation](https://docs.gofiber.io/)
- [WebSocket RFC 6455](https://tools.ietf.org/html/rfc6455)
- [Redis Commands](https://redis.io/commands)
- [JSON Schema](https://json-schema.org/)
