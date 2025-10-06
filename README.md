# Auth Service

Authentication and authorization microservice built with Go, Fiber, and PostgreSQL.  
It supports user registration, login, email verification, password reset, session management, and access control.

---

## Features

- User Registration with Email Verification
- JWT-based Access & Refresh Tokens
- Single-session Login (session replacement)
- Refresh Token Rotation & Blacklisting
- Password Reset via Email
- Password Change (while logged in)
- Secure Logout
- Middleware-protected routes
- Rate Limiting (Fiber-Limiter)
- Audit Logging

---

## Tech Stack

- **Go** with **Fiber** framework
- **PostgreSQL** with GORM
- **JWT** for token management
- **Mailer** for email verification/reset
- **.env** configuration

---

## Setup Instructions

### Prerequisites

- Go 1.18+
- PostgreSQL
- `make` (optional)

### Clone the Repo

```bash
git clone https://github.com/DePixel-Tech-Labs/auth.git
go run ./cmd/  
