package crypto

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"

	"signature-service/internal/domain"
)

type Signer interface {
	GenerateKeyPair() (publicKeyPEM string, privateKeyPEM string, err error)
	Sign(privateKeyPEM string, data []byte) ([]byte, error)
}

type Registry struct {
	signers map[domain.SignatureAlgorithm]Signer
}

func NewRegistry() *Registry {
	return &Registry{
		signers: map[domain.SignatureAlgorithm]Signer{
			domain.AlgorithmRSA: &RSASigner{},
			domain.AlgorithmECC: &ECDSASigner{},
		},
	}
}

func (r *Registry) SignerFor(algorithm domain.SignatureAlgorithm) (Signer, error) {
	signer, ok := r.signers[algorithm]
	if !ok {
		return nil, fmt.Errorf("unsupported signing algorithm: %s", algorithm)
	}
	return signer, nil
}

type RSASigner struct{}

func (s *RSASigner) GenerateKeyPair() (string, string, error) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", err
	}

	privDER := x509.MarshalPKCS1PrivateKey(priv)
	privPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: privDER})

	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return "", "", err
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})

	return string(pubPEM), string(privPEM), nil
}

func (s *RSASigner) Sign(privateKeyPEM string, data []byte) ([]byte, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return nil, errors.New("invalid PEM for RSA private key")
	}

	priv, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	hash := sha256.Sum256(data)
	return rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, hash[:])
}

type ECDSASigner struct{}

func (s *ECDSASigner) GenerateKeyPair() (string, string, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", err
	}

	privDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		return "", "", err
	}
	privPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: privDER})

	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return "", "", err
	}
	pubPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER})

	return string(pubPEM), string(privPEM), nil
}

func (s *ECDSASigner) Sign(privateKeyPEM string, data []byte) ([]byte, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	if block == nil {
		return nil, errors.New("invalid PEM for EC private key")
	}

	priv, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	hash := sha256.Sum256(data)
	return ecdsa.SignASN1(rand.Reader, priv, hash[:])
}
