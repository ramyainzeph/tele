package utils

import (
    "errors"
    "tele/internal/domains"
    "os"
    "time"

    "github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte(getJWTSecret())

func getJWTSecret() string {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        return "default-secret-change-this"
    }
    return secret
}

func getJWTExpiration() time.Duration {
    expiry := os.Getenv("JWT_EXPIRES_IN")
    if expiry == "" {
        return 24 * time.Hour
    }
    
    duration, err := time.ParseDuration(expiry)
    if err != nil {
        return 24 * time.Hour
    }
    
    return duration
}

func GenerateJWT(claims *domains.JWTClaims) (string, time.Time, error) {
    expirationTime := time.Now().Add(getJWTExpiration())
    
    jwtClaims := jwt.MapClaims{
        "user_id":  claims.UserID,
        "username": claims.Username,
        "email":    claims.Email,
        "roles":    claims.Roles,
        "exp":      expirationTime.Unix(),
        "iat":      time.Now().Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaims)

    tokenString, err := token.SignedString(jwtSecret)
    if err != nil {
        return "", time.Time{}, err
    }

    return tokenString, expirationTime, nil
}

func ValidateJWT(tokenString string) (*domains.JWTClaims, error) {
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, errors.New("invalid signing method")
        }
        return jwtSecret, nil
    })

    if err != nil {
        return nil, err
    }

    if !token.Valid {
        return nil, errors.New("invalid token")
    }

    mapClaims, ok := token.Claims.(jwt.MapClaims)
    if !ok {
        return nil, errors.New("invalid token claims")
    }

    userID, ok := mapClaims["user_id"].(float64)
    if !ok {
        return nil, errors.New("invalid user_id in token")
    }

    username, ok := mapClaims["username"].(string)
    if !ok {
        return nil, errors.New("invalid username in token")
    }

    email, ok := mapClaims["email"].(string)
    if !ok {
        return nil, errors.New("invalid email in token")
    }

    rolesInterface, ok := mapClaims["roles"].([]interface{})
    if !ok {
        return nil, errors.New("invalid roles in token")
    }

    roles := make([]string, len(rolesInterface))
    for i, role := range rolesInterface {
        if roleStr, ok := role.(string); ok {
            roles[i] = roleStr
        } else {
            return nil, errors.New("invalid role format in token")
        }
    }

    return &domains.JWTClaims{
        UserID:   uint(userID),
        Username: username,
        Email:    email,
        Roles:    roles,
    }, nil
}