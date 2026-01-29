# Chat Fiber Application - Complete Architecture Documentation

## Project Overview

**Project Name:** Real-Time Multi-User Chat with Voting System  
**Version:** 1.0.0  
**Framework:** Go Fiber v2.52.10  
**Architecture:** MVC with WebSocket Hub Pattern  
**Database:** Redis (Message Persistence)  
**Language:** Go 1.21+

### Core Features
- ✅ Email-based user registration (no passwords)
- ✅ Random nickname generation per user
- ✅ Single lobby supporting exactly 5 users
- ✅ Real-time WebSocket communication
- ✅ 2-minute chat period after all users join
- ✅ Automatic voting system (1-minute window)
- ✅ Winner determination (user with least votes)
- ✅ Automatic session cleanup after voting
- ✅ User reconnection support with message history
- ✅ Backend-controlled WebSocket endpoint (environment-flexible)

---

## High-Level Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                          CLIENT LAYER                                │
│                    (Web Browser - HTML/CSS/JS)                       │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  ┌────────────────────────────────────────────────────────────┐   │
│  │  1. Login Screen                                            │   │
│  │     - Email input                                           │   │
│  │     - Join lobby button                                     │   │
│  └────────────────────────────────────────────────────────────┘   │
│                          │                                          │
│                          ▼                                          │
│  ┌────────────────────────────────────────────────────────────┐   │
│  │  2. Waiting Room                                            │   │
│  │     - Shows X/5 users joined                                │   │
│  │     - Displays user nicknames                               │   │
│  │     - Spinner animation                                     │   │
│  └────────────────────────────────────────────────────────────┘   │
│                          │                                          │
│                          ▼                                          │
│  ┌────────────────────────────────────────────────────────────┐   │
│  │  3. Chat Room (2 minutes)                                   │   │
│  │     - Message input & send                                  │   │
│  │     - Real-time message display (with nicknames)            │   │
│  │     - Sidebar with active users                             │   │
│  └────────────────────────────────────────────────────────────┘   │
│                          │                                          │
│                          ▼                                          │
│  ┌────────────────────────────────────────────────────────────┐   │
│  │  4. Voting Screen (1 minute)                                │   │
│  │     - Radio buttons for other users (by nickname)           │   │
│  │     - Cast vote button                                      │   │
│  │     - Vote count display (X/5 voted)                        │   │
│  └────────────────────────────────────────────────────────────┘   │
│                          │                                          │
│                          ▼                                          │
│  ┌────────────────────────────────────────────────────────────┐   │
│  │  5. Results Screen                                          │   │
│  │     - Winner announcement (nickname)                        │   │
│  │     - Vote count                                            │   │
│  │     - Auto-disconnect after 5 seconds                       │   │
│  └────────────────────────────────────────────────────────────┘   │
│                                                                       │
└───────────────────────────────────────────────────────────────────────┘
                              │
                              │ HTTP POST /api/login
                              │ WebSocket (backend-provided URL)
                              ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      FIBER WEB SERVER                                │
│                      (Port 8080)                                     │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  Middleware Stack:                                                   │
│  ├── Logger (Request/Response logging)                              │
│  └── CORS (Allow all origins - *)                                   │
│                                                                       │
│  Routes:                                                             │
│  ├── Static Files: /                                                │
│  ├── API: POST /api/login                                           │
│  └── WebSocket: GET /ws?email=X&lobby_id=Y                          │
│                                                                       │
└───────────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────────┐
│                         HANDLER LAYER                                │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  ┌──────────────────────────────────────────────────────────┐     │
│  │  auth_handler.go                                          │     │
│  │  ├── Login(c *fiber.Ctx) error                           │     │
│  │  │   ├── Parse email from request                        │     │
│  │  │   ├── Find existing user or create new               │     │
│  │  │   ├── Generate random nickname                        │     │
│  │  │   ├── Assign to lobby                                 │     │
│  │  │   └── Return websocket_endpoint in response           │     │
│  │  └── buildWebSocketURL(email, lobbyID) string            │     │
│  └──────────────────────────────────────────────────────────┘     │
│                                                                       │
│  ┌──────────────────────────────────────────────────────────┐     │
│  │  ws_handler.go                                            │     │
│  │  ├── HandleWebSocket(c *websocket.Conn)                  │     │
│  │  │   ├── Validate email & lobby_id from query            │     │
│  │  │   ├── Get user's nickname                             │     │
│  │  │   ├── Create Client struct                            │     │
│  │  │   ├── Start WritePump (goroutine)                     │     │
│  │  │   ├── Register client                                 │     │
│  │  │   └── Start ReadPump (blocks)                         │     │
│  │  ├── ReadPump(client *Client)                            │     │
│  │  │   ├── Continuously read messages                      │     │
│  │  │   ├── Handle chat messages                            │     │
│  │  │   ├── Handle vote messages                            │     │
│  │  │   └── Cleanup on disconnect                           │     │
│  │  └── WritePump(client *Client)                           │     │
│  │      ├── Read from client.Send channel                   │     │
│  │      └── Write JSON to WebSocket                         │     │
│  └──────────────────────────────────────────────────────────┘     │
│                                                                       │
└───────────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────────┐
│                         SERVICE LAYER                                │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  ┌──────────────────────────────────────────────────────────┐     │
│  │  lobby_service.go (Hub Pattern)                          │     │
│  │                                                           │     │
│  │  Channels (Goroutine Communication):                     │     │
│  │  ├── Register   chan *Client                             │     │
│  │  ├── Unregister chan *Client                             │     │
│  │  └── Broadcast  chan BroadcastMessage                    │     │
│  │                                                           │     │
│  │  Core Methods:                                           │     │
│  │  ├── Run() - Main event loop (select on channels)       │     │
│  │  ├── handleRegister(client)                             │     │
│  │  │   ├── Add client to lobby                             │     │
│  │  │   ├── Send welcome message                            │     │
│  │  │   ├── Send message history                            │     │
│  │  │   ├── Broadcast user_joined                           │     │
│  │  │   └── Start voting timer (if 5/5 users)              │     │
│  │  ├── handleUnregister(client)                           │     │
│  │  │   ├── Remove client from lobby                        │     │
│  │  │   ├── Mark user inactive                              │     │
│  │  │   ├── Broadcast user_left                             │     │
│  │  │   └── Cleanup empty lobby                             │     │
│  │  ├── handleBroadcast(msg)                               │     │
│  │  │   ├── Add to message history (if chat)               │     │
│  │  │   ├── Save to Redis                                   │     │
│  │  │   └── Send to all clients in lobby                    │     │
│  │  │                                                        │     │
│  │  Voting Methods:                                         │     │
│  │  ├── startVotingTimer(lobbyID)                          │     │
│  │  │   ├── Sleep 2 minutes                                 │     │
│  │  │   ├── Broadcast voting_start with nicknames           │     │
│  │  │   └── Start endVotingTimer                            │     │
│  │  ├── endVotingTimer(lobbyID)                            │     │
│  │  │   ├── Check every second if all voted                 │     │
│  │  │   ├── OR wait 1 minute timeout                        │     │
│  │  │   └── Call announceWinner()                           │     │
│  │  ├── HandleVote(lobbyID, voterEmail, votedForNickname)  │     │
│  │  │   ├── Convert nickname to email                       │     │
│  │  │   ├── Cast vote in lobby                              │     │
│  │  │   └── Broadcast voting_status                         │     │
│  │  ├── announceWinner(lobbyID)                            │     │
│  │  │   ├── Calculate winner(s) by nickname                 │     │
│  │  │   ├── Handle ties (multiple winners)                  │     │
│  │  │   ├── Broadcast voting_result                         │     │
│  │  │   └── Schedule lobby closure (5 seconds)              │     │
│  │  └── closeLobbyAfterDelay(lobbyID, delay)               │     │
│  │      ├── Sleep 5 seconds                                 │     │
│  │      ├── Mark lobby as closed                            │     │
│  │      ├── Close all WebSocket connections                 │     │
│  │      └── Delete lobby from memory                        │     │
│  │                                                           │     │
│  │  Lobby Management:                                       │     │
│  │  ├── GetOrCreateLobby() - Single lobby pattern          │     │
│  │  ├── GetLobby(lobbyID)                                   │     │
│  │  └── FindLobbyByUserEmail(email)                        │     │
│  └──────────────────────────────────────────────────────────┘     │
│                                                                       │
│  ┌──────────────────────────────────────────────────────────┐     │
│  │  redis_service.go                                         │     │
│  │  ├── NewRedisService() - Initialize connection           │     │
│  │  ├── PushMessage(username, nickname, content, ...)       │     │
│  │  │   └── Store in Redis list: chat:lobby:{id}:messages   │     │
│  │  ├── GetMessages(lobbyID) - Retrieve history             │     │
│  │  └── Close() - Cleanup connection                        │     │
│  └──────────────────────────────────────────────────────────┘     │
│                                                                       │
└───────────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────────┐
│                         MODEL LAYER                                  │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  ┌──────────────────────────────────────────────────────────┐     │
│  │  user.go                                                  │     │
│  │  type User struct {                                       │     │
│  │    Email    string                                        │     │
│  │    Nickname string    // Random generated                │     │
│  │    LobbyID  string                                        │     │
│  │    JoinedAt time.Time                                     │     │
│  │    IsActive bool                                          │     │
│  │    LastSeen time.Time                                     │     │
│  │  }                                                        │     │
│  └──────────────────────────────────────────────────────────┘     │
│                                                                       │
│  ┌──────────────────────────────────────────────────────────┐     │
│  │  lobby.go                                                 │     │
│  │  type Lobby struct {                                      │     │
│  │    ID               string                                │     │
│  │    Users            map[string]*User    // email → user   │     │
│  │    Clients          map[string]*Client  // email → client │     │
│  │    MaxUsers         int                 // 5              │     │
│  │    IsActive         bool                                  │     │
│  │    WebSocketStarted bool                                  │     │
│  │    MessageHistory   []Message                             │     │
│  │    VotingStarted    bool                                  │     │
│  │    Votes            map[string]string   // voter → voted  │     │
│  │    HasVoted         map[string]bool                       │     │
│  │    IsClosed         bool                                  │     │
│  │    UsedNicknames    map[string]bool                       │     │
│  │    mu               sync.RWMutex        // Thread safety  │     │
│  │  }                                                        │     │
│  │                                                           │     │
│  │  type Client struct {                                     │     │
│  │    Email    string                                        │     │
│  │    Nickname string                                        │     │
│  │    LobbyID  string                                        │     │
│  │    Conn     *websocket.Conn                               │     │
│  │    Send     chan Message      // Buffered (256)          │     │
│  │    JoinedAt time.Time                                     │     │
│  │  }                                                        │     │
│  │                                                           │     │
│  │  Nickname Generation:                                     │     │
│  │  ├── adjectives[] = ["Swift", "Mighty", "Golden"...]     │     │
│  │  ├── nouns[] = ["Tiger", "Dragon", "Phoenix"...]         │     │
│  │  └── Format: {Adjective}{Noun} (e.g. "SwiftTiger")       │     │
│  └──────────────────────────────────────────────────────────┘     │
│                                                                       │
│  ┌──────────────────────────────────────────────────────────┐     │
│  │  message.go                                               │     │
│  │  type Message struct {                                    │     │
│  │    Type         MessageType        // chat/system/vote   │     │
│  │    SystemAction *SystemActionType  // welcome/joined/... │     │
│  │    Username     string              // Email (internal)  │     │
│  │    Nickname     string              // Display name      │     │
│  │    Content      string                                    │     │
│  │    LobbyID      string                                    │     │
│  │    UserCount    int                                       │     │
│  │    UserList     []string            // Emails            │     │
│  │    NicknameList []string            // Nicknames         │     │
│  │    VotedForNick string              // Voting            │     │
│  │    VotesCount   int                                       │     │
│  │    Winner       string              // Nickname          │     │
│  │    WinnerVotes  int                                       │     │
│  │    Timestamp    time.Time                                 │     │
│  │  }                                                        │     │
│  │                                                           │     │
│  │  Message Types:                                           │     │
│  │  ├── MessageTypeChat         - User messages             │     │
│  │  ├── MessageTypeSystemAction - System events             │     │
│  │  └── MessageTypeVote         - Vote casting              │     │
│  │                                                           │     │
│  │  System Actions:                                          │     │
│  │  ├── SystemActionWelcome       - First connection        │     │
│  │  ├── SystemActionUserJoined    - New user arrived        │     │
│  │  ├── SystemActionUserLeft      - User disconnected       │     │
│  │  ├── SystemActionVotingStart   - Show voting UI          │     │
│  │  ├── SystemActionVotingStatus  - X/5 voted               │     │
│  │  ├── SystemActionVotingResult  - Winner announcement     │     │
│  │  └── SystemActionError         - Error message           │     │
│  └──────────────────────────────────────────────────────────┘     │
│                                                                       │
└───────────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────────┐
│                         DATA LAYER                                   │
├──────────────────────────────────────────────────────────────────────┤
│                                                                       │
│  Redis Database (localhost:6379)                                    │
│  └── Key Pattern: chat:lobby:{lobbyID}:messages                     │
│      └── Type: List (RPUSH/LRANGE)                                  │
│      └── Value: JSON {username, nickname, content, timestamp}       │
│                                                                       │
└───────────────────────────────────────────────────────────────────────┘
```

---

## Complete User Flow

### Phase 1: Login & Lobby Assignment

```
┌──────────────────────────────────────────────────────────────┐
│ Step 1: User Opens Browser                                   │
├──────────────────────────────────────────────────────────────┤
│ • Loads index.html from Fiber static server                  │
│ • Shows login screen with email input                        │
│ • No pre-login status check (removed status_update)          │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 2: User Enters Email & Clicks "Join"                    │
├──────────────────────────────────────────────────────────────┤
│ POST /api/login                                               │
│ {                                                             │
│   "email": "user@example.com"                                │
│ }                                                             │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 3: Backend Processing (auth_handler.go)                 │
├──────────────────────────────────────────────────────────────┤
│ 1. Validate email (not empty)                                │
│ 2. Check if user already in lobby                            │
│    ├── YES → Reactivate user (IsActive = true)              │
│    │         Return existing nickname                         │
│    └── NO  → Create new user                                 │
│               Generate random nickname (e.g. "SwiftTiger")    │
│ 3. Assign to lobby (GetOrCreateLobby)                        │
│    └── Single lobby pattern: max 5 users                     │
│ 4. Build WebSocket URL dynamically                           │
│    ws://localhost:8080/ws?email=X&lobby_id=Y                 │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 4: Backend Response                                     │
├──────────────────────────────────────────────────────────────┤
│ 200 OK                                                        │
│ {                                                             │
│   "success": true,                                            │
│   "message": "User registered successfully",                 │
│   "lobby_id": "lobby-1768493289",                            │
│   "email": "user@example.com",                               │
│   "nickname": "SwiftTiger",                                  │
│   "websocket_endpoint": "ws://localhost:8080/ws?email=..."   │
│ }                                                             │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 5: Frontend Stores Data & Shows Waiting Room            │
├──────────────────────────────────────────────────────────────┤
│ • userEmail = "user@example.com"                             │
│ • userNickname = "SwiftTiger"                                │
│ • lobbyID = "lobby-1768493289"                               │
│ • websocketEndpoint = "ws://localhost:8080/ws?..."           │
│ • Hide login screen                                          │
│ • Show waiting screen with spinner                           │
└──────────────────────────────────────────────────────────────┘
```

### Phase 2: WebSocket Connection & Waiting

```
┌──────────────────────────────────────────────────────────────┐
│ Step 6: Connect WebSocket                                    │
├──────────────────────────────────────────────────────────────┤
│ ws = new WebSocket(websocketEndpoint)                        │
│ // Uses backend-provided URL (environment-flexible)          │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 7: WebSocket Handler (ws_handler.go)                    │
├──────────────────────────────────────────────────────────────┤
│ 1. Extract email & lobby_id from query params                │
│ 2. Validate user exists in lobby                             │
│ 3. Get user's nickname from lobby                            │
│ 4. Create Client struct:                                     │
│    • Email: "user@example.com"                               │
│    • Nickname: "SwiftTiger"                                  │
│    • Conn: WebSocket connection                              │
│    • Send: Buffered channel (256 messages)                   │
│ 5. Start WritePump goroutine                                 │
│ 6. Send client to Register channel                           │
│ 7. Start ReadPump (blocks until disconnect)                  │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 8: Lobby Service Registration (lobby_service.go)        │
├──────────────────────────────────────────────────────────────┤
│ handleRegister(client):                                       │
│ 1. Add client to lobby.Clients map                           │
│ 2. Send welcome message to THIS client:                      │
│    {                                                          │
│      "type": "system_action",                                │
│      "system_action": "welcome",                             │
│      "content": "Welcome, SwiftTiger! 🎉",                   │
│      "user_count": 1,                                        │
│      "nickname_list": ["SwiftTiger"]                         │
│    }                                                          │
│ 3. Send message history (if reconnecting)                    │
│ 4. Check if 5/5 users connected                              │
│    └── NO: Wait for more users                               │
│    └── YES: Start 2-minute voting timer                      │
│ 5. Broadcast to ALL clients:                                 │
│    {                                                          │
│      "type": "system_action",                                │
│      "system_action": "user_joined",                         │
│      "nickname": "SwiftTiger",                               │
│      "content": "SwiftTiger joined the chat",                │
│      "user_count": 1,                                        │
│      "nickname_list": ["SwiftTiger"]                         │
│    }                                                          │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 9: Frontend Receives Messages                           │
├──────────────────────────────────────────────────────────────┤
│ • Update user count badge: 1/5                               │
│ • Display nicknames in waiting list: "SwiftTiger (You)"      │
│ • Keep spinner visible until 5/5                             │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 10: Other Users Join (Repeat Steps 1-9)                 │
├──────────────────────────────────────────────────────────────┤
│ User 2: "MightyDragon" joins   → Broadcast to 2 users        │
│ User 3: "GoldenEagle" joins    → Broadcast to 3 users        │
│ User 4: "SilentWolf" joins     → Broadcast to 4 users        │
│ User 5: "BravePhoenix" joins   → Broadcast to 5 users        │
│                                                               │
│ When 5th user connects:                                      │
│ • lobby.StartWebSocket() called                              │
│ • All users automatically move to chat screen                │
│ • 2-minute timer starts in background (goroutine)            │
└──────────────────────────────────────────────────────────────┘
```

### Phase 3: Chat Session (2 Minutes)

```
┌──────────────────────────────────────────────────────────────┐
│ Step 11: Chat Screen Activated                               │
├──────────────────────────────────────────────────────────────┤
│ • Hide waiting screen                                         │
│ • Show chat interface:                                        │
│   ├── Message area (scrollable)                              │
│   ├── Input field + Send button                              │
│   └── Sidebar with nicknames:                                │
│       • SwiftTiger (You)                                     │
│       • MightyDragon                                         │
│       • GoldenEagle                                          │
│       • SilentWolf                                           │
│       • BravePhoenix                                         │
│ • Timer: 2 minutes until voting                              │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 12: User Sends Message                                  │
├──────────────────────────────────────────────────────────────┤
│ Frontend:                                                     │
│ ws.send(JSON.stringify({                                     │
│   "type": "message",                                         │
│   "content": "Hello everyone!",                              │
│   "timestamp": "2026-01-15T10:00:00Z"                        │
│ }))                                                           │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 13: Backend Processes Message (ReadPump)                │
├──────────────────────────────────────────────────────────────┤
│ 1. ReadPump receives message from WebSocket                  │
│ 2. Parse JSON into Message struct                            │
│ 3. Add metadata:                                             │
│    • msg.Username = "user@example.com" (email)               │
│    • msg.Nickname = "SwiftTiger" (display name)              │
│    • msg.LobbyID = "lobby-1768493289"                        │
│ 4. Send to Broadcast channel                                 │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 14: Broadcast Handler (lobby_service.go)                │
├──────────────────────────────────────────────────────────────┤
│ handleBroadcast(msg):                                         │
│ 1. Add to lobby message history (in-memory)                  │
│ 2. Save to Redis:                                            │
│    RPUSH chat:lobby:1768493289:messages                      │
│    {                                                          │
│      "username": "user@example.com",                         │
│      "nickname": "SwiftTiger",                               │
│      "content": "Hello everyone!",                           │
│      "timestamp": "2026-01-15T10:00:00Z"                     │
│    }                                                          │
│ 3. Get all clients in lobby (5 clients)                      │
│ 4. For each client:                                          │
│    client.Send <- msg  // Non-blocking send to channel       │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 15: WritePump Sends to All Clients                      │
├──────────────────────────────────────────────────────────────┤
│ Each client's WritePump goroutine:                           │
│ 1. Reads message from client.Send channel                    │
│ 2. Serializes to JSON                                        │
│ 3. Writes to WebSocket connection                            │
│    {                                                          │
│      "type": "message",                                      │
│      "nickname": "SwiftTiger",                               │
│      "content": "Hello everyone!",                           │
│      "timestamp": "2026-01-15T10:00:00Z"                     │
│    }                                                          │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 16: Frontend Displays Message                           │
├──────────────────────────────────────────────────────────────┤
│ • Check if message is from self (nickname comparison)        │
│ • Own messages: Right-aligned, blue background              │
│ • Other messages: Left-aligned, white background            │
│   ┌────────────────────────────────────────────┐            │
│   │ SwiftTiger                                  │            │
│   │ Hello everyone!                             │            │
│   │                                    10:00 AM │            │
│   └────────────────────────────────────────────┘            │
│ • Auto-scroll to bottom                                      │
└──────────────────────────────────────────────────────────────┘
```

### Phase 4: Voting System (1 Minute)

```
┌──────────────────────────────────────────────────────────────┐
│ Step 17: 2-Minute Timer Expires                              │
├──────────────────────────────────────────────────────────────┤
│ startVotingTimer() goroutine:                                │
│ 1. time.Sleep(2 * time.Minute)                               │
│ 2. lobby.StartVoting() - Set flag                            │
│ 3. Broadcast voting_start to all clients:                    │
│    {                                                          │
│      "type": "system_action",                                │
│      "system_action": "voting_start",                        │
│      "content": "Voting has started! Cast your vote.",       │
│      "nickname_list": [                                      │
│        "SwiftTiger", "MightyDragon", "GoldenEagle",         │
│        "SilentWolf", "BravePhoenix"                          │
│      ]                                                        │
│    }                                                          │
│ 4. Start endVotingTimer() goroutine                          │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 18: Frontend Shows Voting UI                            │
├──────────────────────────────────────────────────────────────┤
│ • Hide chat screen                                            │
│ • Show voting screen                                          │
│ • Create radio buttons for OTHER users (exclude self):       │
│   ○ MightyDragon                                             │
│   ○ GoldenEagle                                              │
│   ○ SilentWolf                                               │
│   ○ BravePhoenix                                             │
│ • [Cast Vote] button (disabled until selection)              │
│ • Banner: "Cast your vote now. Voting ends in 1 minute."    │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 19: User Selects & Casts Vote                           │
├──────────────────────────────────────────────────────────────┤
│ 1. User clicks radio button for "MightyDragon"               │
│ 2. selectedVote = "MightyDragon" (nickname)                  │
│ 3. Enable "Cast Vote" button                                 │
│ 4. User clicks "Cast Vote"                                   │
│ 5. Frontend sends:                                            │
│    ws.send(JSON.stringify({                                  │
│      "type": "vote",                                         │
│      "voted_for_nickname": "MightyDragon",                   │
│      "timestamp": "2026-01-15T10:02:15Z"                     │
│    }))                                                        │
│ 6. Freeze UI:                                                │
│    • hasVoted = true                                         │
│    • Disable all radio buttons                               │
│    • Change button text to "Vote Submitted"                  │
│    • Show "✅ Your vote has been submitted!"                 │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 20: Backend Processes Vote (ReadPump)                   │
├──────────────────────────────────────────────────────────────┤
│ 1. Parse vote message                                         │
│ 2. Extract voted_for_nickname: "MightyDragon"                │
│ 3. Call HandleVote(lobbyID, voterEmail, votedForNickname)    │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 21: HandleVote Processing (lobby_service.go)            │
├──────────────────────────────────────────────────────────────┤
│ 1. Check if voting has started (else return error)           │
│ 2. Convert nickname to email:                                │
│    "MightyDragon" → "user2@example.com"                      │
│ 3. Validate:                                                  │
│    • User hasn't voted yet                                   │
│    • Voted-for user exists                                   │
│    • Not voting for self                                     │
│ 4. Record vote:                                              │
│    lobby.Votes["user@example.com"] = "user2@example.com"     │
│    lobby.HasVoted["user@example.com"] = true                 │
│ 5. Broadcast voting_status:                                  │
│    {                                                          │
│      "type": "system_action",                                │
│      "system_action": "voting_status",                       │
│      "content": "1/5 users have voted",                      │
│      "votes_count": 1,                                       │
│      "max_users": 5                                          │
│    }                                                          │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 22: Frontend Updates Vote Count                         │
├──────────────────────────────────────────────────────────────┤
│ • Update banner: "1/5 users have voted. Waiting for others..." │
│ • Users see real-time progress (but not who voted for whom)  │
│                                                               │
│ As more users vote:                                           │
│ • "2/5 users have voted"                                     │
│ • "3/5 users have voted"                                     │
│ • "4/5 users have voted"                                     │
│ • "5/5 users have voted" OR 1 minute timeout                 │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 23: Voting Ends                                         │
├──────────────────────────────────────────────────────────────┤
│ endVotingTimer() goroutine:                                   │
│ • Checks every 1 second if all users voted                   │
│ • OR waits 1 minute timeout                                  │
│ • Whichever comes first → call announceWinner()              │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 24: Calculate Winner (lobby.CalculateWinner)            │
├──────────────────────────────────────────────────────────────┤
│ 1. Count votes for each nickname:                            │
│    • SwiftTiger: 0 votes                                     │
│    • MightyDragon: 2 votes                                   │
│    • GoldenEagle: 1 vote                                     │
│    • SilentWolf: 1 vote                                      │
│    • BravePhoenix: 1 vote                                    │
│                                                               │
│ 2. Find minimum votes: 0                                     │
│ 3. Winner(s) with 0 votes: ["SwiftTiger"]                   │
│ 4. Handle ties: If multiple users have 0 votes, all win     │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 25: Announce Winner (announceWinner)                    │
├──────────────────────────────────────────────────────────────┤
│ Broadcast voting_result to all clients:                      │
│ {                                                             │
│   "type": "system_action",                                   │
│   "system_action": "voting_result",                          │
│   "content": "🎉 SwiftTiger is the winner with 0 votes!",   │
│   "winner": "SwiftTiger",                                    │
│   "winner_votes": 0,                                         │
│   "user_list": ["SwiftTiger"]  // All winners (tie support) │
│ }                                                             │
│                                                               │
│ Start closeLobbyAfterDelay(5 seconds)                        │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 26: Frontend Shows Winner                               │
├──────────────────────────────────────────────────────────────┤
│ • Update banner:                                              │
│   "🎉 SwiftTiger is the winner with 0 votes!"               │
│ • Change styling:                                             │
│   • Background: Green (#d1e7dd)                              │
│   • Larger font size                                         │
│ • Freeze UI completely                                       │
│ • Wait for disconnection...                                  │
└──────────────────────────────────────────────────────────────┘
```

### Phase 5: Session Cleanup

```
┌──────────────────────────────────────────────────────────────┐
│ Step 27: Automatic Cleanup (5 seconds after winner)          │
├──────────────────────────────────────────────────────────────┤
│ closeLobbyAfterDelay() goroutine:                            │
│ 1. time.Sleep(5 * time.Second)                               │
│ 2. lobby.MarkAsClosed()  - Set IsClosed = true               │
│ 3. For each client in lobby:                                 │
│    • client.Conn.Close() - Force WebSocket disconnect        │
│ 4. Delete lobby from memory:                                 │
│    • delete(ls.lobbies, lobbyID)                             │
│ 5. Log: "🧹 Lobby lobby-1768493289 has been closed"          │
└──────────────────────────────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ Step 28: Frontend Handles Disconnection                      │
├──────────────────────────────────────────────────────────────┤
│ ws.onclose event fires:                                       │
│ 1. Show banner: "Disconnected from chat"                     │
│ 2. Wait 2 seconds                                            │
│ 3. Reset UI:                                                  │
│    • Hide chat section                                       │
│    • Hide voting section                                     │
│    • Show login screen                                       │
│    • Reset all variables                                     │
│ 4. User can join new session                                │
└──────────────────────────────────────────────────────────────┘
```

---

## Technology Stack

### Backend Technologies

| Technology | Version | Purpose |
|------------|---------|---------|
| Go | 1.21+ | Primary language |
| Fiber | v2.52.10 | Web framework (Express-like) |
| gofiber/websocket | v2 | WebSocket support |
| Redis | Latest | Message persistence |
| go-redis | v9 | Redis client |

### Frontend Technologies

| Technology | Purpose |
|------------|---------|
| HTML5 | Structure |
| CSS3 | Styling with animations |
| Vanilla JavaScript | WebSocket client, UI logic |

### Infrastructure

| Component | Configuration |
|-----------|---------------|
| Server Port | 8080 |
| Redis Port | 6379 |
| Protocol | HTTP/1.1, WebSocket (ws://) |
| Deployment | Single server (Phase 1) |

---

## Project Structure

```
chat-fiber/
│
├── main.go                      # Application entry point
├── go.mod                       # Go module dependencies
├── go.sum                       # Dependency checksums
│
├── config/
│   └── config.go                # Configuration constants
│       ├── ServerPort: ":8080"
│       ├── MaxUsersPerLobby: 5
│       ├── WebSocketProtocol: "ws"
│       └── WebSocketHost: "localhost:8080"
│
├── models/
│   ├── user.go                  # User struct (email, nickname, lobby)
│   ├── message.go               # Message types & structures
│   │   ├── MessageType (chat, system_action, vote)
│   │   ├── SystemActionType (welcome, joined, voting_start, etc.)
│   │   └── Message struct (with nickname support)
│   └── lobby.go                 # Lobby & Client structures
│       ├── Lobby struct (users, clients, voting state)
│       ├── Client struct (email, nickname, conn, send channel)
│       ├── Nickname generation (adjectives + nouns)
│       ├── Voting methods (CastVote, CalculateWinner)
│       └── Thread-safety (sync.RWMutex)
│
├── handlers/
│   ├── auth_handler.go          # Login/registration logic
│   │   ├── Login() - Email validation, lobby assignment
│   │   └── buildWebSocketURL() - Dynamic endpoint generation
│   └── ws_handler.go            # WebSocket connection handling
│       ├── HandleWebSocket() - Upgrade & client setup
│       ├── ReadPump() - Receive messages (chat, vote)
│       └── WritePump() - Send messages to client
│
├── services/
│   ├── lobby_service.go         # Lobby management & voting (Hub pattern)
│   │   ├── Run() - Main event loop (select on channels)
│   │   ├── handleRegister() - Client connection
│   │   ├── handleUnregister() - Client disconnection
│   │   ├── handleBroadcast() - Message distribution
│   │   ├── startVotingTimer() - 2-minute delay
│   │   ├── endVotingTimer() - 1-minute voting window
│   │   ├── HandleVote() - Process votes (nickname → email)
│   │   ├── announceWinner() - Calculate & broadcast result
│   │   └── closeLobbyAfterDelay() - 5-second cleanup
│   └── redis_service.go         # Redis operations
│       ├── PushMessage() - Store with nickname
│       ├── GetMessages() - Retrieve history
│       └── Close() - Cleanup connection
│
├── middleware/
│   └── cors.go                  # CORS middleware (allow all)
│
└── static/
    └── index.html               # Single-page application
        ├── Login screen
        ├── Waiting room (nicknames)
        ├── Chat interface (nickname display)
        └── Voting UI (nickname-based voting)
```

---

## Key Design Patterns

### 1. Hub Pattern (Lobby Service)
```go
// Central hub manages all WebSocket connections
type LobbyService struct {
    Register   chan *Client          // Add new client
    Unregister chan *Client          // Remove client
    Broadcast  chan BroadcastMessage // Send to all
}

// Single goroutine processes all events
func (ls *LobbyService) Run() {
    for {
        select {
        case client := <-ls.Register:
            // Handle registration
        case client := <-ls.Unregister:
            // Handle disconnection
        case msg := <-ls.Broadcast:
            // Broadcast to all clients in lobby
        }
    }
}
```

### 2. Goroutine Per Client
```go
// Each client has 2 dedicated goroutines:

// ReadPump: Blocks on reading from WebSocket
go wh.ReadPump(client)

// WritePump: Blocks on reading from Send channel
go wh.WritePump(client)
```

### 3. Buffered Channels for Messaging
```go
type Client struct {
    Send chan Message  // Buffered: 256 messages
}

// Non-blocking send (skip if buffer full)
select {
case client.Send <- message:
    // Sent successfully
default:
    // Buffer full, close client
}
```

### 4. Thread-Safe Lobby State
```go
type Lobby struct {
    Users   map[string]*User
    mu      sync.RWMutex  // Protect concurrent access
}

func (l *Lobby) AddUser(email string) {
    l.mu.Lock()           // Write lock
    defer l.mu.Unlock()
    // Modify state
}

func (l *Lobby) GetUserCount() int {
    l.mu.RLock()          // Read lock (allows multiple readers)
    defer l.mu.RUnlock()
    return len(l.Users)
}
```

### 5. Nickname Generation
```go
adjectives := ["Swift", "Mighty", "Golden", ...]
nouns := ["Tiger", "Dragon", "Phoenix", ...]

// Random combination: "SwiftTiger", "MightyDragon"
nickname := adjectives[rand.Intn(len(adjectives))] + 
            nouns[rand.Intn(len(nouns))]

// Track used nicknames per lobby to avoid duplicates
lobby.UsedNicknames[nickname] = true
```

---

## Concurrency Model

### Goroutines in the System

```
Main Thread
├── Fiber HTTP Server (handles /api/login)
└── LobbyService.Run() goroutine
    │
    ├── For each client:
    │   ├── WritePump goroutine
    │   └── ReadPump goroutine (main handler)
    │
    ├── startVotingTimer() goroutine
    │   └── endVotingTimer() goroutine
    │       └── Ticker checking votes every second
    │
    └── closeLobbyAfterDelay() goroutine (after winner)
```

### Thread Safety Mechanisms

1. **Channels** - Safe communication between goroutines
2. **sync.RWMutex** - Protect shared lobby state
3. **Buffered Channels** - Prevent blocking (256 message buffer)
4. **defer unlock** - Ensure locks are released

---

## Data Flow

### Message Broadcast Flow

```
User types message
      ↓
Frontend: ws.send(JSON)
      ↓
ReadPump: conn.ReadJSON(&msg)
      ↓
Add metadata (username, nickname, lobbyID)
      ↓
Send to: Broadcast channel
      ↓
handleBroadcast():
  ├── Add to message history
  ├── Save to Redis
  └── For each client: client.Send <- msg
      ↓
WritePump: Read from client.Send channel
      ↓
WritePump: conn.WriteJSON(msg)
      ↓
Frontend: ws.onmessage receives
      ↓
Display message with nickname
```

### Voting Flow

```
Timer expires (2 minutes)
      ↓
Broadcast voting_start (with nickname_list)
      ↓
Frontend shows radio buttons (nicknames)
      ↓
User selects nickname & clicks vote
      ↓
Send: {"type": "vote", "voted_for_nickname": "MightyDragon"}
      ↓
ReadPump receives vote
      ↓
HandleVote():
  ├── Convert nickname → email
  ├── Validate vote
  └── Store: lobby.Votes[voterEmail] = votedForEmail
      ↓
Broadcast voting_status (X/5 voted)
      ↓
Check if all voted OR 1 minute timeout
      ↓
CalculateWinner():
  ├── Count votes per nickname
  └── Find minimum votes
      ↓
announceWinner():
  ├── Broadcast voting_result (winner nickname)
  └── Schedule closure (5 seconds)
      ↓
closeLobbyAfterDelay():
  ├── Mark lobby closed
  ├── Close all WebSocket connections
  └── Delete lobby from memory
```

---

## Configuration Management

### Environment-Flexible WebSocket Endpoint

```go
// config/config.go
const (
    WebSocketProtocol = "ws"              // Change to "wss" for production
    WebSocketHost     = "localhost:8080"  // Change to domain in production
)

// auth_handler.go
func (ah *AuthHandler) buildWebSocketURL(email, lobbyID string) string {
    return fmt.Sprintf("%s://%s/ws?email=%s&lobby_id=%s",
        config.WebSocketProtocol,
        config.WebSocketHost,
        url.QueryEscape(email),
        url.QueryEscape(lobbyID),
    )
}
```

**Benefits:**
- ✅ No hardcoded URLs in frontend
- ✅ Easy to switch between ws:// and wss://
- ✅ Simple production deployment (change config only)
- ✅ Supports load balancing (different hosts per user)

---

## Security Considerations

### Current Implementation (Phase 1)

| Aspect | Status | Notes |
|--------|--------|-------|
| Authentication | ❌ Email-only | No passwords, no verification |
| Authorization | ✅ Basic | Email+LobbyID validation |
| CORS | ❌ Open | Allow all origins (*) |
| Rate Limiting | ❌ None | Vulnerable to spam |
| Input Validation | ⚠️ Basic | Email format check only |
| HTTPS/WSS | ❌ HTTP/WS | Plain text in Phase 1 |
| XSS Protection | ✅ Good | JSON serialization, no innerHTML |
| SQL Injection | ✅ N/A | No SQL database |

### Future Enhancements (Phase 2)

- ✅ JWT authentication
- ✅ Password/OAuth support
- ✅ Rate limiting (10 logins/min)
- ✅ CORS whitelist
- ✅ HTTPS/WSS in production
- ✅ Input sanitization
- ✅ CSRF protection

---

## Performance Characteristics

### Capacity (Phase 1)

| Metric | Value |
|--------|-------|
| Max Users Per Lobby | 5 |
| Max Concurrent Lobbies | 1 |
| WebSocket Connections | 5 active |
| Message Buffer Per Client | 256 messages |
| Goroutines (5 users) | ~12 (1 main, 2 per client, timers) |

### Latency

| Operation | Latency | Notes |
|-----------|---------|-------|
| HTTP Login | < 10ms | In-memory operations |
| WebSocket Connect | < 50ms | Includes validation |
| Message Broadcast | < 5ms | To all 5 clients |
| Redis Write | < 5ms | Local Redis |
| Vote Processing | < 3ms | Map operations |

### Memory Usage

| Component | Memory |
|-----------|--------|
| Lobby Struct | ~2KB |
| Client Struct | ~500 bytes |
| Message Buffer (256) | ~10KB per client |
| Total (5 users) | ~100KB |

---

## Error Handling

### HTTP Errors

| Status | Scenario | Response |
|--------|----------|----------|
| 400 | Invalid JSON / Missing email | {"success": false, "message": "..."} |
| 403 | Lobby closed | {"success": false, "message": "Session ended"} |
| 426 | Not WebSocket upgrade | Fiber default error |
| 503 | Lobby full / Session in progress | {"success": false, "message": "..."} |

### WebSocket Errors

| Error | Handling |
|-------|----------|
| Connection closed | Unregister client, broadcast "user_left" |
| Invalid message format | Log error, continue |
| Vote failed | Send error message to client only |
| Broadcast failed | Skip client, continue to others |

### Cleanup Guarantees

- ✅ `defer` ensures mutex unlocks
- ✅ `defer` closes WebSocket connections
- ✅ Channels closed on client removal
- ✅ Lobby deleted when empty
- ✅ Redis connection closed on shutdown

---

## Logging Strategy

### Log Levels

```go
// Info: User actions, lobby events
log.Printf("✅ New user added: %s (Now: %d/%d)", email, count, max)

// Debug: Message flow, WebSocket events
log.Printf("📨 Received chat from %s (%s): %s", email, nickname, content)

// Error: Connection failures, system errors
log.Printf("❌ Lobby not found: %s", lobbyID)
```

### Emoji Conventions

| Emoji | Meaning |
|-------|---------|
| 📧 | Login request |
| 🔄 | User reconnecting |
| 🔒 | Lobby closed |
| ✅ | Success operation |
| ❌ | Error occurred |
| 🔌 | WebSocket event |
| 📨 | Message received |
| 📤 | Message sent/broadcast |
| 🗳️ | Voting event |
| 🏆 | Winner announcement |
| 🧹 | Cleanup operation |
| 📍 | Lobby state |
| ⏰ | Timer event |

---

## Testing Strategy

### Manual Testing Scenarios

1. **Basic Flow**
   - 5 users join with different emails
   - All receive unique nicknames
   - Chat for 2 minutes
   - Vote and see winner
   - Automatic disconnection

2. **Reconnection**
   - User disconnects mid-chat
   - Rejoins with same email
   - Receives message history
   - Retains same nickname

3. **Voting Edge Cases**
   - All vote for different users → Winner has 0 votes
   - Multiple users get 0 votes → Tie (multiple winners)
   - Some users don't vote → Abstain (counted as 0)
   - All votes in < 1 minute → Immediate result

4. **Error Cases**
   - 6th user tries to join → Rejected (503)
   - User tries to rejoin closed lobby → Rejected (403)
   - User tries to vote twice → Error message
   - User tries to vote for self → Error message

### Test Commands

```bash
# Start Redis
redis-server

# Start server
go run main.go

# Open 5 browser tabs
open http://localhost:8080  # x5

# Check Redis data
redis-cli
> LRANGE chat:lobby:*:messages 0 -1
```

---

## Deployment

### Development Setup

```bash
# Prerequisites
- Go 1.21+
- Redis server
- Port 8080 available

# Clone and run
git clone <repo>
cd chat-fiber
go mod download
redis-server &
go run main.go
```

### Production Configuration

```go
// config/config.go
const (
    ServerPort        = ":443"                    // HTTPS
    WebSocketProtocol = "wss"                     // Secure WebSocket
    WebSocketHost     = "chat.yourdomain.com"     // Production domain
)
```

### Environment Variables (Future)

```bash
export SERVER_PORT=":8080"
export WS_PROTOCOL="wss"
export WS_HOST="chat.example.com"
export REDIS_ADDR="redis.example.com:6379"
export REDIS_PASSWORD="secret"
```

---

## Future Enhancements (Phase 2)

### Multi-Lobby Support
```
Current: Single lobby (max 5 users)
Future:  Multiple concurrent lobbies
         - Lobby selection UI
         - Lobby persistence (PostgreSQL)
         - Lobby history/replay
```

### Enhanced Voting
```
Current: Single voting round
Future:  - Multiple voting rounds
         - Custom voting rules
         - Vote reveal options
         - Timed elimination rounds
```

### User Profiles
```
Current: Email + random nickname
Future:  - User accounts
         - Persistent nicknames
         - Avatar selection
         - Stats tracking
```

### Scalability
```
Current: Single server, in-memory
Future:  - Redis pub/sub for multi-server
         - PostgreSQL for persistence
         - Load balancing
         - Horizontal scaling
```

---

## Monitoring & Metrics

### Key Metrics to Track (Future)

1. **System Metrics**
   - Active lobbies count
   - Connected clients count
   - Messages per second
   - Average message latency

2. **User Metrics**
   - Unique users per day
   - Average session duration
   - Voting completion rate
   - Reconnection rate

3. **Performance Metrics**
   - WebSocket connection time
   - Message broadcast latency
   - Redis operation time
   - Memory usage per lobby

### Health Check Endpoint (Future)

```go
app.Get("/health", func(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{
        "status": "healthy",
        "active_lobbies": len(lobbyService.lobbies),
        "redis": redisService.Ping(),
    })
})
```

---

## Troubleshooting

### Common Issues

#### 1. WebSocket won't connect
**Symptoms:** Connection refused or immediate close

**Possible Causes:**
- Invalid email/lobby_id in query params
- User not in lobby (didn't call /api/login)
- Lobby is closed (game ended)

**Debug:**
```bash
# Check server logs
go run main.go
# Look for: "❌ WebSocket rejected"

# Check browser console
# Look for WebSocket errors
```

#### 2. Messages not displaying
**Symptoms:** Messages sent but not received

**Possible Causes:**
- WebSocket connection closed
- Message format invalid
- JavaScript error in frontend

**Debug:**
```javascript
// Browser console
ws.readyState  // Should be 1 (OPEN)
```

#### 3. Voting not starting
**Symptoms:** Chat continues past 2 minutes

**Possible Causes:**
- Less than 5 users connected
- Timer goroutine crashed

**Debug:**
```bash
# Server logs should show:
"🚀 WebSocket started for lobby: lobby-123"
"⏰ Starting 2-minute timer for voting in lobby: lobby-123"
```

#### 4. Duplicate nicknames
**Symptoms:** Two users have same nickname

**Possible Causes:**
- Race condition in nickname generation (very rare)

**Fix:** Restart lobby (already tracks used nicknames)

---

## Version History

### v1.0.0 (Current)
- ✅ Initial release
- ✅ Single lobby support (max 5 users)
- ✅ Random nickname generation
- ✅ Chat functionality with nicknames
- ✅ Voting system (nickname-based)
- ✅ Redis message persistence
- ✅ Backend-controlled WebSocket endpoint
- ✅ Automatic session cleanup
- ✅ Reconnection support

### v0.1.0 (Development)
- ✅ Basic chat functionality
- ✅ Email-based user registration
- ✅ WebSocket communication
- ✅ Simple voting (email-based)

---

## Contributors

**Primary Developer:** Jijosh Joshua  
**Framework:** Go Fiber v2  
**License:** MIT

---

## References

- [Go Documentation](https://golang.org/doc/)
- [Fiber Documentation](https://docs.gofiber.io/)
- [WebSocket RFC 6455](https://tools.ietf.org/html/rfc6455)
- [Redis Documentation](https://redis.io/documentation)
- [Gorilla WebSocket](https://github.com/gorilla/websocket)
