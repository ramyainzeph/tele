package services

import (
    "tele/internal/models"
    
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type CallLogService struct {
    db *gorm.DB
}

func NewCallLogService(db *gorm.DB) *CallLogService {
    return &CallLogService{db: db}
}

func (s *CallLogService) CreateCallLog(req models.CallLogRequest, userID uuid.UUID) (*models.CallLog, error) {
    callLog := models.CallLog{
        CustomerID: req.CustomerID,
        UserID:     userID,
        CallType:   req.CallType,
        Notes:      req.Notes,
        Duration:   req.Duration,
    }

    if err := s.db.Create(&callLog).Error; err != nil {
        return nil, err
    }

    s.db.Preload("Customer").Preload("User").First(&callLog, callLog.ID)

    return &callLog, nil
}

func (s *CallLogService) GetCallLogsByCustomer(customerID uuid.UUID) ([]models.CallLog, error) {
    var callLogs []models.CallLog
    if err := s.db.Preload("User").Where("customer_id = ?", customerID).Order("created_at DESC").Find(&callLogs).Error; err != nil {
        return nil, err
    }
    return callLogs, nil
}

func (s *CallLogService) GetCallLogByID(id uuid.UUID) (*models.CallLog, error) {
    var callLog models.CallLog
    if err := s.db.Preload("Customer").Preload("User").First(&callLog, id).Error; err != nil {
        return nil, err
    }
    return &callLog, nil
}