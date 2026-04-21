package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
)

type AESGCM struct {
	key        []byte
	keyVersion string
}

type Envelope struct {
	Ciphertext []byte
	Nonce      []byte
	Checksum   string
	KeyVersion string
}

func NewService(keyHex, keyVersion string) (*AESGCM, error) {
	key, err := hex.DecodeString(keyHex)
	if err != nil {
		return nil, fmt.Errorf("decode encryption key: %w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("expected 32-byte AES key, got %d bytes", len(key))
	}
	if keyVersion == "" {
		keyVersion = "v1"
	}

	return &AESGCM{key: key, keyVersion: keyVersion}, nil
}

func NewAESGCM(keyVersion string, key []byte) (*AESGCM, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("expected 32-byte AES key, got %d bytes", len(key))
	}
	if keyVersion == "" {
		keyVersion = "v1"
	}
	return &AESGCM{key: key, keyVersion: keyVersion}, nil
}

func (s *AESGCM) Encrypt(plain []byte) (Envelope, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return Envelope{}, fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return Envelope{}, fmt.Errorf("create gcm: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return Envelope{}, fmt.Errorf("read nonce: %w", err)
	}
	ciphertext := gcm.Seal(nil, nonce, plain, nil)

	return Envelope{
		Ciphertext: ciphertext,
		Nonce:      nonce,
		Checksum:   checksum(plain),
		KeyVersion: s.keyVersion,
	}, nil
}

func (s *AESGCM) Decrypt(ciphertext, nonce []byte) ([]byte, error) {
	block, err := aes.NewCipher(s.key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt payload: %w", err)
	}
	return plain, nil
}

func (s *AESGCM) DecryptEnvelope(envelope Envelope) ([]byte, error) {
	return s.Decrypt(envelope.Ciphertext, envelope.Nonce)
}

func checksum(plain []byte) string {
	sum := sha256.Sum256(plain)
	return hex.EncodeToString(sum[:])
}
