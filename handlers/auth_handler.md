# auth_handler.go Documentation

## Overview
Handles user authentication, registration, and lobby assignment.

**Package**: `handlers`  
**File**: `handlers/auth_handler.go`  
**Dependencies**: 
- `chat-fiber/config`
- `chat-fiber/controllers`
- `chat-fiber/services`
- `github.com/gofiber/fiber/v2`

---

## Struct: AuthHandler

### Definition
```go
type AuthHandler struct {
    controller   *controllers.ResponseController
    lobbyService *services.LobbyService
}
```

### Purpose
Encapsulates authentication-related HTTP request handling with dependencies on response formatting and lobby management.

### Fields
| Field | Type | Description |
|-------|------|-------------|
| controller | *ResponseController | Handles JSON responses and errors |
| lobbyService | *LobbyService | Manages lobby operations |

---

## Struct: LoginRequest

### Definition
```go
type LoginRequest struct {
    Email string `json:"email"`
}
```

### Purpose
Defines the expected structure for login API requests.

### Fields
| Field | Type | JSON Tag | Description |
|-------|------|----------|-------------|
| Email | string | "email" | User's email address |

---

## Struct: LoginResponse

### Definition
```go
type LoginResponse struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
    LobbyID string `json:"lobby_id,omitempty"`
    Email   string `json:"email,omitempty"`
}
```

### Purpose
Defines the structure for login API responses.

### Fields
| Field | Type | JSON Tag | Description |
|-------|------|----------|-------------|
| Success | bool | "success" | Whether login was successful |
| Message | string | "message" | Human-readable status message |
| LobbyID | string | "lobby_id" | Assigned lobby ID (omit if failed) |
| Email | string | "email" | User's email (omit if failed) |

---

## Function: NewAuthHandler

### Signature
```go
func NewAuthHandler(
    controller *controllers.ResponseController, 
    lobbyService *services.LobbyService
) *AuthHandler
```

### Purpose
Constructor function that creates a new AuthHandler instance.

### Parameters
| Parameter | Type | Description |
|-----------|------|-------------|
| controller | *ResponseController | Response formatting controller |
| lobbyService | *LobbyService | Lobby management service |

### Returns
| Type | Description |
|------|-------------|
| *AuthHandler | Initialized AuthHandler instance |

### Example
```go
authHandler := handlers.NewAuthHandler(responseController, lobbyService)
```

---

## Method: Login

### Signature
```go
func (ah *AuthHandler) Login(c *fiber.Ctx) error
```

### Purpose
Handles POST /api/login requests for user registration and lobby assignment.

### Parameters
| Parameter | Type | Description |
|-----------|------|-------------|
| c | *fiber.Ctx | Fiber context containing request data |

### Returns
| Type | Description |
|------|-------------|
| error | Error if request fails, nil otherwise |

### Flow Diagram
```
Request Received
      │
      ▼
Parse JSON Body
      │
      ├─── Invalid JSON ────────────► 400 Bad Request
      │
      ▼
Validate Email
      │
      ├─── Empty Email ─────────────► 400 Bad Request
      │
      ▼
Check Existing Lobby
(FindLobbyByUserEmail)
      │
      ├─── User Found ───────────────┐
      │                               │
      │                               ▼
      │                          Is Lobby Closed?
      │                               │
      │                               ├─── Yes ──► 403 Forbidden
      │                               │
      │                               ▼
      │                          Reactivate User
      │                               │
      │                               ▼
      │                          Notify Status Change
      │                               │
      │                               ▼
      │                          200 OK (Reconnection)
      │
      ▼
Get/Create Lobby
(GetOrCreateLobby)
      │
      ├─── No Lobby Available ──────► 503 Service Unavailable
      │
      ▼
Check If Lobby Full
      │
      ├─── Full ────────────────────► 503 Service Unavailable
      │
      ▼
Add User to Lobby
      │
      ▼
Notify Status Change
      │
      ▼
200 OK (New Registration)
```

### Detailed Logic

#### 1. Request Parsing
```go
var req LoginRequest
if err := c.BodyParser(&req); err != nil {
    return ah.controller.RespondError(c, fiber.StatusBadRequest, "Invalid request body")
}
```
- Attempts to parse JSON body into LoginRequest struct
- Returns 400 if parsing fails

#### 2. Email Validation
```go
if req.Email == "" {
    return ah.controller.RespondError(c, fiber.StatusBadRequest, "Email is required")
}
```
- Checks if email field is empty
- Returns 400 if validation fails

#### 3. Check for Existing User
```go
existingLobby := ah.lobbyService.FindLobbyByUserEmail(req.Email)
```
- Searches all lobbies for user with this email
- Returns lobby if found, nil otherwise

#### 4. Reconnection Logic
```go
if existingLobby != nil {
    if existingLobby.IsLobbyClosed() {
        // Return 403 - Lobby ended
    }
    
    user := existingLobby.AddUser(req.Email)  // Reactivates user
    ah.lobbyService.NotifyLobbyStatusChange(existingLobby.ID)
    
    return 200 OK with reconnection message
}
```
- If user exists in a lobby:
  - Check if lobby is closed (game ended)
  - If not closed, reactivate user (set IsActive = true)
  - Notify other connected clients via WebSocket
  - Return success with "Reconnecting" message

#### 5. New User Registration
```go
lobby := ah.lobbyService.GetOrCreateLobby()
if lobby == nil {
    // No available lobby (session in progress)
    return 503
}

if !lobby.CanAcceptNewUsers() {
    // Lobby is full
    return 503
}

user := lobby.AddUser(req.Email)
ah.lobbyService.NotifyLobbyStatusChange(lobby.ID)

return 200 OK with lobby_id and email
```
- Attempts to get existing lobby or create new one
- Checks capacity constraints
- Adds user to lobby
- Notifies connected clients of status change
- Returns success response

### Response Examples

#### Success - New User
```json
{
  "success": true,
  "message": "User registered successfully",
  "lobby_id": "lobby-1768424871",
  "email": "user@example.com"
}
```

#### Success - Reconnection
```json
{
  "success": true,
  "message": "Reconnecting to your lobby. You'll see all previous messages.",
  "lobby_id": "lobby-1768424871",
  "email": "user@example.com"
}
```

#### Error - Lobby Full
```json
{
  "success": false,
  "message": "Lobby is full. Please wait."
}
```

#### Error - Lobby Closed
```json
{
  "success": false,
  "message": "This lobby session has ended. Please refresh to join a new session."
}
```

### Error Handling

| Scenario | Status Code | Response |
|----------|-------------|----------|
| Invalid JSON | 400 | "Invalid request body" |
| Missing email | 400 | "Email is required" |
| Lobby closed | 403 | "Lobby session has ended" |
| Lobby full | 503 | "Lobby is full" |
| Session in progress | 503 | "Chat session in progress" |

### Logging

```go
log.Printf("📧 Login request from: %s", req.Email)
log.Printf("🔄 User reconnecting: %s → %s", req.Email, existingLobby.ID)
log.Printf("🔒 Lobby is closed, cannot rejoin: %s", req.Email)
log.Printf("❌ No available lobby for: %s", req.Email)
log.Printf("❌ Lobby full: %s", req.Email)
log.Printf("📦 Got lobby: %s (Users: %d/%d)", lobby.ID, lobby.GetUserCount(), config.MaxUsersPerLobby)
log.Printf("✅ New user added: %s (Now: %d/%d)", req.Email, lobby.GetUserCount(), config.MaxUsersPerLobby)
```

### Security Considerations

1. **No Password Authentication**: Phase 1 uses email-only authentication
2. **Email Validation**: Basic empty check (no regex validation)
3. **No Rate Limiting**: Vulnerable to spam (future enhancement)
4. **No CSRF Protection**: CORS is open to all origins

### Thread Safety

- Uses `LobbyService` methods which are thread-safe (mutex-protected)
- No direct state modification in handler
- Safe for concurrent requests

### Dependencies

#### Internal
- `config.MaxUsersPerLobby`: Max users per lobby constant
- `controllers.ResponseController`: JSON response formatting
- `services.LobbyService`: Lobby management operations
  - `FindLobbyByUserEmail()`
  - `GetOrCreateLobby()`
  - `NotifyLobbyStatusChange()`

#### External
- `fiber.Ctx`: HTTP context from Fiber framework

### Usage Example

```go
// In main.go
authHandler := handlers.NewAuthHandler(responseController, lobbyService)
api.Post("/login", authHandler.Login)
```

### Testing Scenarios

1. **New User Login**
   - Send POST with valid email
   - Expect 200 with lobby_id

2. **Reconnection**
   - User logs in, disconnects, logs in again
   - Expect 200 with "Reconnecting" message

3. **Lobby Full**
   - 5 users already in lobby
   - 6th user attempts login
   - Expect 503

4. **Lobby Closed**
   - Game ended, lobby closed
   - User attempts to rejoin
   - Expect 403

5. **Invalid Email**
   - Send POST with empty email
   - Expect 400

### Performance Characteristics

- **Latency**: < 10ms (in-memory operations)
- **Concurrency**: Safe for multiple simultaneous logins
- **Scalability**: Limited by single lobby constraint (Phase 1)

### Future Enhancements

1. Email regex validation
2. JWT authentication
3. Rate limiting (10 requests/minute)
4. Password support
5. OAuth integration
6. User profile creation
