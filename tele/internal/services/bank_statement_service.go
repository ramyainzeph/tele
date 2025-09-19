package services

import (
    "tele/internal/models"
    
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type BankStatementService struct {
    db *gorm.DB
}

func NewBankStatementService(db *gorm.DB) *BankStatementService {
    return &BankStatementService{db: db}
}

func (s *BankStatementService) CreateBankStatement(req models.BankStatementRequest) (*models.BankStatement, error) {
    bankStatement := models.BankStatement{
        CustomerID:    req.CustomerID,
        BankName:      req.BankName,
        AccountType:   req.AccountType,
        Balance:       req.Balance,
        StatementDate: req.StatementDate,
        FileURL:       req.FileURL,
    }

    if err := s.db.Create(&bankStatement).Error; err != nil {
        return nil, err
    }

    s.db.Preload("Customer").First(&bankStatement, bankStatement.ID)

    return &bankStatement, nil
}

func (s *BankStatementService) UpdateBankStatement(id uuid.UUID, req models.BankStatementRequest) (*models.BankStatement, error) {
    var bankStatement models.BankStatement
    if err := s.db.First(&bankStatement, id).Error; err != nil {
        return nil, err
    }

    bankStatement.BankName = req.BankName
    bankStatement.AccountType = req.AccountType
    bankStatement.Balance = req.Balance
    bankStatement.StatementDate = req.StatementDate
    bankStatement.FileURL = req.FileURL

    if err := s.db.Save(&bankStatement).Error; err != nil {
        return nil, err
    }

    return &bankStatement, nil
}

func (s *BankStatementService) DeleteBankStatement(id uuid.UUID) error {
    return s.db.Delete(&models.BankStatement{}, id).Error
}
func (s *BankStatementService) GetBankStatementsByCustomer(customerID uuid.UUID) ([]models.BankStatement, error) {
    var bankStatements []models.BankStatement
    if err := s.db.Where("customer_id = ?", customerID).Order("statement_date DESC").Find(&bankStatements).Error; err != nil {
        return nil, err
    }
    return bankStatements, nil
}
func (s *BankStatementService) GetBankStatementByID(id uuid.UUID) (*models.BankStatement, error) {
    var bankStatement models.BankStatement
    if err := s.db.Preload("Customer").First(&bankStatement, id).Error; err != nil {
        return nil, err
    }
    return &bankStatement, nil
}