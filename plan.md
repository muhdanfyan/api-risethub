# RisetHub API - Development Plan

## Overview
Backend API untuk RisetHub menggunakan Go dengan MySQL database.

---

## Tech Stack
- **Language**: Go 1.21+
- **Framework**: Gin (HTTP Router)
- **Database**: MySQL (localhost, root, no password)
- **ORM**: GORM
- **Authentication**: JWT

---

## Project Structure
```
api.risethub/
├── cmd/
│   └── server/
│       └── main.go          # Entry point
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration
│   ├── database/
│   │   └── mysql.go         # DB connection
│   ├── handlers/
│   │   ├── auth.go
│   │   ├── courses.go
│   │   ├── locations.go
│   │   ├── permits.go
│   │   └── testimonials.go
│   ├── middleware/
│   │   └── auth.go          # JWT middleware
│   ├── models/
│   │   ├── user.go
│   │   ├── course.go
│   │   ├── location.go
│   │   ├── permit.go
│   │   └── testimonial.go
│   └── routes/
│       └── routes.go        # Route definitions
├── go.mod
├── go.sum
├── .env
└── plan.md
```

---

## Database Configuration
```
Host: localhost
Port: 3306
User: root
Password: (empty)
Database: risethub
```

---

## API Endpoints

### Authentication
| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/auth/register` | Register new user |
| POST | `/api/auth/login` | Login user |
| GET | `/api/auth/me` | Get current user |
| PUT | `/api/auth/profile` | Update profile |

### Courses
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/courses` | List all courses |
| GET | `/api/courses/:slug` | Get course detail |
| GET | `/api/courses/highlighted` | Get highlighted courses |
| POST | `/api/courses/:id/enroll` | Enroll in course |
| GET | `/api/courses/my-courses` | Get enrolled courses |

### Research Locations
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/locations` | List locations |
| GET | `/api/locations/:id` | Get location detail |
| POST | `/api/locations` | Create location (admin) |
| PUT | `/api/locations/:id` | Update location (admin) |

### Research Permits
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/permits` | List user's permits |
| GET | `/api/permits/:id` | Get permit detail |
| POST | `/api/permits` | Submit permit application |
| PUT | `/api/permits/:id` | Update permit |
| PATCH | `/api/permits/:id/status` | Update status (admin) |
| DELETE | `/api/permits/:id` | Cancel permit |

### Testimonials
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/testimonials` | List testimonials |
| POST | `/api/testimonials` | Submit testimonial |

---

## Development Phases

### Phase 1: Setup ⬜
- [x] Initialize Go module
- [ ] Install dependencies (gin, gorm, jwt-go)
- [ ] Create project structure
- [ ] Setup MySQL connection
- [ ] Create .env configuration

### Phase 2: Models & Migrations ⬜
- [ ] Create User model
- [ ] Create Course model
- [ ] Create Research Location model
- [ ] Create Research Permit model
- [ ] Create Testimonial model
- [ ] Run auto-migrations

### Phase 3: Auth System ⬜
- [ ] Implement JWT authentication
- [ ] Register endpoint
- [ ] Login endpoint
- [ ] Auth middleware
- [ ] Protected routes

### Phase 4: CRUD Endpoints ⬜
- [ ] Courses CRUD
- [ ] Locations CRUD
- [ ] Permits CRUD
- [ ] Testimonials CRUD

### Phase 5: Testing & Deployment ⬜
- [ ] API testing
- [ ] Documentation
- [ ] Build production binary

---

## Running the Server

### Development
```bash
go run cmd/server/main.go
```

### Build Production
```bash
go build -o api-risethub cmd/server/main.go
./api-risethub
```

Server will run on `http://localhost:8080`

---

## Dependencies
```
github.com/gin-gonic/gin          # HTTP framework
gorm.io/gorm                      # ORM
gorm.io/driver/mysql              # MySQL driver
github.com/golang-jwt/jwt/v5      # JWT
github.com/joho/godotenv          # Environment variables
golang.org/x/crypto               # Password hashing
```
