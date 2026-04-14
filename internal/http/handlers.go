package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"signature-service/internal/domain"
	"signature-service/internal/repository"
	"signature-service/internal/service"
)

type Handler struct {
	svc *service.SignatureService
}

func NewHandler(svc *service.SignatureService) *Handler {
	return &Handler{svc: svc}
}

type createDeviceRequest struct {
	ID        string `json:"id"`
	Algorithm string `json:"algorithm"`
	Label     string `json:"label,omitempty"`
}

type signRequest struct {
	Data string `json:"data"`
}

func (h *Handler) CreateDevice(w http.ResponseWriter, r *http.Request) {
	var req createDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	input := service.CreateDeviceInput{
		ID:        req.ID,
		Label:     req.Label,
		Algorithm: domain.SignatureAlgorithm(strings.ToUpper(req.Algorithm)),
	}

	device, err := h.svc.CreateDevice(input)
	if err != nil {
		if errors.Is(err, service.ErrInvalidAlgorithm) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, repository.ErrDeviceAlreadyExists) {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create device"})
		return
	}

	writeJSON(w, http.StatusCreated, device)
}

func (h *Handler) ListDevices(w http.ResponseWriter, r *http.Request) {
	devices, err := h.svc.ListDevices()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list devices"})
		return
	}
	writeJSON(w, http.StatusOK, devices)
}

func (h *Handler) GetDevice(w http.ResponseWriter, r *http.Request, deviceID string) {
	device, err := h.svc.GetDevice(deviceID)
	if err != nil {
		if errors.Is(err, repository.ErrDeviceNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load device"})
		return
	}
	writeJSON(w, http.StatusOK, device)
}

func (h *Handler) SignTransaction(w http.ResponseWriter, r *http.Request, deviceID string) {
	var req signRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}
	if req.Data == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "data is required"})
		return
	}

	resp, err := h.svc.SignTransaction(service.SignInput{DeviceID: deviceID, Data: req.Data})
	if err != nil {
		if errors.Is(err, repository.ErrDeviceNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to sign transaction"})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) ListSignatures(w http.ResponseWriter, r *http.Request, deviceID string) {
	signatures, err := h.svc.ListSignatures(deviceID)
	if err != nil {
		if errors.Is(err, repository.ErrDeviceNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list signatures"})
		return
	}

	writeJSON(w, http.StatusOK, signatures)
}

func (h *Handler) GetSignature(w http.ResponseWriter, r *http.Request, deviceID, counterRaw string) {
	counter, err := strconv.ParseUint(counterRaw, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid signature counter"})
		return
	}

	signature, err := h.svc.GetSignature(deviceID, counter)
	if err != nil {
		if errors.Is(err, repository.ErrDeviceNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrSignatureNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to load signature"})
		return
	}

	writeJSON(w, http.StatusOK, signature)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
