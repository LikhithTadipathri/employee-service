# Employee Management Service

A simple Go-based REST API service for managing employee records with PostgreSQL database. Built with Chi router and following clean architecture principles.

## Project Structure

```
employee-service/
├── cmd/
│   └── employee-service/
│       └── main.go
├── config/
│   └── config.go
├── errors/
│   ├── common.go
│   ├── errors.go
│   └── validation.go
├── http/
│   ├── handlers/
│   │   └── employee_handler.go
│   ├── middlewares/
│   │   ├── auth.go
│   │   ├── cors.go
│   │   └── logger.go
│   ├── response/
│   │   └── response.go
│   └── server.go
├── models/
│   └── employee/
│       └── employee.go
├── repositories/
│   └── postgres/
│       └── employee_repo.go
├── services/
│   └── employee/
│       └── employee_service.go
├── utils/
│   └── helpers/
│       ├── db.go
│       └── helpers.go
├── docker/
│   ├── Dockerfile
│   └── docker-compose.yml
├── go.mod
├── .env.example
├── .gitignore
└── README.md
```

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Docker and Docker Compose (optional)

## Installation

### Using Docker Compose (Recommended)

```bash
cd docker
docker-compose up --build
```

The service will be available at `http://localhost:8080`

### Manual Setup

1. **Clone the repository**

```bash
git clone <repository-url>
cd employee-service
```

2. **Install dependencies**

```bash
go mod download
```

3. **Setup environment variables**

```bash
cp .env.example .env
```

Edit `.env` file with your database credentials:

```
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=employee_db
DB_SSLMODE=disable
```

4. **Create PostgreSQL database**

```bash
createdb -U postgres employee_db
```

5. **Run the service**

```bash
go run ./cmd/employee-service/main.go
```

The service will start on `http://localhost:8080`

## API Documentation

### Base URL

```
http://localhost:8080/api/v1
```

### Health Check

```
GET /health
```

**Response:**

```json
{
  "status": "healthy"
}
```

### 1. Create Employee

**Endpoint:** `POST /employees`

**Request Body:**

```json
{
  "first_name": "John",
  "last_name": "Doe",
  "email": "john@example.com",
  "phone": "+1-555-0123",
  "position": "Software Engineer",
  "salary": 75000
}
```

**Response (201 Created):**

```json
{
  "success": true,
  "message": "Employee created successfully",
  "data": {
    "id": 1,
    "first_name": "John",
    "last_name": "Doe",
    "email": "john@example.com",
    "phone": "+1-555-0123",
    "position": "Software Engineer",
    "salary": 75000,
    "hired_date": "2024-01-15T10:30:00Z",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

**Error Response (400 Bad Request):**

```json
{
  "success": false,
  "message": "Validation failed",
  "errors": {
    "first_name": "First name is required",
    "email": "Email is required"
  }
}
```

---

### 2. Get Employee by ID

**Endpoint:** `GET /employees/{id}`

**Example:** `GET /employees/1`

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Employee retrieved successfully",
  "data": {
    "id": 1,
    "first_name": "John",
    "last_name": "Doe",
    "email": "john@example.com",
    "phone": "+1-555-0123",
    "position": "Software Engineer",
    "salary": 75000,
    "hired_date": "2024-01-15T10:30:00Z",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

**Error Response (404 Not Found):**

```json
{
  "success": false,
  "message": "Employee not found"
}
```

---

### 3. List All Employees

**Endpoint:** `GET /employees`

**Query Parameters:**

- `limit` (optional, default: 10, max: 100): Number of records per page
- `offset` (optional, default: 0): Number of records to skip

**Example:** `GET /employees?limit=10&offset=0`

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Employees retrieved successfully",
  "data": {
    "employees": [
      {
        "id": 1,
        "first_name": "John",
        "last_name": "Doe",
        "email": "john@example.com",
        "phone": "+1-555-0123",
        "position": "Software Engineer",
        "salary": 75000,
        "hired_date": "2024-01-15T10:30:00Z",
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
      },
      {
        "id": 2,
        "first_name": "Jane",
        "last_name": "Smith",
        "email": "jane@example.com",
        "phone": "+1-555-0124",
        "position": "Product Manager",
        "salary": 85000,
        "hired_date": "2024-01-10T09:00:00Z",
        "created_at": "2024-01-10T09:00:00Z",
        "updated_at": "2024-01-10T09:00:00Z"
      }
    ],
    "pagination": {
      "limit": 10,
      "offset": 0,
      "total": 2
    }
  }
}
```

---

### 4. Update Employee

**Endpoint:** `PUT /employees/{id}`

**Example:** `PUT /employees/1`

**Request Body (all fields optional):**

```json
{
  "first_name": "Jonathan",
  "position": "Senior Software Engineer",
  "salary": 95000
}
```

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Employee updated successfully",
  "data": {
    "id": 1,
    "first_name": "Jonathan",
    "last_name": "Doe",
    "email": "john@example.com",
    "phone": "+1-555-0123",
    "position": "Senior Software Engineer",
    "salary": 95000,
    "hired_date": "2024-01-15T10:30:00Z",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-16T14:22:00Z"
  }
}
```

**Error Response (404 Not Found):**

```json
{
  "success": false,
  "message": "Employee not found"
}
```

---

### 5. Delete Employee

**Endpoint:** `DELETE /employees/{id}`

**Example:** `DELETE /employees/1`

**Response (200 OK):**

```json
{
  "success": true,
  "message": "Employee deleted successfully"
}
```

**Error Response (404 Not Found):**

```json
{
  "success": false,
  "message": "Employee not found"
}
```

---

## Testing with cURL

### Create Employee

```bash
curl -X POST http://localhost:8080/api/v1/employees \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "John",
    "last_name": "Doe",
    "email": "john@example.com",
    "phone": "+1-555-0123",
    "position": "Software Engineer",
    "salary": 75000
  }'
```

### Get All Employees

```bash
curl http://localhost:8080/api/v1/employees
```

### Get Employee by ID

```bash
curl http://localhost:8080/api/v1/employees/1
```

### Update Employee

```bash
curl -X PUT http://localhost:8080/api/v1/employees/1 \
  -H "Content-Type: application/json" \
  -d '{
    "position": "Senior Software Engineer",
    "salary": 95000
  }'
```

### Delete Employee

```bash
curl -X DELETE http://localhost:8080/api/v1/employees/1
```

## Error Handling

The API returns appropriate HTTP status codes and detailed error messages:

- **200 OK**: Successful GET, PUT, DELETE request
- **201 Created**: Successful POST request
- **400 Bad Request**: Invalid input or validation errors
- **404 Not Found**: Resource not found
- **409 Conflict**: Resource already exists
- **500 Internal Server Error**: Server-side error

## Project Architecture

### Clean Architecture Layers

1. **HTTP Layer** (`http/`)

   - Handlers: Process incoming HTTP requests
   - Middleware: CORS, logging, authentication
   - Response: Unified response formatting

2. **Service Layer** (`services/`)

   - Business logic and validation
   - Orchestrates operations

3. **Repository Layer** (`repositories/`)

   - Data access and database operations
   - PostgreSQL implementation

4. **Models** (`models/`)

   - Data structures and validation rules

5. **Config** (`config/`)

   - Application configuration from environment

6. **Errors** (`errors/`)

   - Error handling and custom error types

7. **Utils** (`utils/`)
   - Helper functions and utilities

## Development

### Adding a New Feature

1. Create model in `models/`
2. Create repository in `repositories/postgres/`
3. Create service in `services/`
4. Create handler in `http/handlers/`
5. Add routes in `http/server.go`

### Running Tests

```bash
go test ./...
```

### Building for Production

```bash
go build -o employee-service ./cmd/employee-service
```

## Deployment

### Using Docker

```bash
docker build -f docker/Dockerfile -t employee-service:latest .
docker run -p 8080:8080 --env-file .env employee-service:latest
```

### Using Docker Compose

```bash
docker-compose -f docker/docker-compose.yml up -d
```

## Performance Tips

- Database queries are indexed on commonly used fields
- Pagination is implemented for list endpoints
- Connection pooling is available through database driver
- Consider adding caching for frequently accessed employees

## Security Considerations

- Add JWT authentication in `middlewares/auth.go`
- Implement rate limiting
- Validate and sanitize all inputs
- Use environment variables for sensitive data
- Add HTTPS in production
- Implement proper logging and monitoring

## License

MIT

## Support

For issues or questions, please open an issue in the repository.
