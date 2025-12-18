package service

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"freelance_market/config"
)

type PosSSOService struct {
	cfg    *config.PosSSOConfig
	client *http.Client
}

func NewPosSSOService(cfg *config.PosSSOConfig) *PosSSOService {
	return &PosSSOService{
		cfg: cfg,
		client: &http.Client{
			Timeout: 12 * time.Second,
		},
	}
}

type tokenResp struct {
	AccessToken string `json:"access_token"`
}

func (s *PosSSOService) GetSSOToken() (string, error) {
	endpoint := s.cfg.BaseURL + "/token"

	form := url.Values{}
	form.Set("grant_type", "client_credentials")

	req, err := http.NewRequest("POST", endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}

	basic := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", s.cfg.ClientID, s.cfg.ClientSecret)))

	req.Header.Set("Authorization", "Basic "+basic)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("SSO token failed: status=%d body=%s", resp.StatusCode, string(body))
	}

	var tr tokenResp
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", err
	}
	if tr.AccessToken == "" {
		return "", errors.New("SSO token missing access_token")
	}
	return tr.AccessToken, nil
}

// Struktur response POS bisa beda; ini generic biar mirip Node: {success, data:[]}
type PosSSOResponse struct {
	Success bool                     `json:"success"`
	Data    []map[string]interface{} `json:"data"`
	Error   string                   `json:"error"`
	Message string                   `json:"message"`
}

func (s *PosSSOService) SSOLogin(accessToken, username, password string) (*PosSSOResponse, int, error) {
	endpoint := s.cfg.BaseURL + "/POS-SSO/1.1.0/auth/signIn"

	// Node kamu POST dengan x-www-form-urlencoded body kosong
	req, err := http.NewRequest("POST", endpoint, strings.NewReader(url.Values{}.Encode()))
	if err != nil {
		return nil, 0, err
	}

	posAuth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", username, password)))

	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("X-POS-Key", s.cfg.XPosKey)
	req.Header.Set("X-POS-Auth", posAuth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// Kalau POS API selalu JSON:
	var out PosSSOResponse
	if err := json.Unmarshal(body, &out); err != nil {
		// kalau response bukan format yang kita expect, tetap kasih diagnosa
		return nil, resp.StatusCode, fmt.Errorf("SSO login decode failed: status=%d body=%s err=%v", resp.StatusCode, string(body), err)
	}

	return &out, resp.StatusCode, nil
}
