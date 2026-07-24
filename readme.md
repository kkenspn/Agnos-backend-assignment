# Agnos Backend Assignment

Backend API developed with **Go**, **Gin**, **PostgreSQL**, **GORM**, and **JWT Authentication**.

---

# Features

- Staff Registration
- Staff Login
- JWT Authentication
- Protected API
- Patient Search
- Search by:
  - National ID
  - Passport ID
  - First Name
  - Last Name
  - Phone Number
  - Email
- Hospital-based Data Isolation
- Unit Test

---

# Tech Stack

- Go
- Gin Framework
- PostgreSQL
- GORM
- JWT
- Testify

---

# Project Structure

```
agnos-backend/
│
├── cmd/
│   └── server/
│
├── database/
│
├── handlers/
│
├── middleware/
│
├── models/
│
├── routes/
│
├── tests/
│
├── utils/
│
├── go.mod
├── go.sum
├── README.md
└── .env.example
```

---

# Prerequisites

- Go 1.24+
- PostgreSQL 15+
- Git

---

# Installation

Clone repository

```bash
git clone https://github.com/<your-username>/agnos-backend-assignment.git
```

Move into project

```bash
cd agnos-backend-assignment
```

Install dependencies

```bash
go mod tidy
```

---

# Environment Variables

Create a `.env` file from `.env.example`

Example

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=agnos

JWT_SECRET=your_secret_key
```

---

# Database

Create PostgreSQL database

```
agnos
```

Run the application

```bash
go run cmd/server/main.go
```

Application will start at

```
http://localhost:8080
```

---

# API Endpoints

## Register Staff

**POST**

```
/staff/create
```

Example Request

```json
{
  "username": "admin",
  "password": "1234",
  "hospital": "Agnos Hospital"
}
```

---

## Login

**POST**

```
/staff/login
```

Example Request

```json
{
  "username": "admin",
  "password": "1234",
  "hospital": "Agnos Hospital"
}
```

Example Response

```json
{
  "token": "<JWT_TOKEN>"
}
```

---

## Search Patient

**GET**

```
/patient/search
```

Authorization

```
Bearer <JWT_TOKEN>
```

Supported Query Parameters

```
national_id
passport_id
first_name
last_name
phone
email
```

Example

```
GET /patient/search?first_name=John
```

---

# Run Tests

```bash
go test ./...
```

---

# Notes

- Passwords are stored using bcrypt hashing.
- JWT is required for protected APIs.
- Staff can only access patients from the same hospital.

---

# Author

Suphanat Panprommin