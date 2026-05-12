package util

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"time"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

type requestIDKey string

const (
	TimeFormatYYYYMMDD   = "2006-01-02"
	TimeFormatDDMMYYYY   = "02-01-2006"
	TimeFormatWithTime   = "2006-01-02 15:04:05"
	TimeFormatYYYYMMDDTZ = "2006-01-02T15:04:05Z"

	RequestIDKey requestIDKey = "X-TOT-Request-ID"
)

func GetRequestID(ctx context.Context) string {
	id := ctx.Value(RequestIDKey)
	if str, ok := id.(string); ok {
		return str
	}
	return ""
}

func RequestIDLog(ctx context.Context) string {
	requestID := GetRequestID(ctx)
	return fmt.Sprintf("RequestID : %v : ", requestID)
}

func GenerateRandomState(length int) (string, error) {
	b := make([]byte, length)

	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}

// Encrypt encrypts plaintext using AES-256 GCM.
func Encrypt(key, plaintext []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts ciphertext using AES-256 GCM.
func Decrypt(key []byte, encryptedString string) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedString)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, err
	}
	return plaintext, nil
}

func HumanDate(t time.Time) string {
	s := t.Format("02 Jan 2006")
	return s
}
