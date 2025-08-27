# Authentication
Authentication in REST API using golang

## 📌 Introduction

Authentication is the backbone of **secure REST APIs**. In Golang, we can use standard library `net/http` along with popular routers like **Gorilla Mux** to implement different authentication mechanisms.

This guide covers **Basic Auth, Token Auth, JWT, OAuth2, API Keys, and Session-based auth**, with industry-style explanations, middleware usage, interview insights, and comparison tables.

---

## 📦 Why Gorilla Mux?

* **Production-ready** router, widely used in real projects
* Features: route variables, middlewares, sub-routers, path-based auth separation
* Easy to plug in middleware for authentication/authorization
* **Standard industry practice** for Go REST APIs (although Gin is also popular)

---

## 🔑 Authentication Mechanisms in Golang REST APIs

### 1. Basic Authentication

* **How it works**: Username\:Password → Base64 encoded → `Authorization: Basic <encoded>` sent with every request
* **First endpoint**: User directly calls a protected resource → Server replies `401 + WWW-Authenticate` → Client retries with credentials
* **Middleware role**: Parse `Authorization` header, decode, validate user
* **Pros**:

  * Very simple, stateless
  * No extra token storage needed
* **Cons**:

  * Password sent on every request
  * Must use **HTTPS**
  * No token revocation

**Industry usage**: Internal services, prototypes, admin panels behind VPN.

---

### 2. Token-Based Authentication

* **How it works**: User logs in → Server generates token → Token stored client-side → Sent in `Authorization: Token <value>`
* **Pros**: Avoids sending password every time
* **Cons**: Tokens must be stored securely & rotated
* **Industry usage**: Legacy APIs, internal service-to-service

---

### 3. JWT (JSON Web Token)

* **How it works**: User logs in → Server generates JWT signed with secret/private key → JWT includes claims (userID, role, expiry) → Client sends `Authorization: Bearer <jwt>`
* **Pros**:

  * Stateless (no session storage)
  * Widely supported in web & mobile apps
  * Can include roles/permissions in token
* **Cons**:

  * Token revocation is tricky
  * Must rotate/refresh tokens securely
* **Industry usage**: Most common in **microservices & public APIs**

---

### 4. OAuth2.0 / OpenID Connect

* **How it works**: Delegated login (Google, GitHub, Facebook, etc.) → Get access token → Call APIs using `Bearer <token>`
* **Pros**: Industry standard for SSO (single sign-on)
* **Cons**: Complex setup, token management overhead
* **Industry usage**: Login with Google/GitHub, large scale APIs

---

### 5. API Keys

* **How it works**: Client gets a unique API key → Sends with every request in headers or query
* **Pros**:

  * Easy for service-to-service calls
  * Simple metering/usage tracking
* **Cons**:

  * Not tied to user identity
  * If leaked, anyone can use
* **Industry usage**: Public APIs (weather, payments, SaaS)

---

### 6. Session-Based Authentication

* **How it works**: User logs in → Server stores session in DB/Redis → Sends session ID as `Set-Cookie` → Client uses cookie automatically
* **Pros**: Traditional & secure (with HTTPS + HttpOnly cookies)
* **Cons**: Requires server to maintain state
* **Industry usage**: Web apps (non-SPA), older systems

---

## ⚙️ Middleware in Gorilla Mux

Why middleware?

* Centralized authentication logic
* DRY (don’t repeat auth checks in every handler)
* Easy to swap strategies (Basic → JWT → OAuth2)
* Attaches user info to request context

**Flow in Gorilla Mux:**

1. First request → middleware checks `Authorization` (or cookie/session)
2. Validates credentials/token
3. Injects user info into `context.Context`
4. Calls the next handler if valid, else `401 Unauthorized`

---

## 🛠 Example Flow (Basic Auth in Gorilla Mux)

1. User requests `/profile`
2. Server responds `401 Unauthorized` + `WWW-Authenticate: Basic realm="restricted"`
3. Client retries with header:

   ```
   Authorization: Basic dXNlcjpwYXNz
   ```
4. Middleware validates username/password (bcrypt check)
5. Handler executes with user info in context

---

## 🧠 Interview Questions

### Conceptual

1. What is the difference between Basic Auth and JWT?
2. Why is Base64 not secure in Basic Auth?
3. How do we securely store passwords in Go?
4. What is `WWW-Authenticate` header?
5. When would you prefer OAuth2 over JWT?
6. What is the role of middleware in authentication?
7. How would you implement role-based access control (RBAC)?
8. How do you revoke JWT tokens?

### Practical

1. Show me Basic Auth implementation in Go with Gorilla Mux.
2. How do you secure REST APIs with HTTPS?
3. How do you protect APIs against brute-force?
4. Explain migration path: Basic Auth → JWT → OAuth2.

---

## ✅ When to Use Which Mechanism

* **Basic Auth** → Internal services, admin panels (HTTPS required)
* **Token Auth** → Quick APIs without full JWT infra
* **JWT** → Public APIs, stateless microservices
* **OAuth2** → Third-party login, delegated access
* **API Keys** → Public data/service APIs
* **Sessions** → Traditional web apps

---

## 🔁 Pros & Cons Summary

| Mechanism      | Pros                                 | Cons                         | State     | Use Cases               |
| -------------- | ------------------------------------ | ---------------------------- | --------- | ----------------------- |
| **Basic Auth** | Simple, stateless                    | Password every request, weak | Stateless | Internal tools          |
| **Token Auth** | No password reuse, simpler than JWT  | Token storage needed         | Stateless | Legacy APIs             |
| **JWT**        | Stateless, scalable, includes claims | Revocation tricky            | Stateless | Public APIs, mobile     |
| **OAuth2**     | Secure, delegated login              | Complex setup                | Stateless | Login with Google, SaaS |
| **API Keys**   | Simple, metering                     | Not tied to identity         | Stateless | Public/3rd-party APIs   |
| **Session**    | Secure, mature, works with cookies   | Server state required        | Stateful  | Web apps                |

---

## 🧯 Security Checklist (Industry)

* [ ] Always use **HTTPS**
* [ ] Hash passwords with bcrypt/scrypt/Argon2
* [ ] Rate limiting & lockouts for brute-force
* [ ] Do not log `Authorization` headers
* [ ] Use role-based access (RBAC)
* [ ] Store secrets in Vault/Secret Manager, not in code
* [ ] Use structured logging + tracing for observability

---

## 📚 References

* [RFC 7617: Basic Auth](https://datatracker.ietf.org/doc/html/rfc7617)
* [OAuth2 RFC 6749](https://datatracker.ietf.org/doc/html/rfc6749)
* [Gorilla Mux](https://github.com/gorilla/mux)
* [golang.org/x/crypto/bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)

---
