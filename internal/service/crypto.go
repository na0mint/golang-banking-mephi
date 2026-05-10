package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"

	pgppacket "github.com/ProtonMail/go-crypto/openpgp/packet"
	"github.com/ProtonMail/go-crypto/openpgp"
	"golang.org/x/crypto/bcrypt"
)

// PGP symmetric encryption using a passphrase.

func PGPEncrypt(plaintext, passphrase string) (string, error) {
	var buf bytes.Buffer
	w, err := openpgp.SymmetricallyEncrypt(&buf, []byte(passphrase), nil, &pgppacket.Config{})
	if err != nil {
		return "", fmt.Errorf("инициализация PGP-шифрования: %w", err)
	}
	if _, err := io.WriteString(w, plaintext); err != nil {
		return "", fmt.Errorf("запись при PGP-шифровании: %w", err)
	}
	if err := w.Close(); err != nil {
		return "", fmt.Errorf("завершение PGP-шифрования: %w", err)
	}
	return hex.EncodeToString(buf.Bytes()), nil
}

func PGPDecrypt(ciphertextHex, passphrase string) (string, error) {
	data, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return "", fmt.Errorf("декодирование из hex при PGP: %w", err)
	}
	md, err := openpgp.ReadMessage(bytes.NewReader(data), nil,
		func(keys []openpgp.Key, symmetric bool) ([]byte, error) {
			return []byte(passphrase), nil
		}, nil)
	if err != nil {
		return "", fmt.Errorf("чтение PGP-сообщения: %w", err)
	}
	plain, err := io.ReadAll(md.UnverifiedBody)
	if err != nil {
		return "", fmt.Errorf("чтение тела PGP-сообщения: %w", err)
	}
	return string(plain), nil
}

func ComputeHMAC(data, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func VerifyHMAC(data, secret, expected string) bool {
	computed := ComputeHMAC(data, secret)
	return hmac.Equal([]byte(computed), []byte(expected))
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func CheckPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func HashCVV(cvv string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
