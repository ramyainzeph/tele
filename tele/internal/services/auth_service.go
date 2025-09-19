package services

import (
    "errors"
    "os"
    "time"
    
    "tele/internal/models"
    
    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type AuthService struct {
    db *gorm.DB
}

func NewAuthService(db *gorm.DB) *AuthService {
    return &AuthService{db: db}
}

type Claims struct {
    UserID uuid.UUID `json:"user_id"`
    Email  string    `json:"email"`
    jwt.RegisteredClaims
}

func (s *AuthService) Register(req models.RegisterRequest) (*models.AuthResponse, error) {
    // Basic validation
    if len(req.Password) < 6 {
        return nil, errors.New("password too short (minimum 6 characters)")
    }
    
    if len(req.Email) == 0 {
        return nil, errors.New("email is required")
    }

    // Check if user already exists
    var existingUser models.User
    if err := s.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
        return nil, errors.New("user already exists")
    }

    // Create user with PLAIN TEXT password
    user := models.User{
        Email:    req.Email,
        Password: req.Password, // Store password as plain text
    }

    if err := s.db.Create(&user).Error; err != nil {
        return nil, err
    }

    // Assign default role
    var customerServiceRole models.Role
    if err := s.db.Where("name = ?", "customer_service").First(&customerServiceRole).Error; err == nil {
        userRole := models.UserRole{
            UserID: user.ID,
            RoleID: customerServiceRole.ID,
        }
        s.db.Create(&userRole)
    }

    // Generate tokens
    accessToken, err := s.generateAccessToken(user.ID, user.Email)
    if err != nil {
        return nil, err
    }

    refreshToken, err := s.generateRefreshToken(user.ID)
    if err != nil {
        return nil, err
    }

    // Store refresh token as plain text too
    user.RefreshToken = refreshToken
    s.db.Save(&user)

    // Load user with roles for response
    s.db.Preload("UserRoles.Role").First(&user, user.ID)

    return &models.AuthResponse{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        User:         user,
    }, nil
}

func (s *AuthService) Login(req models.LoginRequest) (*models.AuthResponse, error) {
    // Basic validation
    if len(req.Email) == 0 {
        return nil, errors.New("email is required")
    }
    
    if len(req.Password) == 0 {
        return nil, errors.New("password is required")
    }

    var user models.User
    if err := s.db.Preload("UserRoles.Role").Where("email = ?", req.Email).First(&user).Error; err != nil {
        return nil, errors.New("invalid credentials")
    }

    // Simple string comparison - NO encryption/hashing
    if user.Password != req.Password {
        return nil, errors.New("invalid credentials")
    }

    // Generate tokens
    accessToken, err := s.generateAccessToken(user.ID, user.Email)
    if err != nil {
        return nil, err
    }

    refreshToken, err := s.generateRefreshToken(user.ID)
    if err != nil {
        return nil, err
    }

    // Store refresh token as plain text
    user.RefreshToken = refreshToken
    s.db.Save(&user)

    return &models.AuthResponse{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        User:         user,
    }, nil
}

func (s *AuthService) RefreshToken(req models.RefreshRequest) (*models.TokenResponse, error) {
    // Parse refresh token
    token, err := jwt.ParseWithClaims(req.RefreshToken, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(os.Getenv("JWT_SECRET")), nil
    })

    if err != nil {
        return nil, errors.New("invalid refresh token")
    }

    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, errors.New("invalid refresh token")
    }

    // Verify refresh token in database
    var user models.User
    if err := s.db.First(&user, claims.UserID).Error; err != nil {
        return nil, errors.New("user not found")
    }

    // Simple string comparison for refresh token
    if user.RefreshToken != req.RefreshToken {
        return nil, errors.New("invalid refresh token")
    }

    // Generate new access token
    accessToken, err := s.generateAccessToken(user.ID, user.Email)
    if err != nil {
        return nil, err
    }

    return &models.TokenResponse{
        AccessToken: accessToken,
    }, nil
}

func (s *AuthService) GetUserByID(userID uuid.UUID) (*models.User, error) {
    var user models.User
    if err := s.db.Preload("UserRoles.Role").First(&user, userID).Error; err != nil {
        return nil, err
    }
    return &user, nil
}

func (s *AuthService) generateAccessToken(userID uuid.UUID, email string) (string, error) {
    claims := Claims{
        UserID: userID,
        Email:  email,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

func (s *AuthService) generateRefreshToken(userID uuid.UUID) (string, error) {
    claims := Claims{
        UserID: userID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

func (s *AuthService) ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        return []byte(os.Getenv("JWT_SECRET")), nil
    })

    if err != nil {
        return nil, err
    }

    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, errors.New("invalid token")
    }

    return claims, nil
}