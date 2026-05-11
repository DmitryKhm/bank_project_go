package utils

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"math/big"
	"time"
)

func HashPassword(p string) (string, error) {
	b, e := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(b), e
}
func CheckPassword(hash, p string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p))
}
func HashCVV(cvv string) (string, error) { return HashPassword(cvv) }
func ComputeHMAC(data string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}
func VerifyHMAC(data, signature string, secret []byte) bool {
	expected := ComputeHMAC(data, secret)
	return hmac.Equal([]byte(expected), []byte(signature))
}
func GenerateCVV() (string, error) {
	n, e := rand.Int(rand.Reader, big.NewInt(900))
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%03d", n.Int64()+100), nil
}
func GenerateExpiry() string { return time.Now().AddDate(3, 0, 0).Format("01/06") }
func GenerateLuhnCardNumber() (string, error) {
	prefix := "2200"
	digits := prefix
	for len(digits) < 15 {
		n, e := rand.Int(rand.Reader, big.NewInt(10))
		if e != nil {
			return "", e
		}
		digits += fmt.Sprint(n.Int64())
	}
	return digits + fmt.Sprint(luhnCheckDigit(digits)), nil
}
func luhnCheckDigit(number string) int {
	sum := 0
	alt := true
	for i := len(number) - 1; i >= 0; i-- {
		d := int(number[i] - '0')
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return (10 - sum%10) % 10
}
