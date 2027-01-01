package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

// Sign-in tokens are stateless HS256 JWTs: there is no session list and no
// revocation. Replacing jwt_secret invalidates all of them.
const tokenLife = 30 * 24 * time.Hour

var (
	jwtEncoding = base64.RawURLEncoding
	// The only header we issue or accept, so a token cannot choose its algorithm.
	jwtHeader = jwtEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
)

type claims struct {
	IssuedAt int64 `json:"iat"`
	Expires  int64 `json:"exp"`
}

func sign(key, data string) []byte {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(data))
	return mac.Sum(nil)
}

func newToken(key string, now time.Time) string {
	body, _ := json.Marshal(claims{now.Unix(), now.Add(tokenLife).Unix()})
	data := jwtHeader + "." + jwtEncoding.EncodeToString(body)
	return data + "." + jwtEncoding.EncodeToString(sign(key, data))
}

func validToken(key, token string, now time.Time) bool {
	parts := strings.Split(token, ".")
	if key == "" || len(parts) != 3 || parts[0] != jwtHeader {
		return false
	}
	sig, err := jwtEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(sig, sign(key, parts[0]+"."+parts[1])) {
		return false
	}
	body, err := jwtEncoding.DecodeString(parts[1])
	var c claims
	return err == nil && json.Unmarshal(body, &c) == nil && now.Unix() < c.Expires
}
