package domains

import (
    "time"
)

type LoginRequest struct {
    Username string `json:"username" binding:"required" example:"john_doe"`
    Password string `json:"password" binding:"required" example:"password123"`
}

type LoginResponse struct {
    Success     bool        `json:"success" example:"true"`
    Message     string      `json:"message" example:"Login successful"`
    AccessToken string      `json:"access_token,omitempty" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
    User        *UserInfo   `json:"user,omitempty"`
    ExpiresAt   time.Time   `json:"expires_at,omitempty"`
}

type UserInfo struct {
    ID        uint     `json:"id" example:"1"`
    Username  string   `json:"username" example:"john_doe"`
    Email     string   `json:"email" example:"john@example.com"`
    FirstName string   `json:"first_name" example:"John"`
    LastName  string   `json:"last_name" example:"Doe"`
    Phone     string   `json:"phone" example:"+1234567890"`
    IsActive  bool     `json:"is_active" example:"true"`
    Roles     []string `json:"roles" example:"agent,user"`
}

type ErrorResponse struct {
    Success bool   `json:"success" example:"false"`
    Message string `json:"message" example:"Invalid credentials"`
    Error   string `json:"error,omitempty" example:"authentication failed"`
}

type JWTClaims struct {
    UserID   uint     `json:"user_id"`
    Username string   `json:"username"`
    Email    string   `json:"email"`
    Roles    []string `json:"roles"`
}