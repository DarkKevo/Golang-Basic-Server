# Go Hexagonal CRUD API

A clean, modular User Management CRUD REST API built with **Go**, **Gin Web Framework**, and **GORM** following **Hexagonal Architecture (Ports and Adapters)** principles.

---

## 🏛️ Architecture Overview

The project is structured according to **Hexagonal Architecture (Clean Architecture / Ports & Adapters)**, ensuring strict separation of concerns, high testability, and decoupling of core business rules from external frameworks and database drivers.

```text
                     ┌─────────────────────────────────────────┐
                     │          DRIVING ADAPTERS (HTTP)        │
                     │   Gin Handlers & Request DTOs (binding) │
                     └────────────────────┬────────────────────┘
                                          │
                                          ▼ (calls)
                     ┌─────────────────────────────────────────┐
                     │          DRIVING PORTS (Input)          │
                     │          ForUsersPort (Interface)       │
                     └────────────────────┬────────────────────┘
                                          │
                                          ▼ (implemented by)
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                                   APPLICATION CORE                                     │
│                                      UsersCore                                         │
│          - Business Validation (duplicate email, user existence)                      │
│          - Domain Entities (User) & Sentinel Domain Errors                             │
└─────────────────────────────────────────┬──────────────────────────────────────────────┘
                                          │
                                          ▼ (calls)
                     ┌─────────────────────────────────────────┐
                     │          DRIVEN PORTS (Output)          │
                     │        ForUsersProcess (Interface)      │
                     └────────────────────┬────────────────────┘
                                          │
                                          ▼ (implemented by)
                     ┌─────────────────────────────────────────┐
                     │         DRIVEN ADAPTERS (Database)      │
                     │     GORM Repository (SQLite / SQL)      │
                     └─────────────────────────────────────────┘
```

### Architectural Layers

1. **Domain Entities (`src/userService/entities/`):**
   * Pure Go structs (`User`) representing the business model, completely free of framework-specific tags or external dependencies.
2. **Ports (`src/userService/ports/`):**
   * **Driving Ports (`drivers/`):** Interfaces defining the primary capabilities exposed by the application core to the outside world (`ForUsersPort`).
   * **Driven Ports (`drivens/`):** Interfaces defining outbound operations required by the core for persistence (`ForUsersProcess`).
3. **Application Core / Use Cases (`src/userService/app/`):**
   * Business logic (`UsersCore`) that implements the Driving Port and orchestrates domain operations by calling Driven Ports with `context.Context`.
4. **Driven Adapters (`src/userService/adapters/drivens/`):**
   * Persistence implementation (`GormRepository`) mapping domain entities to database models (`UserGORM`) with GORM struct tags.
5. **Driving Adapters (`src/userService/adapters/drivers/`):**
   * HTTP Delivery layer using Gin (`UserHandler`), DTOs with `binding` tags for request validation, and route definitions.
6. **Shared Kernel (`src/shared/errors/`):**
   * Centralized sentinel domain errors (`ErrEmailAlreadyExists`, `ErrUserNotFound`) mapped to appropriate HTTP status codes via `errors.Is()`.
7. **Composition Root (`main.go`):**
   * Pure Dependency Injection wiring up database connection, repositories, core services, handlers, and router.

---

## 📁 Project Structure

```text
.
├── app.db                               # Local SQLite database file (auto-generated)
├── go.mod
├── go.sum
├── main.go                              # Composition Root & Entrypoint
├── README.md
└── src/
    ├── shared/
    │   └── errors/
    │       └── errors.go                # Centralized Sentinel Domain Errors
    └── userService/
        ├── entities/
        │   └── user_entity.go           # Domain Entity (Clean Business Model)
        ├── ports/
        │   ├── drivers/
        │   │   └── forUsers_port.go     # Inbound (Driving) Interface
        │   └── drivens/
        │       └── forUsers_process.go  # Outbound (Driven) Interface
        ├── app/
        │   └── users_core.go            # Application Core (Business Logic)
        └── adapters/
            ├── drivens/
            │   └── users_repository.go  # Database Adapter (GORM + SQLite)
            └── drivers/
                └── users_routes.go      # HTTP Adapter (Gin Handlers & DTOs)
```

---

## 🚀 Tech Stack

* **Language:** Go `1.26+`
* **HTTP Framework:** [Gin Web Framework](https://github.com/gin-gonic/gin)
* **ORM:** [GORM](https://gorm.io/)
* **Database Driver:** SQLite (`gorm.io/driver/sqlite`)
* **Validation:** Gin Struct Tag Validation (`go-playground/validator`)

---

## 📡 API Endpoints & Reference

Base URL: `http://localhost:3000/api/v1`

### 1. Create User
* **Method:** `POST`
* **Path:** `/users`
* **Request Body:**
  ```json
  {
    "nombre": "Kevin",
    "apellido": "Dark",
    "correo": "kevin@gmail.com",
    "clave": "secret123",
    "rol": "user"
  }
  ```
* **Validation Rules:**
  * `nombre`: string, required
  * `apellido`: string, required
  * `correo`: string, required, email format
  * `clave`: string, required, min 6 characters
  * `rol`: string, optional (defaults to `'user'`)
* **Responses:**
  * `201 Created`: User created successfully
  * `400 Bad Request`: Payload validation failed
  * `409 Conflict`: Email already registered (`ErrEmailAlreadyExists`)

---

### 2. List Users (Paginated)
* **Method:** `GET`
* **Path:** `/users?page=1&limit=10`
* **Query Parameters:**
  * `page` (optional, default: `1`): Page number
  * `limit` (optional, default: `10`): Items per page
* **Responses:**
  * `200 OK`: Returns array of users

---

### 3. Get User by ID
* **Method:** `GET`
* **Path:** `/users/:id`
* **Responses:**
  * `200 OK`: Returns user details
  * `400 Bad Request`: Invalid ID format
  * `404 Not Found`: User not found (`ErrUserNotFound`)

---

### 4. Update User
* **Method:** `PUT`
* **Path:** `/users/:id`
* **Request Body:**
  ```json
  {
    "nombre": "Kevin Updated",
    "apellido": "Dark Updated",
    "correo": "kevin.updated@gmail.com"
  }
  ```
* **Responses:**
  * `200 OK`: User updated successfully
  * `400 Bad Request`: Validation error or invalid ID
  * `404 Not Found`: User not found (`ErrUserNotFound`)
  * `409 Conflict`: Email belongs to another user (`ErrEmailAlreadyExists`)

---

### 5. Delete User
* **Method:** `DELETE`
* **Path:** `/users/:id`
* **Responses:**
  * `200 OK`: User deleted successfully
  * `400 Bad Request`: Invalid ID
  * `404 Not Found`: User not found (`ErrUserNotFound`)

---

## 🛠️ Getting Started

### Prerequisites
* [Go](https://go.dev/dl/) installed (version 1.20+)

### Installation & Run

1. Clone or navigate to the repository directory:
   ```bash
   cd DARKKEVO_CRUD_GOLANG
   ```

2. Download and verify Go dependencies:
   ```bash
   go mod tidy
   ```

3. Start the application server:
   ```bash
   go run main.go
   ```

4. The server will start listening at:
   ```text
   [GIN-debug] Listening and serving HTTP on :3000
   ```

---

## 🧪 Testing with cURL

```bash
# 1. Create a user
curl -X POST http://localhost:3000/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"nombre":"Kevin","apellido":"Dark","correo":"kevin@gmail.com","clave":"123456"}'

# 2. List all users
curl http://localhost:3000/api/v1/users

# 3. Get user by ID
curl http://localhost:3000/api/v1/users/1

# 4. Update user
curl -X PUT http://localhost:3000/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{"nombre":"Kevin Updated","correo":"kevin.new@gmail.com"}'

# 5. Delete user
curl -X DELETE http://localhost:3000/api/v1/users/1
```

---

## 🗺️ Roadmap & Next Steps

- [ ] **Password Hashing:** Integrate `golang.org/x/crypto/bcrypt` during user creation.
- [ ] **Response Sanitization:** Implement `UserResponseDTO` to strip sensitive credentials (`clave`) from output payloads.
- [ ] **Authentication & JWT:** Add `POST /api/v1/auth/login` endpoint and generate signed JWT tokens.
- [ ] **Authorization Middleware:** Protect restricted routes with a JWT verification middleware.
- [ ] **Environment Configuration:** Load configurations via `.env` files.
- [ ] **Unit Tests:** Mock Driven Ports to test `UsersCore` business rules independently.
