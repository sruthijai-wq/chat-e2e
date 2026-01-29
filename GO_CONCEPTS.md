# Go and Fiber Framework Concepts

## Table of Contents
1. [Go Language Fundamentals](#go-language-fundamentals)
2. [Concurrency in Go](#concurrency-in-go)
3. [Fiber Framework](#fiber-framework)
4. [WebSocket Concepts](#websocket-concepts)
5. [Common Patterns in Our Project](#common-patterns)

---

## Go Language Fundamentals

### 1. Goroutines
**What**: Lightweight threads managed by Go runtime

**Syntax**:
```go
go functionName()          // Start function in background
go func() { ... }()       // Anonymous function as goroutine
```

**Example from our project**:
```go
// Start voting timer in background
go ls.startVotingTimer(lobbyID)

// Broadcast message without blocking
go func() {
    ls.Broadcast <- BroadcastMessage{
        LobbyID: lobbyID,
        Message: joinMsg,
    }
}()
```

**Key Points**:
- Goroutines are cheap (2KB stack size vs 1MB+ for OS threads)
- Thousands can run concurrently
- Managed by Go scheduler, not OS
- Main function ending kills all goroutines

---

### 2. Channels
**What**: Pipes for communication between goroutines

**Syntax**:
```go
// Declaration
ch := make(chan Type)           // Unbuffered channel
ch := make(chan Type, size)     // Buffered channel

// Operations
ch <- value                     // Send (blocks if full)
value := <-ch                   // Receive (blocks if empty)
close(ch)                       // Close channel
```

**Example from our project**:
```go
type LobbyService struct {
    Register   chan *models.Client      // Client registration
    Unregister chan *models.Client      // Client removal
    Broadcast  chan BroadcastMessage    // Message broadcasting
}

// Sending to channel
ls.Register <- client

// Receiving from channel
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

**Key Points**:
- Unbuffered: Sender blocks until receiver ready
- Buffered: Sender blocks only when buffer full
- `select` waits on multiple channels
- Closed channels return zero value

---

### 3. Mutex (sync.RWMutex)
**What**: Lock mechanism for thread-safe data access

**Syntax**:
```go
import "sync"

type MyStruct struct {
    data map[string]int
    mu   sync.RWMutex      // Read-Write Mutex
}

// Write operations (exclusive lock)
func (m *MyStruct) Write(key string, value int) {
    m.mu.Lock()           // Acquire exclusive lock
    defer m.mu.Unlock()   // Release lock when function returns
    m.data[key] = value
}

// Read operations (shared lock)
func (m *MyStruct) Read(key string) int {
    m.mu.RLock()          // Acquire read lock (multiple readers allowed)
    defer m.mu.RUnlock()  // Release read lock
    return m.data[key]
}
```

**Example from our project**:
```go
type Lobby struct {
    Users   map[string]*User
    Clients map[string]*Client
    mu      sync.RWMutex
}

func (l *Lobby) AddUser(email string) *User {
    l.mu.Lock()           // Exclusive write lock
    defer l.mu.Unlock()   
    
    user := &User{Email: email}
    l.Users[email] = user
    return user
}

func (l *Lobby) GetUserCount() int {
    l.mu.RLock()          // Shared read lock
    defer l.mu.RUnlock()
    return len(l.Users)
}
```

**Key Points**:
- `Lock()` / `Unlock()`: Exclusive access (write)
- `RLock()` / `RUnlock()`: Shared access (read)
- Multiple readers allowed, only one writer
- `defer` ensures unlock even if panic occurs

---

### 4. Defer Statement
**What**: Execute function when surrounding function returns

**Syntax**:
```go
func example() {
    defer cleanup()    // Executes when example() returns
    // ... do work
}   // cleanup() called here
```

**Example from our project**:
```go
func (l *Lobby) GetUsers() []string {
    l.mu.RLock()
    defer l.mu.RUnlock()   // Auto-unlock when function returns
    
    // Even if we return early, unlock still happens
    if len(l.Users) == 0 {
        return nil
    }
    
    return getUserList(l.Users)
}   // RUnlock() called here automatically
```

**Key Points**:
- LIFO order (Last In, First Out)
- Commonly used with mutex unlocking
- Executed even if function panics
- Arguments evaluated immediately

---

### 5. Select Statement
**What**: Multiplexes multiple channel operations

**Syntax**:
```go
select {
case val := <-ch1:
    // Handle ch1
case val2 := <-ch2:
    // Handle ch2
case ch3 <- value:
    // Send to ch3
default:
    // If no channel ready (non-blocking)
}
```

**Example from our project**:
```go
func (ls *LobbyService) Run() {
    for {
        select {
        case client := <-ls.Register:
            ls.handleRegister(client)
            
        case client := <-ls.Unregister:
            ls.handleUnregister(client)
            
        case broadcastMsg := <-ls.Broadcast:
            ls.handleBroadcast(broadcastMsg)
        }
    }
}
```

**Key Points**:
- Blocks until one case can proceed
- Random choice if multiple ready
- `default` makes it non-blocking
- Common pattern for event loops

---

## Fiber Framework

### 1. Fiber App Creation
```go
import "github.com/gofiber/fiber/v2"

app := fiber.New(fiber.Config{
    AppName: "Chat Fiber v1.0",
})
```

### 2. Routing
```go
// Static files
app.Static("/", "./static")

// HTTP methods
app.Get("/path", handler)
app.Post("/path", handler)
app.Put("/path", handler)
app.Delete("/path", handler)

// Route groups
api := app.Group("/api")
api.Post("/login", authHandler.Login)
api.Get("/status", statusHandler.GetStatus)
```

### 3. Handler Functions
```go
func Handler(c *fiber.Ctx) error {
    // Get query parameters
    email := c.Query("email")
    
    // Get route parameters
    id := c.Params("id")
    
    // Parse JSON body
    var data MyStruct
    if err := c.BodyParser(&data); err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error": "Invalid input",
        })
    }
    
    // Return JSON response
    return c.Status(200).JSON(fiber.Map{
        "success": true,
        "data": data,
    })
}
```

### 4. Middleware
```go
// Global middleware
app.Use(logger.New())
app.Use(corsMiddleware())

// Route-specific middleware
app.Use("/admin", adminAuth)

// Custom middleware
func corsMiddleware() fiber.Handler {
    return func(c *fiber.Ctx) error {
        c.Set("Access-Control-Allow-Origin", "*")
        return c.Next()  // Continue to next handler
    }
}
```

### 5. Context Methods
```go
// Request
c.Method()                 // GET, POST, etc.
c.Path()                   // /api/login
c.IP()                     // Client IP
c.Get("User-Agent")        // Headers
c.Query("key")             // Query params
c.Params("id")             // Route params
c.BodyParser(&struct)      // Parse body

// Response
c.Status(200)              // Set status code
c.JSON(data)               // Send JSON
c.SendString("text")       // Send text
c.Redirect("/path")        // Redirect
c.Set("Header", "value")   // Set header
```

---

## WebSocket Concepts

### 1. WebSocket Upgrade
```go
import "github.com/gofiber/websocket/v2"

// Check if upgrade request
app.Use("/ws", func(c *fiber.Ctx) error {
    if websocket.IsWebSocketUpgrade(c) {
        return c.Next()
    }
    return fiber.ErrUpgradeRequired
})

// Upgrade to WebSocket
app.Get("/ws", websocket.New(handler))
```

### 2. WebSocket Handler
```go
func HandleWebSocket(c *websocket.Conn) {
    // c is the WebSocket connection
    
    // Read message
    var msg Message
    err := c.ReadJSON(&msg)
    
    // Write message
    err = c.WriteJSON(response)
    
    // Close connection
    c.Close()
}
```

### 3. ReadPump Pattern
**Purpose**: Continuously read messages from WebSocket

```go
func ReadPump(client *Client) {
    defer func() {
        // Cleanup when connection closes
        unregisterClient(client)
        client.Conn.Close()
    }()
    
    for {
        var msg Message
        err := client.Conn.ReadJSON(&msg)
        if err != nil {
            // Connection closed or error
            break
        }
        
        // Process message
        handleMessage(msg)
    }
}
```

**Key Points**:
- Blocks waiting for messages
- Runs in dedicated goroutine
- Cleans up on connection close
- Detects disconnections

### 4. WritePump Pattern
**Purpose**: Continuously write messages to WebSocket

```go
func WritePump(client *Client) {
    defer func() {
        // Cleanup
        client.Conn.Close()
    }()
    
    for message := range client.Send {
        err := client.Conn.WriteJSON(message)
        if err != nil {
            // Connection closed or error
            return
        }
    }
}
```

**Key Points**:
- Reads from buffered channel
- Blocks when no messages
- Runs in dedicated goroutine
- One writer per connection

### 5. Hub Pattern (Our LobbyService)
**Purpose**: Central manager for all WebSocket connections

```go
type Hub struct {
    clients    map[string]*Client
    register   chan *Client
    unregister chan *Client
    broadcast  chan Message
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.clients[client.ID] = client
            
        case client := <-h.unregister:
            delete(h.clients, client.ID)
            close(client.Send)
            
        case message := <-h.broadcast:
            for _, client := range h.clients {
                client.Send <- message
            }
        }
    }
}
```

---

## Common Patterns in Our Project

### 1. Channel-Based Communication
```go
// Service with channels
type LobbyService struct {
    Register   chan *Client
    Unregister chan *Client
    Broadcast  chan BroadcastMessage
}

// Send to channel (non-blocking with goroutine)
go func() {
    ls.Broadcast <- BroadcastMessage{
        LobbyID: lobbyID,
        Message: msg,
    }
}()
```

### 2. Thread-Safe Data Access
```go
// Always use mutex for shared data
func (l *Lobby) AddClient(email string, client *Client) {
    l.mu.Lock()
    defer l.mu.Unlock()
    l.Clients[email] = client
}

func (l *Lobby) GetAllClients() map[string]*Client {
    l.mu.RLock()
    defer l.mu.RUnlock()
    
    // Return copy, not reference
    clients := make(map[string]*Client)
    for k, v := range l.Clients {
        clients[k] = v
    }
    return clients
}
```

### 3. Timer-Based Events
```go
// Start timer in background
go func() {
    time.Sleep(2 * time.Minute)
    // Do something after 2 minutes
    startVoting()
}()

// Ticker for periodic checks
ticker := time.NewTicker(1 * time.Second)
defer ticker.Stop()

for {
    select {
    case <-ticker.C:
        // Runs every second
        checkCondition()
    case <-timeout:
        // Timeout reached
        return
    }
}
```

### 4. Error Handling
```go
// Check errors immediately
result, err := doSomething()
if err != nil {
    log.Printf("Error: %v", err)
    return err
}

// Use errors in Fiber
if err := c.BodyParser(&req); err != nil {
    return c.Status(400).JSON(fiber.Map{
        "error": "Invalid request",
    })
}
```

### 5. Graceful Cleanup
```go
// Use defer for cleanup
func processClient(client *Client) {
    defer func() {
        client.Conn.Close()
        log.Printf("Client %s cleaned up", client.Email)
    }()
    
    // Process client
    // Cleanup happens automatically when function returns
}
```

---

## Performance Tips

### 1. Goroutine Best Practices
```go
// ✅ Good: Controlled goroutines
for i := 0; i < 10; i++ {
    go processItem(i)
}

// ❌ Bad: Unlimited goroutines
for item := range hugeList {
    go processItem(item)  // Could spawn millions!
}
```

### 2. Channel Buffering
```go
// Unbuffered: Synchronous communication
ch := make(chan int)

// Buffered: Async up to buffer size
ch := make(chan int, 100)

// Our project uses buffered for client messages
Send: make(chan Message, 256)
```

### 3. Select with Timeout
```go
select {
case msg := <-ch:
    handleMessage(msg)
case <-time.After(5 * time.Second):
    log.Println("Timeout waiting for message")
}
```

### 4. Non-Blocking Send
```go
// Blocking (waits if channel full)
ch <- value

// Non-blocking (skips if channel full)
select {
case ch <- value:
    // Sent successfully
default:
    // Channel full, skip
}
```

---

## Common Mistakes to Avoid

### 1. Forgetting to Unlock Mutex
```go
// ❌ Bad: Mutex never unlocked if early return
func bad(l *Lobby) {
    l.mu.Lock()
    if condition {
        return  // FORGOT TO UNLOCK!
    }
    l.mu.Unlock()
}

// ✅ Good: defer ensures unlock
func good(l *Lobby) {
    l.mu.Lock()
    defer l.mu.Unlock()
    if condition {
        return  // Unlock happens automatically
    }
}
```

### 2. Closing Channels Prematurely
```go
// ❌ Bad: Close channel with active senders
close(ch)
ch <- value  // PANIC: send on closed channel

// ✅ Good: Only sender closes channel
// Receivers check for closure
for value := range ch {
    // Stops when channel closed
}
```

### 3. Race Conditions
```go
// ❌ Bad: No synchronization
counter := 0
go func() { counter++ }()
go func() { counter++ }()

// ✅ Good: Use mutex
var mu sync.Mutex
mu.Lock()
counter++
mu.Unlock()
```

### 4. Goroutine Leaks
```go
// ❌ Bad: Goroutine never exits
go func() {
    for {
        // No break condition!
        doWork()
    }
}()

// ✅ Good: Exit condition
done := make(chan bool)
go func() {
    for {
        select {
        case <-done:
            return
        default:
            doWork()
        }
    }
}()
// Later: done <- true
```

---

## Debugging Tips

### 1. Logging
```go
import "log"

log.Printf("User %s joined lobby %s", email, lobbyID)
log.Printf("Error: %v", err)
```

### 2. Race Detector
```bash
go run -race main.go
go test -race
```

### 3. Deadlock Detection
Go runtime detects deadlocks when all goroutines are blocked:
```
fatal error: all goroutines are asleep - deadlock!
```

---

## Quick Reference

### Go Syntax
| Concept | Syntax |
|---------|--------|
| Goroutine | `go func()` |
| Channel | `make(chan Type, size)` |
| Send | `ch <- value` |
| Receive | `value := <-ch` |
| Select | `select { case x := <-ch: }` |
| Lock | `mu.Lock(); defer mu.Unlock()` |
| Defer | `defer cleanup()` |

### Fiber Syntax
| Concept | Syntax |
|---------|--------|
| Route | `app.Get("/path", handler)` |
| JSON | `c.JSON(fiber.Map{})` |
| Status | `c.Status(200)` |
| Query | `c.Query("key")` |
| Body | `c.BodyParser(&data)` |
| Middleware | `app.Use(middleware)` |

### WebSocket Syntax
| Concept | Syntax |
|---------|--------|
| Upgrade | `websocket.New(handler)` |
| Read | `c.ReadJSON(&msg)` |
| Write | `c.WriteJSON(msg)` |
| Close | `c.Close()` |

---

## Further Reading

- [Go by Example](https://gobyexample.com/)
- [Effective Go](https://golang.org/doc/effective_go)
- [Fiber Documentation](https://docs.gofiber.io/)
- [WebSocket RFC](https://tools.ietf.org/html/rfc6455)
