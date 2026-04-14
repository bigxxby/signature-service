package domain

import "sync"

// SignatureAlgorithm represents supported signing algorithms.
type SignatureAlgorithm string

const (
	AlgorithmRSA SignatureAlgorithm = "RSA"
	AlgorithmECC SignatureAlgorithm = "ECC"
)

func (a SignatureAlgorithm) IsSupported() bool {
	return a == AlgorithmRSA || a == AlgorithmECC
}

// SignatureDevice models a signature device resource.
type SignatureDevice struct {
	ID               string             `json:"id"`
	Label            string             `json:"label,omitempty"`
	Algorithm        SignatureAlgorithm `json:"algorithm"`
	SignatureCounter uint64             `json:"signature_counter"`
	PublicKeyPEM     string             `json:"public_key"`

	privateKeyPEM string
	lastSignature string
	signatures    []SignatureRecord
	mu            sync.Mutex
}

type SignatureRecord struct {
	Counter    uint64 `json:"counter"`
	Signature  string `json:"signature"`
	SignedData string `json:"signed_data"`
}

func NewSignatureDevice(id string, algorithm SignatureAlgorithm, label, publicKeyPEM, privateKeyPEM string) *SignatureDevice {
	return &SignatureDevice{
		ID:               id,
		Label:            label,
		Algorithm:        algorithm,
		SignatureCounter: 0,
		PublicKeyPEM:     publicKeyPEM,
		privateKeyPEM:    privateKeyPEM,
	}
}

func (d *SignatureDevice) PrivateKeyPEM() string {
	return d.privateKeyPEM
}

func (d *SignatureDevice) LastSignature() string {
	return d.lastSignature
}

func (d *SignatureDevice) SetLastSignature(signature string) {
	d.lastSignature = signature
}

func (d *SignatureDevice) AppendSignature(record SignatureRecord) {
	d.signatures = append(d.signatures, record)
}

func (d *SignatureDevice) Signatures() []SignatureRecord {
	out := make([]SignatureRecord, len(d.signatures))
	copy(out, d.signatures)
	return out
}

func (d *SignatureDevice) SignatureByCounter(counter uint64) (SignatureRecord, bool) {
	for _, sig := range d.signatures {
		if sig.Counter == counter {
			return sig, true
		}
	}

	return SignatureRecord{}, false
}

func (d *SignatureDevice) Lock() {
	d.mu.Lock()
}

func (d *SignatureDevice) Unlock() {
	d.mu.Unlock()
}
