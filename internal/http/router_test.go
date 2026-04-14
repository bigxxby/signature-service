package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"signature-service/internal/crypto"
	"signature-service/internal/repository"
	"signature-service/internal/service"
)

func TestCreateDeviceAndSignFlow(t *testing.T) {
	repo := repository.NewMemoryDeviceRepository()
	svc := service.NewSignatureService(repo, crypto.NewRegistry())
	h := NewHandler(svc)
	router := NewRouter(h)

	createBody := []byte(`{"algorithm":"RSA","label":"POS #1"}`)
	createReq := httptest.NewRequest(http.MethodPost, "/devices", bytes.NewReader(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", createRec.Code, createRec.Body.String())
	}

	var device struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &device); err != nil {
		t.Fatalf("unmarshal device: %v", err)
	}
	if device.ID == "" {
		t.Fatal("expected device id")
	}

	signBody := []byte(`{"data":"transaction-123"}`)
	signReq := httptest.NewRequest(http.MethodPost, "/devices/"+device.ID+"/signatures", bytes.NewReader(signBody))
	signReq.Header.Set("Content-Type", "application/json")
	signRec := httptest.NewRecorder()
	router.ServeHTTP(signRec, signReq)

	if signRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", signRec.Code, signRec.Body.String())
	}

	var signResp struct {
		Counter    uint64 `json:"counter"`
		Signature  string `json:"signature"`
		SignedData string `json:"signed_data"`
	}
	if err := json.Unmarshal(signRec.Body.Bytes(), &signResp); err != nil {
		t.Fatalf("unmarshal sign response: %v", err)
	}
	if signResp.Signature == "" || signResp.SignedData == "" {
		t.Fatalf("expected non-empty signature response: %+v", signResp)
	}
	if signResp.Counter != 0 {
		t.Fatalf("expected counter=0, got %d", signResp.Counter)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/devices/"+device.ID+"/signatures", nil)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for list signatures, got %d, body=%s", listRec.Code, listRec.Body.String())
	}

	var signatures []struct {
		Counter uint64 `json:"counter"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &signatures); err != nil {
		t.Fatalf("unmarshal signatures: %v", err)
	}
	if len(signatures) != 1 || signatures[0].Counter != 0 {
		t.Fatalf("unexpected signatures payload: %+v", signatures)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/devices/"+device.ID+"/signatures/0", nil)
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for get signature, got %d, body=%s", getRec.Code, getRec.Body.String())
	}

	invalidCounterReq := httptest.NewRequest(http.MethodGet, "/devices/"+device.ID+"/signatures/abc", nil)
	invalidCounterRec := httptest.NewRecorder()
	router.ServeHTTP(invalidCounterRec, invalidCounterReq)

	if invalidCounterRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid signature counter, got %d", invalidCounterRec.Code)
	}
}
