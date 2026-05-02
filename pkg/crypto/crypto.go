package crypto

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/openpgp"        //nolint:staticcheck
	"golang.org/x/crypto/openpgp/armor"  //nolint:staticcheck
)

// HashPassword hashes a plain-text password with bcrypt
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword compares a bcrypt hash with a plain-text password
func CheckPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// HashCVV hashes a CVV with bcrypt
func HashCVV(cvv string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// ComputeHMAC computes HMAC-SHA256
func ComputeHMAC(data string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

// EncryptPGP encrypts data with a PGP public key (ASCII-armored)
func EncryptPGP(data, publicKeyArmored string) (string, error) {
	entityList, err := openpgp.ReadArmoredKeyRing(strings.NewReader(publicKeyArmored))
	if err != nil {
		return "", fmt.Errorf("read pgp key: %w", err)
	}

	buf := &bytes.Buffer{}
	w, err := armor.Encode(buf, "PGP MESSAGE", nil)
	if err != nil {
		return "", fmt.Errorf("armor encode: %w", err)
	}

	plainWriter, err := openpgp.Encrypt(w, entityList, nil, nil, nil)
	if err != nil {
		return "", fmt.Errorf("pgp encrypt: %w", err)
	}
	if _, err := plainWriter.Write([]byte(data)); err != nil {
		return "", fmt.Errorf("write plain: %w", err)
	}
	plainWriter.Close()
	w.Close()

	return buf.String(), nil
}

// DecryptPGP decrypts PGP-encrypted data with a private key entity
func DecryptPGP(encryptedArmored string, entity *openpgp.Entity) (string, error) {
	block, err := armor.Decode(strings.NewReader(encryptedArmored))
	if err != nil {
		return "", fmt.Errorf("armor decode: %w", err)
	}

	md, err := openpgp.ReadMessage(block.Body, openpgp.EntityList{entity}, nil, nil)
	if err != nil {
		return "", fmt.Errorf("pgp read message: %w", err)
	}

	buf := &bytes.Buffer{}
	if _, err := buf.ReadFrom(md.UnverifiedBody); err != nil {
		return "", fmt.Errorf("read decrypted body: %w", err)
	}
	return buf.String(), nil
}

// GenerateCardNumber generates a valid 16-digit Luhn card number
func GenerateCardNumber() string {
	b := make([]byte, 15)
	rand.Read(b)

	digits := make([]int, 15)
	digits[0] = 4 // Visa-like prefix
	for i := 1; i < 15; i++ {
		digits[i] = int(b[i]) % 10
	}

	check := luhnCheckDigit(digits)
	var sb strings.Builder
	for _, d := range digits {
		fmt.Fprintf(&sb, "%d", d)
	}
	fmt.Fprintf(&sb, "%d", check)
	return sb.String()
}

func luhnCheckDigit(digits []int) int {
	sum := 0
	for i, d := range digits {
		if i%2 == 0 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return (10 - (sum % 10)) % 10
}

// GenerateCVV generates a random 3-digit CVV
func GenerateCVV() string {
	b := make([]byte, 3)
	rand.Read(b)
	return fmt.Sprintf("%03d", (int(b[0])%10)*100+(int(b[1])%10)*10+(int(b[2])%10))
}

// GenerateExpiry generates a card expiry date 3 years from now in MM/YY format
func GenerateExpiry() string {
	exp := time.Now().AddDate(3, 0, 0)
	return fmt.Sprintf("%02d/%02d", int(exp.Month()), exp.Year()%100)
}
