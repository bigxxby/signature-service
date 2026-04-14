package service

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"

	"signature-service/internal/crypto"
	"signature-service/internal/domain"
	"signature-service/internal/repository"
)

func setupService(t *testing.T) *SignatureService {
	t.Helper()
	repo := repository.NewMemoryDeviceRepository()
	registry := crypto.NewRegistry()
	return NewSignatureService(repo, registry)
}

func TestSignTransaction_BaseCaseAndChaining(t *testing.T) {
	svc := setupService(t)

	device, err := svc.CreateDevice(CreateDeviceInput{Algorithm: domain.AlgorithmRSA, Label: "main"})
	if err != nil {
		t.Fatalf("create device: %v", err)
	}

	first, err := svc.SignTransaction(SignInput{DeviceID: device.ID, Data: "tx-1"})
	if err != nil {
		t.Fatalf("first sign: %v", err)
	}

	expectedLast := base64.StdEncoding.EncodeToString([]byte(device.ID))
	if !strings.HasSuffix(first.SignedData, "_"+expectedLast) {
		t.Fatalf("expected first signed_data suffix with base64(device id), got: %s", first.SignedData)
	}
	if !strings.HasPrefix(first.SignedData, "0_tx-1_") {
		t.Fatalf("expected first signed_data to start with counter 0, got: %s", first.SignedData)
	}

	second, err := svc.SignTransaction(SignInput{DeviceID: device.ID, Data: "tx-2"})
	if err != nil {
		t.Fatalf("second sign: %v", err)
	}

	if !strings.HasPrefix(second.SignedData, "1_tx-2_") {
		t.Fatalf("expected second signed_data to start with counter 1, got: %s", second.SignedData)
	}
	if !strings.HasSuffix(second.SignedData, "_"+first.Signature) {
		t.Fatalf("expected second signed_data to include previous signature, got: %s", second.SignedData)
	}

	loaded, err := svc.GetDevice(device.ID)
	if err != nil {
		t.Fatalf("get device: %v", err)
	}
	if loaded.SignatureCounter != 2 {
		t.Fatalf("expected signature_counter=2, got=%d", loaded.SignatureCounter)
	}
}

func TestSignTransaction_ConcurrentMonotonicNoGaps(t *testing.T) {
	svc := setupService(t)

	device, err := svc.CreateDevice(CreateDeviceInput{Algorithm: domain.AlgorithmECC, Label: "concurrent"})
	if err != nil {
		t.Fatalf("create device: %v", err)
	}

	const n = 50
	results := make(chan *SignatureResponse, n)
	errs := make(chan error, n)

	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			resp, signErr := svc.SignTransaction(SignInput{DeviceID: device.ID, Data: "tx"})
			if signErr != nil {
				errs <- signErr
				return
			}
			results <- resp
		}(i)
	}
	wg.Wait()
	close(results)
	close(errs)

	for signErr := range errs {
		if signErr != nil {
			t.Fatalf("concurrent sign failed: %v", signErr)
		}
	}

	seen := make(map[string]struct{}, n)
	for resp := range results {
		parts := strings.SplitN(resp.SignedData, "_", 3)
		if len(parts) != 3 {
			t.Fatalf("unexpected signed_data format: %s", resp.SignedData)
		}
		seen[parts[0]] = struct{}{}
	}

	if len(seen) != n {
		t.Fatalf("expected %d unique counters, got %d", n, len(seen))
	}

	for i := 0; i < n; i++ {
		k := strconv.Itoa(i)
		if _, ok := seen[k]; !ok {
			t.Fatalf("missing counter value %d", i)
		}
	}

	loaded, err := svc.GetDevice(device.ID)
	if err != nil {
		t.Fatalf("get device: %v", err)
	}
	if loaded.SignatureCounter != n {
		t.Fatalf("expected signature_counter=%d, got=%d", n, loaded.SignatureCounter)
	}
}

func TestListAndGetSignatures(t *testing.T) {
	svc := setupService(t)

	device, err := svc.CreateDevice(CreateDeviceInput{Algorithm: domain.AlgorithmRSA, Label: "history"})
	if err != nil {
		t.Fatalf("create device: %v", err)
	}

	first, err := svc.SignTransaction(SignInput{DeviceID: device.ID, Data: "alpha"})
	if err != nil {
		t.Fatalf("first sign: %v", err)
	}
	second, err := svc.SignTransaction(SignInput{DeviceID: device.ID, Data: "beta"})
	if err != nil {
		t.Fatalf("second sign: %v", err)
	}

	sigs, err := svc.ListSignatures(device.ID)
	if err != nil {
		t.Fatalf("list signatures: %v", err)
	}
	if len(sigs) != 2 {
		t.Fatalf("expected 2 signatures, got %d", len(sigs))
	}
	if sigs[0].Counter != 0 || sigs[0].Signature != first.Signature {
		t.Fatalf("unexpected first signature record: %+v", sigs[0])
	}
	if sigs[1].Counter != 1 || sigs[1].Signature != second.Signature {
		t.Fatalf("unexpected second signature record: %+v", sigs[1])
	}

	byCounter, err := svc.GetSignature(device.ID, 1)
	if err != nil {
		t.Fatalf("get signature by counter: %v", err)
	}
	if byCounter.SignedData != second.SignedData {
		t.Fatalf("expected signed_data=%q, got=%q", second.SignedData, byCounter.SignedData)
	}

	_, err = svc.GetSignature(device.ID, 99)
	if !errors.Is(err, ErrSignatureNotFound) {
		t.Fatalf("expected ErrSignatureNotFound, got: %v", err)
	}
}
