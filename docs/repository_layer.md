```go
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &postgresUserRepository{db: db}
}
```

# Why constructor if `UserRepository` is an interface?

Because:

* Interfaces define behavior only.
* Interfaces cannot store data/state.
* Real work is done by a concrete struct.

---

# Interface (contract)

```go
type UserRepository interface {
	Create(user *User) error
	FindByEmail(email string) (*User, error)
}
```

This says:

> “Any type implementing these methods can be used as UserRepository.”

---

# Concrete implementation

```go
type postgresUserRepository struct {
	db *gorm.DB
}
```

This struct:

* stores DB connection
* implements repository methods

---

# Constructor purpose

```go
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &postgresUserRepository{db: db}
}
```

It:

* creates the concrete struct
* injects dependencies (`db`)
* returns it as the interface type

---

# Why return interface instead of struct?

To depend on abstraction, not implementation.

So later you can swap:

```go
postgresUserRepository
```

with:

```go
mongoUserRepository
mockUserRepository
redisUserRepository
```

without changing business logic.

---

# Important Go Concept

Go interfaces are implemented implicitly.

If a struct has all required methods:

```go
Create(...)
FindByEmail(...)
```

then Go automatically treats it as:

```go
UserRepository
```

No `implements` keyword needed.

---

# Architecture Flow

```text
Service Layer
    ↓
UserRepository (interface)
    ↓
postgresUserRepository (implementation)
    ↓
Database
```

---

# Key Takeaway

* Interface = contract
* Struct = actual implementation
* Constructor = creates struct + injects dependencies + returns interface
* This enables clean architecture and easy testing.
