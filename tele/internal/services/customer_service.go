package services

import (
    "tele/internal/models"
    
    "github.com/google/uuid"
    "gorm.io/gorm"
)

type CustomerService struct {
    db *gorm.DB
}

func NewCustomerService(db *gorm.DB) *CustomerService {
    return &CustomerService{db: db}
}

func (s *CustomerService) CreateCustomer(req models.CustomerRequest) (*models.Customer, error) {
    customer := models.Customer{
        FirstName:   req.FirstName,
        LastName:    req.LastName,
        Email:       req.Email,
        Phone:       req.Phone,
        DateOfBirth: req.DateOfBirth,
    }

    if err := s.db.Create(&customer).Error; err != nil {
        return nil, err
    }

    return &customer, nil
}

func (s *CustomerService) GetCustomerByID(id uuid.UUID) (*models.Customer, error) {
    var customer models.Customer
    if err := s.db.Preload("CustomerAddress").Preload("LoanApplications").First(&customer, id).Error; err != nil {
        return nil, err
    }
    return &customer, nil
}

func (s *CustomerService) UpdateCustomer(id uuid.UUID, req models.CustomerRequest) (*models.Customer, error) {
    var customer models.Customer
    if err := s.db.First(&customer, id).Error; err != nil {
        return nil, err
    }

    customer.FirstName = req.FirstName
    customer.LastName = req.LastName
    customer.Email = req.Email
    customer.Phone = req.Phone
    customer.DateOfBirth = req.DateOfBirth

    if err := s.db.Save(&customer).Error; err != nil {
        return nil, err
    }

    return &customer, nil
}

func (s *CustomerService) GetAllCustomers() ([]models.Customer, error) {
    var customers []models.Customer
    if err := s.db.Preload("CustomerAddress").Find(&customers).Error; err != nil {
        return nil, err
    }
    return customers, nil
}

func (s *CustomerService) DeleteCustomer(id uuid.UUID) error {
    return s.db.Delete(&models.Customer{}, id).Error
}