package app

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	MinPassword = 8
	iterations  = 600_000
)

var b64 = base64.RawStdEncoding

// HashPassword returns a salted PBKDF2 hash for the secrets file.
func HashPassword(password string) (string, error) {
	if len(password) < MinPassword || len(password) > 200 {
		return "", fmt.Errorf("the password must have %d to 200 characters", MinPassword)
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		return "", err
	}
	return strings.Join([]string{"pbkdf2", strconv.Itoa(iterations), b64.EncodeToString(salt), b64.EncodeToString(key)}, "$"), nil
}

func checkPassword(hash, password string) bool {
	p := strings.Split(hash, "$")
	if len(p) != 4 || p[0] != "pbkdf2" || len(password) > 200 {
		return false
	}
	n, err1 := strconv.Atoi(p[1])
	salt, err2 := b64.DecodeString(p[2])
	want, err3 := b64.DecodeString(p[3])
	if errors.Join(err1, err2, err3) != nil || n < 1 || n > 10_000_000 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, n, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}
