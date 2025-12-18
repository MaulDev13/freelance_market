package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"freelance_market/config"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type GoogleOAuthService struct {
	oauthConfig *oauth2.Config
}

func NewGoogleOAuthService(cfg *config.GoogleOAuthConfig) *GoogleOAuthService {
	return &GoogleOAuthService{
		oauthConfig: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes: []string{
				"https://www.googleapis.com/auth/userinfo.email",
				"https://www.googleapis.com/auth/userinfo.profile",
			},
			Endpoint: google.Endpoint,
		},
	}
}

func (g *GoogleOAuthService) GetLoginURL() string {
	println("RedirectURL used:", g.oauthConfig.RedirectURL)

	url := g.oauthConfig.AuthCodeURL(
		"random-state",
		oauth2.SetAuthURLParam("prompt", "consent"),
	)
	println("Auth URL:", url)
	return url

	// return g.oauthConfig.AuthCodeURL(
	// 	"random-state",
	// 	oauth2.SetAuthURLParam("prompt", "consent"),
	// 	// oauth2.SetAuthURLParam("prompt", "select_account")
	// )
}

func (g *GoogleOAuthService) HandleCallback(code string) (map[string]interface{}, error) {
	token, err := g.oauthConfig.Exchange(context.Background(), code)
	if err != nil {
		return nil, err
	}

	client := g.oauthConfig.Client(context.Background(), token)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to get user info")
	}

	var data map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	if data["email"] == nil {
		return nil, errors.New("failed to retrieve email from user info")
	}

	return data, nil
}
