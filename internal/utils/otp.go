package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// GenerateOTP generates a 6-digit OTP code
func GenerateOTP() (string, error) {
	max := big.NewInt(1000000)
	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func GenerateNDigitCode(n int) (string, error) {
    if n <= 0 { return "", nil }
    max := big.NewInt(1)
    for i := 0; i < n; i++ { max.Mul(max, big.NewInt(10)) }
    m := new(big.Int).Sub(max, big.NewInt(1))
    x, err := rand.Int(rand.Reader, new(big.Int).Add(m, big.NewInt(1)))
    if err != nil { return "", err }
    s := fmt.Sprintf("%0*d", n, x.Int64())
    return s, nil
}
