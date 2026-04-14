package service

import (
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"signature-service/internal/crypto"
	"signature-service/internal/domain"
	"signature-service/internal/repository"
)

var ErrInvalidAlgorithm = errors.New("invalid algorithm")
var ErrSignatureNotFound = errors.New("signature not found")

type CreateDeviceInput struct {
	ID        string
	Algorithm domain.SignatureAlgorithm
	Label     string
}

type SignInput struct {
	DeviceID string
	Data     string
}

type SignatureResponse struct {
	Counter    uint64 `json:"counter"`
	Signature  string `json:"signature"`
	SignedData string `json:"signed_data"`
}

type SignatureService struct {
	repo     repository.DeviceRepository
	registry *crypto.Registry
}

func NewSignatureService(repo repository.DeviceRepository, registry *crypto.Registry) *SignatureService {
	return &SignatureService{repo: repo, registry: registry}
}

func (s *SignatureService) CreateDevice(input CreateDeviceInput) (*domain.SignatureDevice, error) {
	if !input.Algorithm.IsSupported() {
		return nil, ErrInvalidAlgorithm
	}

	id := input.ID
	if id == "" {
		id = uuid.NewString()
	}

	signer, err := s.registry.SignerFor(input.Algorithm)
	if err != nil {
		return nil, err
	}

	pubPEM, privPEM, err := signer.GenerateKeyPair()
	if err != nil {
		return nil, err
	}

	device := domain.NewSignatureDevice(id, input.Algorithm, input.Label, pubPEM, privPEM)
	if err := s.repo.Create(device); err != nil {
		return nil, err
	}
	return device, nil
}

func (s *SignatureService) GetDevice(deviceID string) (*domain.SignatureDevice, error) {
	return s.repo.GetByID(deviceID)
}

func (s *SignatureService) ListDevices() ([]*domain.SignatureDevice, error) {
	return s.repo.List()
}

func (s *SignatureService) ListSignatures(deviceID string) ([]domain.SignatureRecord, error) {
	device, err := s.repo.GetByID(deviceID)
	if err != nil {
		return nil, err
	}

	device.Lock()
	defer device.Unlock()

	return device.Signatures(), nil
}

func (s *SignatureService) GetSignature(deviceID string, counter uint64) (*domain.SignatureRecord, error) {
	device, err := s.repo.GetByID(deviceID)
	if err != nil {
		return nil, err
	}

	device.Lock()
	defer device.Unlock()

	sig, ok := device.SignatureByCounter(counter)
	if !ok {
		return nil, ErrSignatureNotFound
	}

	return &sig, nil
}

func (s *SignatureService) SignTransaction(input SignInput) (*SignatureResponse, error) {
	device, err := s.repo.GetByID(input.DeviceID)
	if err != nil {
		return nil, err
	}

	device.Lock()
	defer device.Unlock()

	lastSignature := device.LastSignature()
	if device.SignatureCounter == 0 {
		lastSignature = base64.StdEncoding.EncodeToString([]byte(device.ID))
	}

	signedData := fmt.Sprintf("%d_%s_%s", device.SignatureCounter, input.Data, lastSignature)

	signer, err := s.registry.SignerFor(device.Algorithm)
	if err != nil {
		return nil, err
	}

	rawSignature, err := signer.Sign(device.PrivateKeyPEM(), []byte(signedData))
	if err != nil {
		return nil, err
	}

	signatureB64 := base64.StdEncoding.EncodeToString(rawSignature)
	currentCounter := device.SignatureCounter
	record := domain.SignatureRecord{
		Counter:    currentCounter,
		Signature:  signatureB64,
		SignedData: signedData,
	}

	device.AppendSignature(record)
	device.SetLastSignature(signatureB64)
	device.SignatureCounter++

	return &SignatureResponse{
		Counter:    currentCounter,
		Signature:  signatureB64,
		SignedData: signedData,
	}, nil
}
