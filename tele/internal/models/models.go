package models

import (
    "time"
    
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type User struct {
    ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
    Email        string    `gorm:"uniqueIndex;not null" json:"email" validate:"required,email"`
    Password     string    `gorm:"not null" json:"-"`
    RefreshToken string    `json:"-"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
    UserRoles    []UserRole `gorm:"foreignKey:UserID" json:"roles,omitempty"`
}

type Role struct {
    ID          uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
    Name        string    `gorm:"unique;not null" json:"name"`
    Description string    `json:"description"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type UserRole struct {
    ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
    UserID    uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
    RoleID    uuid.UUID `gorm:"type:uuid;not null" json:"role_id"`
    User      User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
    Role      Role      `gorm:"foreignKey:RoleID" json:"role,omitempty"`
    CreatedAt time.Time `json:"created_at"`
}

type Customer struct {
    ID               uuid.UUID          `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
    FirstName        string            `gorm:"not null" json:"first_name" validate:"required"`
    LastName         string            `gorm:"not null" json:"last_name" validate:"required"`
    Email            string            `gorm:"uniqueIndex" json:"email" validate:"email"`
    Phone            string            `gorm:"not null" json:"phone" validate:"required"`
    DateOfBirth      time.Time         `json:"date_of_birth"`
    CreatedAt        time.Time         `json:"created_at"`
    UpdatedAt        time.Time         `json:"updated_at"`
    CustomerAddress  []CustomerAddress `gorm:"foreignKey:CustomerID" json:"addresses,omitempty"`
    LoanApplications []LoanApplication `gorm:"foreignKey:CustomerID" json:"loan_applications,omitempty"`
    CallLogs         []CallLog         `gorm:"foreignKey:CustomerID" json:"call_logs,omitempty"`
    BankStatements   []BankStatement   `gorm:"foreignKey:CustomerID" json:"bank_statements,omitempty"`
}

type CustomerAddress struct {
    ID         uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
    CustomerID uuid.UUID `gorm:"type:uuid;not null" json:"customer_id"`
    Street     string    `gorm:"not null" json:"street" validate:"required"`
    City       string    `gorm:"not null" json:"city" validate:"required"`
    State      string    `gorm:"not null" json:"state" validate:"required"`
    ZipCode    string    `gorm:"not null" json:"zip_code" validate:"required"`
    Country    string    `gorm:"not null;default:'USA'" json:"country"`
    IsActive   bool      `gorm:"default:true" json:"is_active"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
    Customer   Customer  `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
}

type CallLog struct {
    ID         uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
    CustomerID uuid.UUID `gorm:"type:uuid;not null" json:"customer_id"`
    UserID     uuid.UUID `gorm:"type:uuid;not null" json:"user_id"`
    CallType   string    `gorm:"not null" json:"call_type" validate:"required"`
    Notes      string    `json:"notes"`
    Duration   int       `json:"duration"` 
    CreatedAt  time.Time `json:"created_at"`
    Customer   Customer  `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
    User       User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

type LoanApplication struct {
    ID                  uuid.UUID           `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
    CustomerID          uuid.UUID           `gorm:"type:uuid;not null" json:"customer_id"`
    LoanAmount          float64             `gorm:"not null" json:"loan_amount" validate:"required,gt=0"`
    LoanType            string              `gorm:"not null" json:"loan_type" validate:"required"`
    Purpose             string              `json:"purpose"`
    EmploymentStatus    string              `json:"employment_status"`
    MonthlyIncome       float64             `json:"monthly_income"`
    CreditScore         int                 `json:"credit_score"`
    CurrentStatus       string              `gorm:"default:'SUBMITTED'" json:"current_status"`
    CreatedAt           time.Time           `json:"created_at"`
    UpdatedAt           time.Time           `json:"updated_at"`
    Customer            Customer            `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
    ApplicationStatuses []ApplicationStatus `gorm:"foreignKey:LoanApplicationID" json:"status_history,omitempty"`
}

type ApplicationStatus struct {
    ID                uuid.UUID       `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
    LoanApplicationID uuid.UUID       `gorm:"type:uuid;not null" json:"loan_application_id"`
    Status            string          `gorm:"not null" json:"status"`
    Reason            string          `json:"reason"`
    CreatedBy         uuid.UUID       `gorm:"type:uuid" json:"created_by"`
    CreatedAt         time.Time       `json:"created_at"`
    LoanApplication   LoanApplication `gorm:"foreignKey:LoanApplicationID" json:"loan_application,omitempty"`
    User              User            `gorm:"foreignKey:CreatedBy" json:"user,omitempty"`
}

type BankStatement struct {
    ID           uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
    CustomerID   uuid.UUID `gorm:"type:uuid;not null" json:"customer_id"`
    BankName     string    `gorm:"not null" json:"bank_name" validate:"required"`
    AccountType  string    `gorm:"not null" json:"account_type" validate:"required"`
    Balance      float64   `json:"balance"`
    StatementDate time.Time `json:"statement_date"`
    FileURL      string    `json:"file_url"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
    Customer     Customer  `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
}

type RegisterRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=6"`
}

type LoginRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required"`
}

type RefreshRequest struct {
    RefreshToken string `json:"refresh_token" validate:"required"`
}

type CustomerRequest struct {
    FirstName   string    `json:"first_name" validate:"required"`
    LastName    string    `json:"last_name" validate:"required"`
    Email       string    `json:"email" validate:"email"`
    Phone       string    `json:"phone" validate:"required"`
    DateOfBirth time.Time `json:"date_of_birth"`
}

type LoanApplicationRequest struct {
    ID               *uuid.UUID `json:"id,omitempty"`
    CustomerID       uuid.UUID  `json:"customer_id" validate:"required"`
    LoanAmount       float64    `json:"loan_amount" validate:"required,gt=0"`
    LoanType         string     `json:"loan_type" validate:"required"`
    Purpose          string     `json:"purpose"`
    EmploymentStatus string     `json:"employment_status"`
    MonthlyIncome    float64    `json:"monthly_income"`
    CreditScore      int        `json:"credit_score"`
}

type CallLogRequest struct {
    CustomerID uuid.UUID `json:"customer_id" validate:"required"`
    CallType   string    `json:"call_type" validate:"required"`
    Notes      string    `json:"notes"`
    Duration   int       `json:"duration"`
}

type BankStatementRequest struct {
    CustomerID    uuid.UUID `json:"customer_id" validate:"required"`
    BankName      string    `json:"bank_name" validate:"required"`
    AccountType   string    `json:"account_type" validate:"required"`
    Balance       float64   `json:"balance"`
    StatementDate time.Time `json:"statement_date"`
    FileURL       string    `json:"file_url"`
}

type AuthResponse struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    User         User   `json:"user"`
}

type TokenResponse struct {
    AccessToken string `json:"access_token"`
}

func (u *User) HasRole(roleName string) bool {
    for _, userRole := range u.UserRoles {
        if userRole.Role.Name == roleName {
            return true
        }
    }
    return false
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
    if u.ID == uuid.Nil {
        u.ID = uuid.New()
    }
    return nil
}

func (r *Role) BeforeCreate(tx *gorm.DB) error {
    if r.ID == uuid.Nil {
        r.ID = uuid.New()
    }
    return nil
}

func (ur *UserRole) BeforeCreate(tx *gorm.DB) error {
    if ur.ID == uuid.Nil {
        ur.ID = uuid.New()
    }
    return nil
}

func (c *Customer) BeforeCreate(tx *gorm.DB) error {
    if c.ID == uuid.Nil {
        c.ID = uuid.New()
    }
    return nil
}

func (ca *CustomerAddress) BeforeCreate(tx *gorm.DB) error {
    if ca.ID == uuid.Nil {
        ca.ID = uuid.New()
    }
    return nil
}

func (cl *CallLog) BeforeCreate(tx *gorm.DB) error {
    if cl.ID == uuid.Nil {
        cl.ID = uuid.New()
    }
    return nil
}

func (la *LoanApplication) BeforeCreate(tx *gorm.DB) error {
    if la.ID == uuid.Nil {
        la.ID = uuid.New()
    }
    return nil
}

func (as *ApplicationStatus) BeforeCreate(tx *gorm.DB) error {
    if as.ID == uuid.Nil {
        as.ID = uuid.New()
    }
    return nil
}

func (bs *BankStatement) BeforeCreate(tx *gorm.DB) error {
    if bs.ID == uuid.Nil {
        bs.ID = uuid.New()
    }
    return nil
}