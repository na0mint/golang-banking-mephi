package service

import (
	"fmt"
	"math/rand"
	"time"
)

// GenerateCardNumber generates a valid 16-digit card number using the Luhn algorithm.
func GenerateCardNumber() string {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// BIN for the bank (first 6 digits), e.g. 400000 (Visa-like)
	prefix := "400000"
	digits := make([]int, 16)
	for i, ch := range prefix {
		digits[i] = int(ch - '0')
	}
	for i := len(prefix); i < 15; i++ {
		digits[i] = rng.Intn(10)
	}
	digits[15] = luhnCheckDigit(digits[:15])

	result := ""
	for _, d := range digits {
		result += fmt.Sprintf("%d", d)
	}
	return result
}

// luhnCheckDigit returns the check digit for a sequence of digits.
func luhnCheckDigit(digits []int) int {
	sum := 0
	for i, d := range digits {
		if (len(digits)-i)%2 == 0 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return (10 - sum%10) % 10
}

// ValidateLuhn checks whether a card number satisfies the Luhn algorithm.
func ValidateLuhn(number string) bool {
	digits := make([]int, len(number))
	for i, ch := range number {
		if ch < '0' || ch > '9' {
			return false
		}
		digits[i] = int(ch - '0')
	}
	check := digits[len(digits)-1]
	return luhnCheckDigit(digits[:len(digits)-1]) == check
}

// GenerateExpiry returns a card expiry 3 years from now in MM/YY format.
func GenerateExpiry() string {
	exp := time.Now().AddDate(3, 0, 0)
	return fmt.Sprintf("%02d/%02d", exp.Month(), exp.Year()%100)
}

// GenerateCVV returns a random 3-digit CVV string.
func GenerateCVV() string {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	return fmt.Sprintf("%03d", rng.Intn(1000))
}
