# Notepad API - Go REST API with PostgreSQL

A production-ready REST API built with Go, Chi router, PostgreSQL, and JWT authentication.

## Features

- ✅ User authentication (Register/Login) with JWT
- ✅ CRUD operations for notes
- ✅ User ownership verification
- ✅ Pagination support
- ✅ Rate limiting (100 requests/min by default)
- ✅ Request logging
- ✅ Graceful shutdown
- ✅ CORS configuration
- ✅ Input validation
- ✅ Soft delete support

## Tech Stack

- **Go 1.25+**
- **Chi** - HTTP router
- **GORM** - ORM
- **PostgreSQL** - Database
- **JWT** - Authentication
- **bcrypt** - Password hashing

## Installation

1. Clone the repository
2. Install dependencies:

   ```bash
   go mod tidy
   ```

3. Set up PostgreSQL database:

   ```sql
   CREATE DATABASE notepad_db;
   CREATE USER notepad_user WITH PASSWORD 'your_password';
   GRANT ALL PRIVILEGES ON DATABASE notepad_db TO notepad_user;
   ```

4. Configure environment variables in `.env`:

   ```
   PORT=8080
   DATABASE_URL=postgresql://notepad_user:your_password@localhost:5432/notepad_db?sslmode=disable
   JWT_SECRET=your-secret-key
   ENV=development
   ```

5. Run the server:
   ```bash
   go run cmd/api/main.go
   ```

## Project Structure

```
notepad-api/
├── cmd/api/main.go           # Application entry point
├── internal/
│   ├── config/               # Configuration management
│   ├── database/             # Database connection
│   ├── handlers/             # HTTP request handlers
│   ├── middleware/           # Custom middleware
│   ├── models/               # Data models
│   └── utils/                # Helper functions
├── .env                      # Environment variables
└── README.md                 # Documentation
```

## Development

Run with auto-reload (install air first):

```bash
go install github.com/cosmtrek/air@latest
air
```
