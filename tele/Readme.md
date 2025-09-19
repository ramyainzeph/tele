Loan Application Service

A comprehensive loan management service built with Go Fiber following 4D Hexagonal Architecture principles.

## Features

- JWT Authentication with refresh tokens
- Role-based access control (RBAC)
- Loan application management (create/update in single endpoint)
- Call logs tracking
- Bank statements management
- Application status tracking with history
- Comprehensive middleware stack
- Swagger API documentation
- Hexagonal architecture with clean separation

## Architecture

The project follows the 4D Hexagonal Architecture pattern:

```
project-root/
├── cmd/                    # Application entry points
├── api/                    # HTTP layer (adapters)
│   ├── controllers/        # Request handlers
│   ├── middlewares/        # HTTP middleware
│   └── routes/             # Route definitions
├── internal/               # Private application code
│   ├── database/           # Database operations
│   ├── models/             # Data models
│   └── services/           # Business logic
└── docs/                   # Documentation
```

## Middleware Stack

The service includes production-ready middleware:

1. **Authentication Middleware** - JWT token validation
2. **RBAC Middleware** - Role-based access control
3. **Request Validation** - JSON payload validation
4. **Logging Middleware** - Structured request/response logging
5. **Recovery Middleware** - Panic recovery with error IDs
6. **Rate Limiting** - Protects against brute-force attacks
7. **Transaction Middleware** - Database transaction management
8. **Audit Middleware** - Critical action logging
9. **CORS Middleware** - Cross-origin resource sharing

## Setup Instructions

### Prerequisites

- Go 1.21+
- PostgreSQL 12+
- Git

### Installation

1. **Clone the repository:**
   ```bash
   git clone <repository-url>
   cd loan-service
   ```

2. **Install dependencies:**
   ```bash
   go mod tidy
   ```

3. **Setup database:**
   ```sql
   CREATE DATABASE loandb;
   CREATE USER loanuser WITH PASSWORD 'your-password';
   GRANT ALL PRIVILEGES ON DATABASE loandb TO loanuser;
   ```

4. **Configure environment:**
   ```bash
   cp .env.example .env
   # Edit .env with your database credentials and JWT secret
   ```

5. **Generate Swagger documentation:**
   ```bash
   # Install swag CLI
   go install github.com/swaggo/swag/cmd/swag@latest
   
   # Generate docs
   swag init -g cmd/main.go -o docs
   ```

6. **Run the application:**
   ```bash
   go run cmd/main.go
   ```

The server will start on `http://localhost:8080`

## API Documentation

- **Swagger UI**: http://localhost:8080/swagger/
- **Health Check**: http://localhost:8080/health
- **Readiness Check**: http://localhost:8080/ready

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login user
- `POST /api/v1/auth/refresh` - Refresh access token

### Customers
- `GET /api/v1/customers` - Get all customers
- `POST /api/v1/customers` - Create customer
- `GET /api/v1/customers/{id}` - Get customer by ID
- `PUT /api/v1/customers/{id}` - Update customer
- `DELETE /api/v1/customers/{id}` - Delete customer

### Loan Applications
- `POST /api/v1/applications` - Create or update loan application
- `GET /api/v1/applications` - Get all applications
- `GET /api/v1/applications/{id}` - Get application by ID
- `PUT /api/v1/applications/{id}/status` - Update application status

### Call Logs
- `POST /api/v1/call-logs` - Create call log
- `GET /api/v1/call-logs/{id}` - Get call log by ID
- `GET /api/v1/customers/{id}/call-logs` - Get call logs by customer

### Bank Statements
- `POST /api/v1/bank-statements` - Create bank statement
- `GET /api/v1/bank-statements/{id}` - Get bank statement by ID
- `GET /api/v1/customers/{id}/bank-statements` - Get bank statements by customer
- `PUT /api/v1/bank-statements/{id}` - Update bank statement
- `DELETE /api/v1/bank-statements/{id}` - Delete bank statement

## User Roles

- **admin** - Full system access
- **loan_officer** - Can manage applications and customers
- **customer_service** - Can view data and create call logs

## Database Models

### Core Entities
- **User** - System users with authentication
- **Role** - User roles for RBAC
- **UserRole** - Many-to-many relationship
- **Customer** - Loan applicants
- **CustomerAddress** - Customer addresses
- **LoanApplication** - Loan applications with full lifecycle
- **ApplicationStatus** - Status history tracking
- **CallLog** - Customer communication logs
- **BankStatement** - Financial documents

###