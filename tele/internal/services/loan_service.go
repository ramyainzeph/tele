package services

import (
    "tele/internal/models"
    
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type LoanService struct {
    db *gorm.DB
}

func NewLoanService(db *gorm.DB) *LoanService {
    return &LoanService{db: db}
}

func (s *LoanService) CreateOrUpdateLoanApplication(req models.LoanApplicationRequest, userID uuid.UUID) (*models.LoanApplication, error) {
    var loanApp models.LoanApplication

    if req.ID != nil {
        if err := s.db.First(&loanApp, *req.ID).Error; err != nil {
            return nil, err
        }

        loanApp.LoanAmount = req.LoanAmount
        loanApp.LoanType = req.LoanType
        loanApp.Purpose = req.Purpose
        loanApp.EmploymentStatus = req.EmploymentStatus
        loanApp.MonthlyIncome = req.MonthlyIncome
        loanApp.CreditScore = req.CreditScore

        if err := s.db.Save(&loanApp).Error; err != nil {
            return nil, err
        }

        statusUpdate := models.ApplicationStatus{
            LoanApplicationID: loanApp.ID,
            Status:            "UPDATED",
            Reason:            "Application updated by user",
            CreatedBy:         userID,
        }
        s.db.Create(&statusUpdate)

    } else {
        loanApp = models.LoanApplication{
            CustomerID:       req.CustomerID,
            LoanAmount:       req.LoanAmount,
            LoanType:         req.LoanType,
            Purpose:          req.Purpose,
            EmploymentStatus: req.EmploymentStatus,
            MonthlyIncome:    req.MonthlyIncome,
            CreditScore:      req.CreditScore,
            CurrentStatus:    "SUBMITTED",
        }

        if err := s.db.Create(&loanApp).Error; err != nil {
            return nil, err
        }

        initialStatus := models.ApplicationStatus{
            LoanApplicationID: loanApp.ID,
            Status:            "SUBMITTED",
            Reason:            "Application submitted",
            CreatedBy:         userID,
        }
        s.db.Create(&initialStatus)
    }

    s.db.Preload("Customer").Preload("ApplicationStatuses").First(&loanApp, loanApp.ID)

    return &loanApp, nil
}

func (s *LoanService) GetLoanApplicationByID(id uuid.UUID) (*models.LoanApplication, error) {
    var loanApp models.LoanApplication
    if err := s.db.Preload("Customer").Preload("ApplicationStatuses.User").First(&loanApp, id).Error; err != nil {
        return nil, err
    }
    return &loanApp, nil
}

func (s *LoanService) GetAllLoanApplications() ([]models.LoanApplication, error) {
    var loanApps []models.LoanApplication
    if err := s.db.Preload("Customer").Preload("ApplicationStatuses").Find(&loanApps).Error; err != nil {
        return nil, err
    }
    return loanApps, nil
}

func (s *LoanService) UpdateApplicationStatus(id uuid.UUID, status, reason string, userID uuid.UUID) error {
    if err := s.db.Model(&models.LoanApplication{}).Where("id = ?", id).Update("current_status", status).Error; err != nil {
        return err
    }

    statusUpdate := models.ApplicationStatus{
        LoanApplicationID: id,
        Status:            status,
        Reason:            reason,
        CreatedBy:         userID,
    }

    return s.db.Create(&statusUpdate).Error
}