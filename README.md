# 🧠 Go — Concepts and Tricks for OOP Developers  
**By [NRLacerda](https://github.com/NRLacerda)**  

---

## 🔹 Pointer vs Copy

When passing an argument to a method in Go, you have two options:

```go
(d *Datatype)
(d Datatype)
```

The difference relies only on the **reference type**:

- Using `*Datatype` → You’re referring to the **original structure** (by pointer).  
- Using `Datatype` → You’re passing a **copy** of the structure.  
  Any change made inside the method won’t affect the original one.

### Example

```go
type User struct {
    Name string
}

func (u User) SetName(name string) {
    u.Name = name
    // This method copies the values inside the pointer passed into a new one.
    // Changing it does NOT reflect on the original struct.
}

func (u *User) SetName(name string) {
    u.Name = name
    // This method changes the original struct (via pointer reference).
}
```

---

## 🌐 HTTP Handling in Go

Go doesn’t have “pre-done” HTTP handlers like some high-level frameworks —  
you handle the **request and response streams** directly.

### Example — Handling HTTP Methods

```go
switch r.Method {
case http.MethodPost:
    doSomething()
default:
    http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}
```

### Example — Writing a JSON Response

```go
func IsAlive(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]bool{"status": true})
    /*
    This returns:
    {
        "status": true
    }
    */
}
```

### Why This Way?
This design serves **performance**:  
It avoids adding extra layers of abstraction and writes **directly to the response stream**.

---

## 📦 Module Management

Go doesn’t require an external package manager like `npm` or `pip` —  
dependency management is built directly into the **Go SDK**.

Example of a `go.mod` file:

```go
module example.com/myapp

go 1.25.3

require (
    github.com/gin-gonic/gin v1.10.0
)
```

### Notes
- Each module declares its own namespace.  
- Dependencies are automatically downloaded with `go mod tidy`.

---

## 🧵 “Don’t Communicate by Sharing Memory — Share Memory by Communicating”  
*(DCSMSMC — The Go Concurrency Philosophy)*

Most enterprise languages handle concurrency by **sharing memory** across threads.  
That means one thread can modify a variable while another reads it — which can lead to **race conditions**.

Go takes a different approach:

> Each goroutine has its **own memory space**.  
> To exchange data, you use **channels** — safe, typed communication tunnels between goroutines.

---

## ⚙️ Example — Parallel User Update Tasks

Let’s say you want to process the following tasks concurrently:

- Update `lastTimeAccessed` for a user  
- Reset `attemptsAmount` to zero  
- Change `blocked` to `false`

---

### 🌀 Fire and Forget Concurrent Approach

```go
func Login(loginAttempt Login) {
    // Suppose it was successfully logged in
    userId := loginAttempt.UserId

    // Fire and forget: run concurrently, function returns immediately
    go updateLastAccess(userId)
    go resetAttempts(userId)
    go unblockUser(userId)
}
```

⚠️ **Problem:**  
You wouldn’t know if any of these tasks failed — there’s no synchronization.

---

### ⏳ Wait Group Concurrent Approach

```go
import (
    "sync"
)

func Login(loginAttempt Login) {
    var wg sync.WaitGroup
    userId := loginAttempt.UserId

    wg.Add(3) // There you specify the amount of tasks to be performed 

    go func() {
        defer wg.Done() // actualAmountOfTasks - 1 
        updateLastAccess(userId)
    }()

    go func() {
        defer wg.Done()
        resetAttempts(userId)
    }()

    go func() {
        defer wg.Done()
        unblockUser(userId)
    }()

    wg.Wait() // waits for all 3 to finish
}
```

Let’s suppose each task takes **1 second** to finish.  
As you parallelize them, the total execution time will be limited by the **slowest task** — not the sum.  
So this version finishes in about **1 second instead of 3**.

---
