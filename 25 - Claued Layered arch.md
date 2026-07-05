# Clean Layered Architecture in Go Microservices — A Beginner's Guide

---

## 1. The Big Picture

The lecturer is building a **ride-sharing app backend** (like Uber/Ola) in Go using **microservices**. The **Trip Service** is one of the core services — it handles ride/trip logic and communicates via three protocols:

| Protocol | Purpose |
|---|---|
| **HTTP** | External/internal REST communication |
| **gRPC** | Fast service-to-service communication |
| **RabbitMQ** | Async messaging between services |

---

## 2. Folder Structure of the Trip Service

Instead of creating files manually, a script (`go run tools/create_service --name trip`) auto-generates a clean structure:

```
trip-service/
├── cmd/                  → Entry point (main.go lives here)
├── internal/
│   ├── domain/           → Interfaces + business entities (the CONTRACT)
│   ├── infrastructure/   → DB, gRPC, RabbitMQ, HTTP handlers (the IMPLEMENTATION)
│   └── service/          → Core business logic (talks to repository)
└── pkg/
    └── types/            → Shared types reusable across services
```

---

## 3. Clean / Layered Architecture Pattern

Each layer only talks to the one below it:

```
Transport Layer  (HTTP / gRPC / RabbitMQ)
        ↓
   Service Layer  (business logic)
        ↓
  Repository Layer  (database)
```

This keeps code **clean, testable, and easy to change.**

---

## 4. Why HTTP if We Already Have an API Gateway?

The API Gateway is just a **middleman** — it still needs a protocol to talk to internal services.

```
User / Mobile App
      ↓  (HTTP)
  API Gateway
      ↓  (HTTP or gRPC)
  Trip Service
```

Additional reasons the Trip Service has its own HTTP layer:
- **Other services** (e.g. Billing) can call it directly
- **Developers** can test it without the full gateway setup
- **Health checks** — Kubernetes uses `/health` HTTP endpoints to monitor the service

> Think of it like a restaurant: the waiter (API Gateway) takes orders from customers, but the kitchen (Trip Service) still needs a way to receive those orders internally.

---

## 5. What is the "Domain" Folder?

The domain defines the **rules and shapes of your business** — without caring about *how* things are actually done.

### Entities — the "things" your business cares about

```go
type Trip struct {
    ID            string
    PassengerID   string
    DriverID      string
    StartLocation string
    EndLocation   string
    Status        string  // "pending", "active", "completed"
}

type Fare struct {
    TripID   string
    Amount   float64
    Currency string
}
```

### Repository Interface — the "contract" for storing data

```go
// Domain just DEFINES this — it does NOT implement it
type TripRepository interface {
    CreateTrip(trip Trip) error
    GetTripByID(id string) (*Trip, error)
    UpdateTrip(trip Trip) error
}
```

---

## 6. Why is the Interface Called a "Repository"?

**Repository** is a well-known design pattern — it means *"something that can store and retrieve data"* (like a GitHub repo stores code).

The domain defines the **interface (contract)**. The actual implementation lives in `infrastructure/`:

```go
// Infrastructure implements the contract using MongoDB
type MongoTripRepository struct {
    db *mongo.Database
}

func (r *MongoTripRepository) CreateTrip(trip Trip) error {
    // actually saves to MongoDB
}
```

### Why split it this way?
- Domain says: **"I need something that can save trips"**
- Infrastructure says: **"I'll do it using MongoDB"**
- Tomorrow if you switch to PostgreSQL → **domain doesn't change at all** ✅

---

## 7. Quick Mental Model 🧠

| Concept | Simple Meaning |
|---|---|
| **Entity** | The *things* your business talks about (Trip, Fare, Driver) |
| **Repository Interface** | The *rules* for how those things get stored/retrieved |
| **Repository Implementation** | The *actual code* that does the storing (MongoDB, PostgreSQL, etc.) |
| **Service Layer** | The *logic* — e.g. "if no driver available, throw error" |
| **Domain Folder** | Holds entities + interfaces — the **WHAT**, not the **HOW** |

---

## 8. Key Takeaway

> The Trip Service is intentionally built with a **complex, modular structure** because it has complex logic. Simpler services (like the API Gateway) use a **flat structure** — no folders, everything in one place.
>
> The golden rule: **complexity of structure should match complexity of the service.**