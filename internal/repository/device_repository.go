package repository

import "signature-service/internal/domain"

type DeviceRepository interface {
	Create(device *domain.SignatureDevice) error
	GetByID(id string) (*domain.SignatureDevice, error)
	List() ([]*domain.SignatureDevice, error)
}
