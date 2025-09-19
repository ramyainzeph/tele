package database

import (
    "tele/internal/models"
    
    "gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) error {
    err := db.AutoMigrate(
        &models.User{},
        &models.Role{},
        &models.UserRole{},
        &models.Customer{},
        &models.CustomerAddress{},
        &models.CallLog{},
        &models.LoanApplication{},
        &models.ApplicationStatus{},
        &models.BankStatement{},
    )
    
    if err != nil {
        return err
    }

    createDefaultRoles(db)
    
    return nil
}

func createDefaultRoles(db *gorm.DB) {
    roles := []models.Role{
        {Name: "admin", Description: "Administrator role with full access"},
        {Name: "loan_officer", Description: "Loan officer with application management access"},
        {Name: "customer_service", Description: "Customer service representative"},
    }

    for _, role := range roles {
        var existingRole models.Role
        if err := db.Where("name = ?", role.Name).First(&existingRole).Error; err == gorm.ErrRecordNotFound {
            db.Create(&role)
        }
    }
}