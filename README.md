# Link Storage API

A simple web server built with Go and Gin framework that provides JWT-based authentication for users to store and manage their links.

## Features

- User registration and login with JWT authentication
- Full CRUD operations for links (Create, Read, Update, Delete)
- PostgreSQL database with GORM ORM
- URL validation for all links
- Users can only access their own links
- Secure password hashing with bcrypt

## Prerequisites

- Go 1.20 or higher
- PostgreSQL database

## Setup

1. Clone the repository and navigate to the project:
```bash
cd be/
```

2. Copy the example environment file and configure it:
```bash
cp .env.example .env
```

3. Edit `.env` with your PostgreSQL credentials:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=link_storage
DB_SSL_MODE=disable
JWT_SECRET=your_super_secret_key_change_this_in_production_min_32_characters
SERVER_PORT=8080
```

4. Install dependencies:
```bash
go mod tidy
```

5. Run the application:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication

#### Register
```bash
POST /api/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

#### Login
```bash
POST /api/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

Response includes JWT token:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "uuid",
    "email": "user@example.com"
  }
}
```

### Links (Protected - Requires Authorization Header)

All link endpoints require the JWT token in the Authorization header:
```
Authorization: Bearer <your_jwt_token>
```

#### Create Link
```bash
POST /api/links
Content-Type: application/json
Authorization: Bearer <token>

{
  "url": "https://example.com",
  "title": "Example Website"
}
```

#### Get All Links
```bash
GET /api/links
Authorization: Bearer <token>
```

#### Get Single Link
```bash
GET /api/links/:id
Authorization: Bearer <token>
```

#### Update Link
```bash
PUT /api/links/:id
Content-Type: application/json
Authorization: Bearer <token>

{
  "url": "https://newurl.com",
  "title": "New Title"
}
```

#### Delete Link
```bash
DELETE /api/links/:id
Authorization: Bearer <token>
```

## Example Usage with cURL

### 1. Register a new user
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

### 3. Create a link (replace `<token>` with the JWT from login)
```bash
curl -X POST http://localhost:8080/api/links \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{
    "url": "https://github.com",
    "title": "GitHub"
  }'
```

### 4. Get all links
```bash
curl http://localhost:8080/api/links \
  -H "Authorization: Bearer <token>"
```

## Project Structure

```
be/
├── config/         # Database configuration
├── controllers/    # HTTP handlers
├── middleware/     # Auth middleware
├── models/         # Database models
├── routes/         # Route definitions
├── utils/          # JWT utilities
├── main.go         # Application entry point
├── .env.example    # Environment variables template
└── README.md       # This file
```

## Database Schema

### Users Table
- id: UUID (Primary Key)
- email: VARCHAR (Unique)
- password_hash: VARCHAR
- created_at: TIMESTAMP
- updated_at: TIMESTAMP

### Links Table
- id: UUID (Primary Key)
- user_id: UUID (Foreign Key)
- url: VARCHAR
- title: VARCHAR
- created_at: TIMESTAMP
- updated_at: TIMESTAMP

## Security Features

- Passwords hashed with bcrypt (cost factor 10)
- JWT tokens with 24-hour expiration
- URL validation (only http/https allowed)
- Users can only access their own resources
- Protected routes with JWT middleware
