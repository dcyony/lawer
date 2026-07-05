package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type Claims struct {
	UserID int64    `json:"user_id"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
	Exp    int64    `json:"exp"`
	Iat    int64    `json:"iat"`
}

type Manager struct {
	secret          []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

func NewManager(secret string, accessHours, refreshHours int) *Manager {
	if accessHours <= 0 {
		accessHours = 2
	}
	if refreshHours <= 0 {
		refreshHours = 168
	}
	return &Manager{
		secret:          []byte(secret),
		accessTokenTTL:  time.Duration(accessHours) * time.Hour,
		refreshTokenTTL: time.Duration(refreshHours) * time.Hour,
	}
}

func (m *Manager) GenerateAccessToken(userID int64, email string, roles []string) (string, int64, error) {
	return m.sign(userID, email, roles, m.accessTokenTTL)
}

func (m *Manager) GenerateRefreshToken(userID int64, email string, roles []string) (string, error) {
	token, _, err := m.sign(userID, email, roles, m.refreshTokenTTL)
	return token, err
}

func (m *Manager) sign(userID int64, email string, roles []string, ttl time.Duration) (string, int64, error) {
	now := time.Now()
	claims := Claims{
		UserID: userID,
		Email:  email,
		Roles:  roles,
		Iat:    now.Unix(),
		Exp:    now.Add(ttl).Unix(),
	}
	token, err := m.encode(claims)
	if err != nil {
		return "", 0, err
	}
	return token, int64(ttl.Seconds()), nil
}

func (m *Manager) Parse(tokenString string) (*Claims, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid token")
	}
	signingInput := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(sign(m.secret, signingInput))) {
		return nil, errors.New("invalid signature")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, err
	}
	if time.Now().Unix() > claims.Exp {
		return nil, errors.New("token expired")
	}
	return &claims, nil
}

func (m *Manager) encode(claims Claims) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signingInput := header + "." + payload
	return signingInput + "." + sign(m.secret, signingInput), nil
}

func sign(secret []byte, input string) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(input))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
