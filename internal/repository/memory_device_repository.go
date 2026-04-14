package repository

import (
	"errors"
	"sort"
	"sync"

	"signature-service/internal/domain"
)

var ErrDeviceAlreadyExists = errors.New("device already exists")
var ErrDeviceNotFound = errors.New("device not found")

type MemoryDeviceRepository struct {
	mu      sync.RWMutex
	devices map[string]*domain.SignatureDevice
}

func NewMemoryDeviceRepository() *MemoryDeviceRepository {
	return &MemoryDeviceRepository{devices: make(map[string]*domain.SignatureDevice)}
}

func (r *MemoryDeviceRepository) Create(device *domain.SignatureDevice) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.devices[device.ID]; exists {
		return ErrDeviceAlreadyExists
	}
	r.devices[device.ID] = device
	return nil
}

func (r *MemoryDeviceRepository) GetByID(id string) (*domain.SignatureDevice, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	device, ok := r.devices[id]
	if !ok {
		return nil, ErrDeviceNotFound
	}
	return device, nil
}

func (r *MemoryDeviceRepository) List() ([]*domain.SignatureDevice, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*domain.SignatureDevice, 0, len(r.devices))
	for _, d := range r.devices {
		result = append(result, d)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result, nil
}
