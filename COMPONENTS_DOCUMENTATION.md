# Component Documentation

Complete documentation for all Go components in the chat-fiber application.

## Table of Contents
1. [Handlers](#handlers)
   - [auth_handler.go](#auth_handlergo)
   - [ws_handler.go](#ws_handlergo)
2. [Services](#services)
   - [lobby_service.go](#lobby_servicego)
   - [redis_service.go](#redis_servicego)
3. [Models](#models)
   - [user.go](#usergo)
   - [message.go](#messagego)
   - [lobby.go](#lobbygo)
4. [Middleware](#middleware)
   - [cors.go](#corsgo)
5. [Config](#config)
   - [config.go](#configgo)

---

# Handlers

## auth_handler.go

### Overview
Handles HTTP authentication and user registration for the chat application.

**Package:** `handlers`  
**Dependencies:** 
- `chat-fiber/config`
- `chat-fiber/services`
- `github.com/gofiber/fiber/v2`

### Purpose
- Process user login/registration requests
- Generate random nicknames
- Assign users to lobbies
- Provide dynamic WebSocket endpoints

---

### Struct: AuthHandler

```go
type AuthHandler struct {
    lobbyService *services.LobbyService
}
```

**Fields:**
| Field | Type | Purpose |
|-------|------|---------|
| lobbyService | *LobbyService | Manages lobby operations |

---

### Struct: LoginRequest

```go
type LoginRequest struct {
    Email string `json:"email"`
}
```

**Purpose:** Defines expected structure for login API requests.

---

### Struct: LoginResponse

```go
type LoginResponse struct {
    Success           bool   `json:"success"`
    Message           string `json:"message"`
    LobbyID           string `json:"lobby_id,omitempty"`
    Email             string `json:"email,omitempty"`
    Nickname          string `json:"nickname,omitempty"`
    WebSocketEndpoint string `json:"websocket_endpoint,omitempty"`
}
```

**Purpose:** Defines structure for login API responses including dynamic WebSocket endpoint.

---

### Function: NewAuthHandler

```go
func NewAuthHandler(lobbyService *services.LobbyService) *AuthHandler
```

**Purpose:** Constructor function that creates AuthHandler instance.

**Parameters:**
- `lobbyService`: Lobby management service

**Returns:** Initialized AuthHandler

**Example:**
```go
authHandler := handlers.NewAuthHandler(lobbyService)
```

---

### Method: Login

```go
func (ah *AuthHandler) Login(c *fiber.Ctx) error
```

**Purpose:** Handles POST /api/login requests for user registration and lobby assignment.

**Flow:**
1. Parse JSON body into LoginRequest
2. Validate email (non-empty)
3. Check if user exists in any lobby
   - If YES and lobby closed → Return 403
   - If YES and lobby active → Reactivate user, return existing nickname
   - If NO → Create new user with random nickname
4. Assign to lobby (GetOrCreateLobby)
5. Build dynamic WebSocket URL
6. Return success with lobby info and WebSocket endpoint

**Error Responses:**
- 400: Invalid JSON or missing email
- 403: Lobby is closed
- 503: Lobby full or session in progress

**Success Response:**
```json
{
  "success": true,
  "message": "User registered successfully",
  "lobby_id": "lobby-123",
  "email": "user@example.com",
  "nickname": "SwiftTiger",
  "websocket_endpoint": "ws://localhost:8080/ws?email=...&lobby_id=..."
}
```

**Key Operations:**
- `FindLobbyByUserEmail(email)` - Search for existing user
- `GetOrCreateLobby()` - Get available lobby
- `lobby.AddUser(email)` - Add user (generates nickname)
- `buildWebSocketURL(email, lobbyID)` - Generate dynamic endpoint

---

### Method: buildWebSocketURL

```go
func (ah *AuthHandler) buildWebSocketURL(email, lobbyID string) string
```

**Purpose:** Generate dynamic WebSocket URL with query parameters.

**Parameters:**
- `email`: User's email (will be URL encoded)
- `lobbyID`: Assigned lobby ID

**Returns:** Complete WebSocket URL

**Example:**
```go
url := ah.buildWebSocketURL("user@example.com", "lobby-123")
// Returns: "ws://localhost:8080/ws?email=user%40example.com&lobby_id=lobby-123"
```

**Configuration Used:**
- `config.WebSocketProtocol` - "ws" or "wss"
- `config.WebSocketHost` - "localhost:8080" or production domain

**Benefits:**
- Environment-flexible (dev/staging/prod)
- No hardcoded URLs in frontend
- Easy to switch between HTTP/HTTPS

---

## ws_handler.go

### Overview
Handles WebSocket connections, message routing, and client lifecycle management.

**Package:** `handlers`  
**Dependencies:**
- `chat-fiber/models`
- `chat-fiber/services`
- `github.com/gofiber/websocket/v2`

### Purpose
- Upgrade HTTP to WebSocket
- Manage client connections
- Route messages (chat, votes)
- Handle disconnections

---

### Struct: WSHandler

```go
type WSHandler struct {
    lobbyService *services.LobbyService
}
```

**Fields:**
| Field | Type | Purpose |
|-------|------|---------|
| lobbyService | *LobbyService | Access to lobby operations |

---

### Function: NewWSHandler

```go
func NewWSHandler(lobbyService *services.LobbyService) *WSHandler
```

**Purpose:** Constructor function.

**Example:**
```go
wsHandler := handlers.NewWSHandler(lobbyService)
```

---

### Method: HandleWebSocket

```go
func (wh *WSHandler) HandleWebSocket(c *websocket.Conn)
```

**Purpose:** Main WebSocket handler. Validates connection, sets up client, and starts message pumps.

**Flow:**
1. Extract email & lobby_id from query parameters
2. Validate user exists in lobby
3. Check lobby is not closed
4. Get user's nickname from lobby
5. Create Client struct with email, nickname, connection
6. Start WritePump goroutine (sends messages to client)
7. Register client with LobbyService
8. Start ReadPump (blocks until disconnect)

**Validation Checks:**
- Email and lobby_id present
- Lobby exists
- Lobby not closed
- User is member of lobby

**If validation fails:** Connection closes immediately

**Client Struct Created:**
```go
client := &models.Client{
    Email:    email,
    Nickname: nickname,  // Retrieved from lobby
    LobbyID:  lobbyID,
    Conn:     c,
    Send:     make(chan models.Message, 256),  // Buffered channel
    JoinedAt: time.Now(),
}
```

**Goroutines Started:**
- `WritePump`: Reads from Send channel, writes to WebSocket
- `ReadPump`: Reads from WebSocket, processes messages (runs in main goroutine)

---

### Method: ReadPump

```go
func (wh *WSHandler) ReadPump(client *models.Client)
```

**Purpose:** Continuously read messages from WebSocket until disconnect.

**Flow:**
1. Loop indefinitely
2. Read JSON from WebSocket connection
3. Parse into Message struct
4. Route based on message type:
   - `MessageTypeVote`: Call HandleVote
   - `MessageTypeChat`: Add metadata and broadcast
5. On error or disconnect: Break loop
6. Cleanup: Unregister client, close connection

**Message Types Handled:**

**Chat Message:**
```go
if msg.Type == models.MessageTypeChat {
    msg.Username = client.Email
    msg.Nickname = client.Nickname  // Add nickname
    msg.LobbyID = client.LobbyID
    msg.Timestamp = time.Now()
    
    wh.lobbyService.Broadcast <- services.BroadcastMessage{
        LobbyID: client.LobbyID,
        Message: msg,
    }
}
```

**Vote Message:**
```go
if msg.Type == models.MessageTypeVote {
    // msg.VotedForNick contains nickname
    success := wh.lobbyService.HandleVote(
        client.LobbyID, 
        client.Email, 
        msg.VotedForNick,  // Nickname, not email!
    )
    
    if !success {
        // Send error to this client only
        client.Send <- errorMessage
    }
}
```

**Cleanup on Disconnect:**
```go
defer func() {
    wh.lobbyService.Unregister <- client
    client.Conn.Close()
}()
```

---

### Method: WritePump

```go
func (wh *WSHandler) WritePump(client *models.Client)
```

**Purpose:** Continuously write messages to WebSocket from Send channel.

**Flow:**
1. Loop on client.Send channel
2. For each message received:
   - Serialize to JSON
   - Write to WebSocket connection
3. If write fails: Exit loop
4. Cleanup: Close connection

**Pattern:**
```go
for message := range client.Send {
    err := client.Conn.WriteJSON(message)
    if err != nil {
        return  // Connection broken
    }
}
```

**Why Separate Goroutine:**
- Prevents blocking on write operations
- Allows buffering (256 messages)
- Clean separation of concerns

**Cleanup:**
```go
defer func() {
    client.Conn.Close()
}()
```

---

# Services

## lobby_service.go

### Overview
Central hub managing all lobbies, clients, and game state. Implements Hub pattern with channel-based communication.

**Package:** `services`  
**Dependencies:**
- `chat-fiber/config`
- `chat-fiber/models`

### Purpose
- Manage lobby lifecycle
- Route messages between clients
- Handle voting logic
- Control game flow (timers, cleanup)

---

### Struct: LobbyService

```go
type LobbyService struct {
    lobbies      map[string]*models.Lobby
    mu           sync.RWMutex
    Register     chan *models.Client
    Unregister   chan *models.Client
    Broadcast    chan BroadcastMessage
    redisService *RedisService
}
```

**Fields:**
| Field | Type | Purpose |
|-------|------|---------|
| lobbies | map[string]*Lobby | All active lobbies |
| mu | sync.RWMutex | Protect lobbies map |
| Register | chan *Client | Add new client |
| Unregister | chan *Client | Remove client |
| Broadcast | chan BroadcastMessage | Send messages |
| redisService | *RedisService | Message persistence |

---

### Struct: BroadcastMessage

```go
type BroadcastMessage struct {
    LobbyID string
    Message models.Message
}
```

**Purpose:** Wrapper for broadcasting messages to specific lobby.

---

### Function: NewLobbyService

```go
func NewLobbyService(redisService *RedisService) *LobbyService
```

**Purpose:** Constructor function.

**Returns:** Initialized LobbyService with channels.

---

### Method: Run

```go
func (ls *LobbyService) Run()
```

**Purpose:** Main event loop. Must run in goroutine. Processes all events via channels.

**Pattern:**
```go
for {
    select {
    case client := <-ls.Register:
        ls.handleRegister(client)
    case client := <-ls.Unregister:
        ls.handleUnregister(client)
    case msg := <-ls.Broadcast:
        ls.handleBroadcast(msg)
    }
}
```

**Why This Design:**
- Single goroutine processes all events (no race conditions)
- Channel-based communication (thread-safe)
- Clean separation of concerns

**Usage:**
```go
lobbyService := NewLobbyService(redisService)
go lobbyService.Run()  // Must run in background
```

---

### Method: handleRegister

```go
func (ls *LobbyService) handleRegister(client *models.Client)
```

**Purpose:** Process new client connection.

**Flow:**
1. Get lobby from client.LobbyID
2. Add client to lobby.Clients map
3. Send welcome message to THIS client only
4. Send message history (if reconnecting)
5. Check if 5/5 users connected
   - If YES: Start WebSocket, start 2-min voting timer
6. Broadcast user_joined to ALL clients

**Welcome Message:**
```go
welcomeMsg := models.Message{
    Type: models.MessageTypeSystemAction,
    SystemAction: &models.SystemActionWelcome,
    Content: fmt.Sprintf("Welcome, %s! 🎉", client.Nickname),
    UserCount: lobby.GetActiveUserCount(),
    MaxUsers: config.MaxUsersPerLobby,
    NicknameList: lobby.GetActiveNicknameList(),
}
client.Send <- welcomeMsg  // Single client only
```

**User Joined Broadcast:**
```go
joinMsg := models.Message{
    Type: models.MessageTypeSystemAction,
    SystemAction: &models.SystemActionUserJoined,
    Nickname: client.Nickname,
    Content: fmt.Sprintf("%s joined the chat", client.Nickname),
    UserCount: lobby.GetActiveUserCount(),
    NicknameList: lobby.GetActiveNicknameList(),
}
ls.Broadcast <- BroadcastMessage{LobbyID: client.LobbyID, Message: joinMsg}
```

**When 5/5 Users:**
```go
if connectedCount == config.MaxUsersPerLobby {
    lobby.StartWebSocket()
    go ls.startVotingTimer(client.LobbyID)  // 2-min timer
}
```

---

### Method: handleUnregister

```go
func (ls *LobbyService) handleUnregister(client *models.Client)
```

**Purpose:** Process client disconnection.

**Flow:**
1. Remove client from lobby.Clients
2. Close client.Send channel
3. Mark user as inactive
4. Check if lobby empty
   - If YES: Delete lobby from memory
   - If NO: Broadcast user_left to remaining clients

**Cleanup:**
```go
lobby.RemoveClient(client.Email)
close(client.Send)
lobby.MarkUserInactive(client.Email)
```

**Empty Lobby Check:**
```go
if connectedCount == 0 && lobby.GetActiveUserCount() == 0 {
    delete(ls.lobbies, client.LobbyID)
    log.Printf("🧹 Cleaned up empty lobby: %s", client.LobbyID)
    return
}
```

**User Left Broadcast:**
```go
leaveMsg := models.Message{
    Type: models.MessageTypeSystemAction,
    SystemAction: &models.SystemActionUserLeft,
    Nickname: client.Nickname,
    Content: fmt.Sprintf("%s left the chat", client.Nickname),
    UserCount: lobby.GetActiveUserCount(),
    NicknameList: lobby.GetActiveNicknameList(),
}
ls.Broadcast <- BroadcastMessage{LobbyID: client.LobbyID, Message: leaveMsg}
```

---

### Method: handleBroadcast

```go
func (ls *LobbyService) handleBroadcast(broadcastMsg BroadcastMessage)
```

**Purpose:** Send message to all clients in lobby.

**Flow:**
1. Get lobby
2. If chat message:
   - Add to in-memory history
   - Save to Redis (with nickname)
3. Get all clients in lobby
4. For each client:
   - Send message to client.Send channel (non-blocking)
   - If send fails: Remove client and close channel

**Redis Storage (Chat Only):**
```go
if broadcastMsg.Message.Type == models.MessageTypeChat {
    lobby.AddMessageToHistory(broadcastMsg.Message)
    
    err := ls.redisService.PushMessage(
        broadcastMsg.Message.Username,
        broadcastMsg.Message.Nickname,  // Store nickname
        broadcastMsg.Message.Content,
        broadcastMsg.Message.LobbyID,
        broadcastMsg.Message.Timestamp,
    )
}
```

**Non-Blocking Send:**
```go
for email, client := range clients {
    select {
    case client.Send <- broadcastMsg.Message:
        // Sent successfully
    default:
        // Channel full, remove client
        lobby.RemoveClient(email)
        close(client.Send)
    }
}
```

---

### Method: startVotingTimer

```go
func (ls *LobbyService) startVotingTimer(lobbyID string)
```

**Purpose:** Wait 2 minutes, then start voting.

**Flow:**
1. Sleep for 2 minutes
2. Set lobby.VotingStarted = true
3. Broadcast voting_start with nickname_list
4. Start endVotingTimer (1-minute window)

**Implementation:**
```go
func (ls *LobbyService) startVotingTimer(lobbyID string) {
    time.Sleep(2 * time.Minute)
    
    lobby := ls.GetLobby(lobbyID)
    lobby.StartVoting()
    
    votingStartMsg := models.Message{
        Type: models.MessageTypeSystemAction,
        SystemAction: &models.SystemActionVotingStart,
        Content: "Voting has started! Cast your vote.",
        NicknameList: lobby.GetActiveNicknameList(),  // For voting UI
    }
    
    ls.Broadcast <- BroadcastMessage{LobbyID: lobbyID, Message: votingStartMsg}
    go ls.endVotingTimer(lobbyID)
}
```

**Runs in Goroutine:** Does not block other operations

---

### Method: endVotingTimer

```go
func (ls *LobbyService) endVotingTimer(lobbyID string)
```

**Purpose:** Wait until all vote OR 1-minute timeout, then announce winner.

**Flow:**
1. Create ticker (check every second)
2. Create timeout (1 minute)
3. Loop:
   - Check if all users voted → Call announceWinner()
   - OR wait for timeout → Call announceWinner()

**Implementation:**
```go
func (ls *LobbyService) endVotingTimer(lobbyID string) {
    ticker := time.NewTicker(1 * time.Second)
    defer ticker.Stop()
    
    timeout := time.After(1 * time.Minute)
    
    for {
        select {
        case <-timeout:
            // Time's up
            ls.announceWinner(lobbyID)
            return
            
        case <-ticker.C:
            lobby := ls.GetLobby(lobbyID)
            if lobby.GetVoteCount() >= lobby.GetActiveUserCount() {
                // All voted!
                ls.announceWinner(lobbyID)
                return
            }
        }
    }
}
```

**Why Ticker:**
- Checks votes every second
- Allows immediate result when all vote
- More responsive than waiting full minute

---

### Method: HandleVote

```go
func (ls *LobbyService) HandleVote(lobbyID, voterEmail, votedForNickname string) bool
```

**Purpose:** Process vote from user.

**Parameters:**
- `lobbyID`: Lobby identifier
- `voterEmail`: Email of voter (internal)
- `votedForNickname`: Nickname voted for (from frontend)

**Returns:** `true` if vote successful, `false` otherwise

**Flow:**
1. Check voting has started
2. Convert nickname → email
3. Validate:
   - User hasn't voted yet
   - Voted-for user exists
   - Not voting for self
4. Record vote: lobby.Votes[voterEmail] = votedForEmail
5. Broadcast voting_status with updated count

**Nickname → Email Conversion:**
```go
votedForEmail := lobby.GetEmailByNickname(votedForNickname)
if votedForEmail == "" {
    return false  // Invalid nickname
}
```

**Vote Storage:**
```go
success := lobby.CastVote(voterEmail, votedForEmail)
```

**Status Broadcast:**
```go
statusMsg := models.Message{
    Type: models.MessageTypeSystemAction,
    SystemAction: &models.SystemActionVotingStatus,
    Content: fmt.Sprintf("%d/%d users have voted", voteCount, totalUsers),
    VotesCount: voteCount,
    MaxUsers: totalUsers,
}
ls.Broadcast <- BroadcastMessage{LobbyID: lobbyID, Message: statusMsg}
```

---

### Method: announceWinner

```go
func (ls *LobbyService) announceWinner(lobbyID string)
```

**Purpose:** Calculate winner(s) and broadcast result.

**Flow:**
1. Call lobby.CalculateWinner() → Returns nickname(s) and vote count
2. Format message (handle ties)
3. Broadcast voting_result
4. Schedule lobby closure (5 seconds)

**Single Winner:**
```go
winners, minVotes := lobby.CalculateWinner()
message := fmt.Sprintf("🎉 %s is the winner with %d vote%s!", 
    winners[0], minVotes, pluralize(minVotes))
```

**Tie (Multiple Winners):**
```go
winnersStr := joinWithAnd(winners)  // "A, B, and C"
message := fmt.Sprintf("🎉 It's a tie! %s are the winners with %d vote%s each!", 
    winnersStr, minVotes, pluralize(minVotes))
```

**Result Broadcast:**
```go
votingResultMsg := models.Message{
    Type: models.MessageTypeSystemAction,
    SystemAction: &models.SystemActionVotingResult,
    Content: message,
    Winner: winners[0],  // First winner
    WinnerVotes: minVotes,
    UserList: winners,  // All winners (for ties)
}
ls.Broadcast <- BroadcastMessage{LobbyID: lobbyID, Message: votingResultMsg}
```

**Schedule Closure:**
```go
go ls.closeLobbyAfterDelay(lobbyID, 5*time.Second)
```

---

### Method: closeLobbyAfterDelay

```go
func (ls *LobbyService) closeLobbyAfterDelay(lobbyID string, delay time.Duration)
```

**Purpose:** Wait specified time, then close lobby and disconnect all clients.

**Flow:**
1. Sleep for delay (5 seconds)
2. Mark lobby as closed
3. Close all WebSocket connections
4. Delete lobby from memory

**Implementation:**
```go
func (ls *LobbyService) closeLobbyAfterDelay(lobbyID string, delay time.Duration) {
    time.Sleep(delay)
    
    lobby := ls.GetLobby(lobbyID)
    lobby.MarkAsClosed()
    
    // Close all connections
    clients := lobby.GetAllClients()
    for email, client := range clients {
        client.Conn.Close()
    }
    
    // Remove from memory
    ls.mu.Lock()
    delete(ls.lobbies, lobbyID)
    ls.mu.Unlock()
}
```

**Effect:**
- All clients receive WebSocket close event
- Lobby cannot be rejoined (closed state)
- Memory freed

---

### Method: GetOrCreateLobby

```go
func (ls *LobbyService) GetOrCreateLobby() *models.Lobby
```

**Purpose:** Get existing lobby or create new one. Implements single-lobby pattern.

**Logic:**
1. Check for lobby with available space → Return it
2. Check for full lobby → Return nil (session in progress)
3. No lobby exists → Create new lobby

**Implementation:**
```go
func (ls *LobbyService) GetOrCreateLobby() *models.Lobby {
    ls.mu.Lock()
    defer ls.mu.Unlock()

    // Look for lobby with space
    for _, lobby := range ls.lobbies {
        if lobby.CanAcceptNewUsers() {
            return lobby
        }
    }

    // Check if full lobby exists (session in progress)
    for _, lobby := range ls.lobbies {
        if lobby.IsFull() {
            return nil  // Can't create new lobby
        }
    }

    // Create new lobby
    lobbyID := fmt.Sprintf("lobby-%d", time.Now().Unix())
    lobby := models.NewLobby(lobbyID, config.MaxUsersPerLobby)
    ls.lobbies[lobbyID] = lobby
    return lobby
}
```

---

### Method: GetLobby

```go
func (ls *LobbyService) GetLobby(lobbyID string) *models.Lobby
```

**Purpose:** Retrieve lobby by ID.

**Thread-Safe:** Uses read lock

---

### Method: FindLobbyByUserEmail

```go
func (ls *LobbyService) FindLobbyByUserEmail(email string) *models.Lobby
```

**Purpose:** Find which lobby contains a user.

**Used For:** Reconnection logic

**Returns:** Lobby if found, nil otherwise

---

## redis_service.go

### Overview
Handles Redis operations for message persistence.

**Package:** `services`  
**Dependencies:**
- `github.com/redis/go-redis/v9`
- `chat-fiber/models`

### Purpose
- Store chat messages
- Retrieve message history
- Provide persistence layer

---

### Struct: RedisService

```go
type RedisService struct {
    client *redis.Client
    ctx    context.Context
}
```

**Fields:**
| Field | Type | Purpose |
|-------|------|---------|
| client | *redis.Client | Redis connection |
| ctx | context.Context | Operation context |

---

### Function: NewRedisService

```go
func NewRedisService() *RedisService
```

**Purpose:** Initialize Redis connection.

**Configuration:**
- Address: localhost:6379
- Password: (empty)
- DB: 0

**Returns:** Connected RedisService

**Logs:** "✅ Connected to Redis successfully" or error

---

### Method: PushMessage

```go
func (rs *RedisService) PushMessage(username, nickname, content, lobbyID string, timestamp time.Time) error
```

**Purpose:** Store message in Redis list.

**Parameters:**
- `username`: Email (internal identifier)
- `nickname`: Display name
- `content`: Message text
- `lobbyID`: Lobby identifier
- `timestamp`: When message was sent

**Storage:**
```
Key:   chat:lobby:{lobbyID}:messages
Type:  List
Value: JSON object
```

**JSON Structure:**
```json
{
  "username": "user@example.com",
  "nickname": "SwiftTiger",
  "content": "Hello!",
  "lobby_id": "lobby-123",
  "timestamp": "2026-01-15T10:00:00Z",
  "message_id": "user@example.com-1768493289"
}
```

**Implementation:**
```go
func (rs *RedisService) PushMessage(username, nickname, content, lobbyID string, timestamp time.Time) error {
    message := models.RedisMessage{
        Username:  username,
        Nickname:  nickname,
        Content:   content,
        LobbyID:   lobbyID,
        Timestamp: timestamp,
        MessageID: fmt.Sprintf("%s-%d", username, timestamp.Unix()),
    }

    messageJSON, err := json.Marshal(message)
    if err != nil {
        return err
    }

    key := fmt.Sprintf("chat:lobby:%s:messages", lobbyID)
    return rs.client.RPush(rs.ctx, key, messageJSON).Err()
}
```

---

### Method: GetMessages

```go
func (rs *RedisService) GetMessages(lobbyID string) ([]models.RedisMessage, error)
```

**Purpose:** Retrieve all messages for a lobby.

**Used For:** Sending history to reconnecting users

**Returns:** Array of messages in chronological order

---

### Method: Close

```go
func (rs *RedisService) Close()
```

**Purpose:** Close Redis connection.

**Usage:** Called on application shutdown

---

# Models

## user.go

### Overview
Defines User data structure.

**Package:** `models`

---

### Struct: User

```go
type User struct {
    Email    string
    Nickname string
    LobbyID  string
    JoinedAt time.Time
    IsActive bool
    LastSeen time.Time
}
```

**Fields:**
| Field | Type | Purpose |
|-------|------|---------|
| Email | string | Unique identifier (login) |
| Nickname | string | Display name (e.g. "SwiftTiger") |
| LobbyID | string | Which lobby user belongs to |
| JoinedAt | time.Time | When user first joined |
| IsActive | bool | Currently connected |
| LastSeen | time.Time | Last activity timestamp |

**Lifecycle:**
1. Created when user logs in (with random nickname)
2. IsActive = true when connected
3. IsActive = false when disconnected
4. Deleted when lobby deleted

---

## message.go

### Overview
Defines all message types and structures for communication.

**Package:** `models`

---

### Type: MessageType

```go
type MessageType string

const (
    MessageTypeChat         MessageType = "message"
    MessageTypeSystemAction MessageType = "system_action"
    MessageTypeVote         MessageType = "vote"
)
```

**Purpose:** Differentiate message categories

---

### Type: SystemActionType

```go
type SystemActionType string

const (
    SystemActionWelcome       SystemActionType = "welcome"
    SystemActionUserJoined    SystemActionType = "user_joined"
    SystemActionUserLeft      SystemActionType = "user_left"
    SystemActionError         SystemActionType = "error"
    SystemActionVotingStart   SystemActionType = "voting_start"
    SystemActionVotingStatus  SystemActionType = "voting_status"
    SystemActionVotingResult  SystemActionType = "voting_result"
)
```

**Purpose:** Specify system event types

**Removed:** `SystemActionStatusUpdate` (redundant with user_joined)

---

### Struct: Message

```go
type Message struct {
    Type         MessageType       `json:"type"`
    SystemAction *SystemActionType `json:"system_action,omitempty"`
    Username     string            `json:"username,omitempty"`
    Nickname     string            `json:"nickname,omitempty"`
    Content      string            `json:"content"`
    LobbyID      string            `json:"lobby_id"`
    UserCount    int               `json:"user_count,omitempty"`
    MaxUsers     int               `json:"max_users,omitempty"`
    UserList     []string          `json:"user_list,omitempty"`
    NicknameList []string          `json:"nickname_list,omitempty"`
    Timestamp    time.Time         `json:"timestamp"`
    
    // Voting fields
    VotedForNick string   `json:"voted_for_nickname,omitempty"`
    VotesCount   int      `json:"votes_count,omitempty"`
    Winner       string   `json:"winner,omitempty"`
    WinnerVotes  int      `json:"winner_votes,omitempty"`
}
```

**Key Fields:**
- `Username`: Email (backend internal, not shown to users)
- `Nickname`: Display name (shown to users)
- `UserList`: Array of emails (backend)
- `NicknameList`: Array of nicknames (frontend displays)
- `VotedForNick`: Nickname voted for (not email)
- `Winner`: Winner's nickname (not email)

---

### Struct: RedisMessage

```go
type RedisMessage struct {
    Username  string    `json:"username"`
    Nickname  string    `json:"nickname"`
    Content   string    `json:"content"`
    LobbyID   string    `json:"lobby_id"`
    Timestamp time.Time `json:"timestamp"`
    MessageID string    `json:"message_id"`
}
```

**Purpose:** Simplified structure for Redis storage (chat messages only)

---

## lobby.go

### Overview
Defines lobby and client structures with voting and nickname generation logic.

**Package:** `models`

---

### Struct: Lobby

```go
type Lobby struct {
    ID               string
    Users            map[string]*User
    Clients          map[string]*Client
    MaxUsers         int
    IsActive         bool
    CreatedAt        time.Time
    WebSocketStarted bool
    MessageHistory   []Message
    
    // Voting fields
    VotingStarted    bool
    VotingStartTime  time.Time
    Votes            map[string]string  // voter email → voted email
    HasVoted         map[string]bool
    
    // State
    IsClosed         bool
    
    // Nickname tracking
    UsedNicknames    map[string]bool
    
    mu               sync.RWMutex
}
```

**Key Maps:**
- `Users`: email → User (all users, active or not)
- `Clients`: email → Client (only connected WebSocket clients)
- `Votes`: voterEmail → votedForEmail (voting results)
- `UsedNicknames`: nickname → true (prevent duplicates)

---

### Struct: Client

```go
type Client struct {
    Email    string
    Nickname string
    LobbyID  string
    Conn     *websocket.Conn
    Send     chan Message
    JoinedAt time.Time
}
```

**Purpose:** Represents active WebSocket connection

**Key Fields:**
- `Send`: Buffered channel (256 messages)
- `Nickname`: Display name for UI

---

### Nickname Generation

#### Arrays: adjectives and nouns

```go
var adjectives = []string{
    "Swift", "Clever", "Brave", "Mighty", "Silent", "Golden", "Silver", "Azure",
    "Crimson", "Emerald", "Mystic", "Noble", "Royal", "Wild", "Cosmic", "Electric",
    // ... 32 total
}

var nouns = []string{
    "Tiger", "Dragon", "Phoenix", "Wolf", "Eagle", "Hawk", "Falcon", "Panther",
    "Lion", "Bear", "Cobra", "Shark", "Raven", "Fox", "Lynx", "Puma",
    // ... 32 total
}
```

**Combinations:** 32 × 32 = 1,024 possible nicknames

---

### Method: generateUniqueNickname

```go
func (l *Lobby) generateUniqueNickname() string
```

**Purpose:** Create unique nickname for lobby.

**Algorithm:**
1. Random adjective + random noun
2. Check if used in this lobby
3. If used, try again (up to 100 attempts)
4. If all exhausted, add random number

**Example Output:**
- `SwiftTiger`
- `MightyDragon`
- `GoldenEagle`
- `SilentWolf123` (if duplicates exhausted)

**Thread-Safety:** Called by AddUser which already holds lock

---

### Method: AddUser

```go
func (l *Lobby) AddUser(email string) *User
```

**Purpose:** Add user to lobby (or reactivate existing).

**Logic:**
1. Check if user exists
   - If YES: Reactivate (IsActive = true), return
2. Generate unique nickname
3. Create new User struct
4. Store in lobby.Users map
5. Mark nickname as used

**Returns:** User struct with nickname

---

### Method: GetNicknameByEmail

```go
func (l *Lobby) GetNicknameByEmail(email string) string
```

**Purpose:** Look up user's nickname.

**Used By:** WebSocket handler to get nickname for client

---

### Method: GetEmailByNickname

```go
func (l *Lobby) GetEmailByNickname(nickname string) string
```

**Purpose:** Look up email from nickname.

**Used By:** Voting logic to convert frontend nickname → backend email

---

### Method: GetActiveNicknameList

```go
func (l *Lobby) GetActiveNicknameList() []string
```

**Purpose:** Get array of active user nicknames.

**Used For:** Sending to frontend for display

---

### Voting Methods

#### CastVote

```go
func (l *Lobby) CastVote(voterEmail, votedForEmail string) bool
```

**Purpose:** Record vote.

**Validation:**
- User hasn't voted yet
- Voted-for user exists
- Not voting for self

**Returns:** `true` if valid, `false` otherwise

---

#### CalculateWinner

```go
func (l *Lobby) CalculateWinner() ([]string, int)
```

**Purpose:** Find user(s) with least votes.

**Algorithm:**
1. Count votes for each nickname
2. Find minimum vote count
3. Return all nicknames with minimum votes

**Returns:**
- Array of winner nicknames (1+ for ties)
- Vote count

**Examples:**
- Single winner: `(["SwiftTiger"], 0)`
- Tie: `(["SwiftTiger", "GoldenEagle"], 1)`

---

#### MarkAsClosed

```go
func (l *Lobby) MarkAsClosed()
```

**Purpose:** Mark lobby as closed (game ended).

**Effect:** No new connections allowed

---

# Middleware

## cors.go

### Overview
CORS middleware for Fiber.

**Package:** `middleware`

---

### Function: CORS

```go
func CORS() fiber.Handler
```

**Purpose:** Allow cross-origin requests.

**Configuration:**
```go
return cors.New(cors.Config{
    AllowOrigins: "*",
    AllowMethods: "GET,POST,OPTIONS",
    AllowHeaders: "Content-Type",
})
```

**Effect:** All origins allowed (Phase 1)

**Production:** Should restrict to specific domains

---

# Config

## config.go

### Overview
Application configuration constants.

**Package:** `config`

---

### Constants

```go
const (
    ServerPort       = ":8080"
    RedisAddr        = "localhost:6379"
    RedisPassword    = ""
    RedisDB          = 0
    MaxUsersPerLobby = 5
    
    // WebSocket configuration
    WebSocketProtocol = "ws"
    WebSocketHost     = "localhost:8080"
)
```

**Purpose:** Centralized configuration

**Benefits:**
- Easy to change
- Environment-specific (dev/prod)
- No hardcoded values

**Production Example:**
```go
const (
    ServerPort        = ":443"
    WebSocketProtocol = "wss"
    WebSocketHost     = "chat.yourdomain.com"
)
```

---

## Summary

This document covers all Go components in the chat-fiber application:

- ✅ **Handlers**: HTTP and WebSocket request handling
- ✅ **Services**: Business logic and state management
- ✅ **Models**: Data structures and domain logic
- ✅ **Middleware**: Cross-cutting concerns
- ✅ **Config**: Centralized configuration

**Key Patterns:**
- Hub pattern for lobby management
- Channel-based communication
- Goroutine per client (ReadPump/WritePump)
- Thread-safe with sync.RWMutex
- Nickname-based user display
- Dynamic WebSocket endpoints

For API usage examples, see `API_WS_DOCUMENTATION.md`.  
For architecture overview, see `ARCHITECTURE_FINAL.md`.
