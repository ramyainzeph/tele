package repositories

import (
    "errors"
    "tele/internal/models"
    "time"

    "gorm.io/gorm"
)

type AuthRepository interface {
    FindUserByUsername(username string) (*models.User, error)
    FindUserByEmail(email string) (*models.User, error)
    UpdateLastLogin(userID uint) error
    GetUserWithRoles(userID uint) (*models.User, error)
}

type authRepository struct {
    db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
    return &authRepository{
        db: db,
    }
}

func (r *authRepository) FindUserByUsername(username string) (*models.User, error) {
    var user models.User
    err := r.db.Preload("Roles").Where("username = ? AND is_active = ?", username, true).First(&user).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("user not found")
        }
        return nil, err
    }
    return &user, nil
}

func (r *authRepository) FindUserByEmail(email string) (*models.User, error) {
    var user models.User
    err := r.db.Preload("Roles").Where("email = ? AND is_active = ?", email, true).First(&user).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("user not found")
        }
        return nil, err
    }
    return &user, nil
}

func (r *authRepository) UpdateLastLogin(userID uint) error {
    now := time.Now()
    return r.db.Model(&models.User{}).Where("id = ?", userID).Update("last_login", &now).Error
}

func (r *authRepository) GetUserWithRoles(userID uint) (*models.User, error) {
    var user models.User
    err := r.db.Preload("Roles").Where("id = ? AND is_active = ?", userID, true).First(&user).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("user not found")
        }
        return nil, err
    }
    return &user, nil
}