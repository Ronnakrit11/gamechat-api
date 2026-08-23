package platform

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type googleTokenInfo struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Aud           string `json:"aud"`
}

// verifyGoogleIDToken validates a Google Sign-In ID token (a JWT) by asking
// Google's tokeninfo endpoint to verify its signature and expiry, then
// checking the audience matches our OAuth client id so a token issued for a
// different app can't be replayed against this one.
func verifyGoogleIDToken(idToken, expectedClientID string) (*googleTokenInfo, error) {
	if idToken == "" {
		return nil, errors.New("missing google credential")
	}
	if expectedClientID == "" {
		return nil, errors.New("google sign-in is not configured")
	}

	endpoint := "https://oauth2.googleapis.com/tokeninfo?id_token=" + url.QueryEscape(idToken)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("failed to verify google token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("invalid or expired google token")
	}

	var info googleTokenInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return nil, err
	}

	if info.Aud != expectedClientID {
		return nil, errors.New("google token was issued for a different app")
	}
	if info.EmailVerified != "true" {
		return nil, errors.New("google email is not verified")
	}
	if info.Email == "" {
		return nil, errors.New("google token has no email")
	}

	return &info, nil
}
