package instagram

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// subscribedFields must stay in sync with the Facebook channel's subscription.
// subscribed_apps replaces the field list for the app/Page pair, so a narrower
// set here would silently unsubscribe a Page already connected via Facebook.
const subscribedFields = "messages,messaging_postbacks,messaging_optins"

// exchangeLongLivedToken trades the short-lived user token for a long-lived one.
// Page access tokens derived from a short-lived user token expire after an hour,
// which would stop Instagram DMs from being sent the same day they are connected.
func exchangeLongLivedToken(clientID, clientSecret, shortLivedToken string) (string, error) {
	params := url.Values{}
	params.Set("grant_type", "fb_exchange_token")
	params.Set("client_id", clientID)
	params.Set("client_secret", clientSecret)
	params.Set("fb_exchange_token", shortLivedToken)

	resp, err := http.Get(GraphAPIURL + "/oauth/access_token?" + params.Encode())
	if err != nil {
		return "", fmt.Errorf("failed to get long-lived token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("facebook API error: %s", string(body))
	}

	var tokenResp FacebookTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if tokenResp.AccessToken == "" {
		return "", fmt.Errorf("empty long-lived token in response: %s", string(body))
	}

	return tokenResp.AccessToken, nil
}

// subscribePageWebhook subscribes the app to the Page that owns the Instagram
// professional account. Without it Meta delivers no messaging webhooks, so
// incoming DMs never reach the inbox even though outgoing sends work.
func subscribePageWebhook(pageID, pageAccessToken string) error {
	subscribeURL := fmt.Sprintf("%s/%s/subscribed_apps?subscribed_fields=%s&access_token=%s",
		GraphAPIURL, pageID, subscribedFields, url.QueryEscape(pageAccessToken))

	resp, err := http.Post(subscribeURL, "application/json", nil)
	if err != nil {
		return fmt.Errorf("failed to subscribe webhook: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("facebook API error: %s", string(body))
	}

	return nil
}

// Instagram API with Instagram Login ----------------------------------------------------

const (
	instagramAuthorizeURL = "https://www.instagram.com/oauth/authorize"
	instagramTokenURL     = "https://api.instagram.com/oauth/access_token"
	// Scopes required for DM inbox + replies.
	instagramLoginScopes = "instagram_business_basic,instagram_business_manage_messages"
	// Webhook fields to subscribe each connected Instagram account to.
	instagramSubscribedFields = "messages,messaging_postbacks"
)

type instagramTokenResult struct {
	AccessToken string
	UserID      string
}

// exchangeInstagramCode trades the authorization code for a short-lived Instagram user token.
func exchangeInstagramCode(clientID, clientSecret, redirectURI, code string) (*instagramTokenResult, error) {
	code = strings.TrimSuffix(strings.TrimSpace(code), "#_")
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", redirectURI)
	form.Set("code", code)

	resp, err := http.PostForm(instagramTokenURL, form)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("instagram token error: %s", string(body))
	}

	// The response is either flat or wrapped in {"data":[{...}]} depending on API version.
	var flat struct {
		AccessToken string      `json:"access_token"`
		UserID      json.Number `json:"user_id"`
		Data        []struct {
			AccessToken string      `json:"access_token"`
			UserID      json.Number `json:"user_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &flat); err != nil {
		return nil, fmt.Errorf("failed to parse token response: %w", err)
	}
	res := &instagramTokenResult{AccessToken: flat.AccessToken, UserID: flat.UserID.String()}
	if res.AccessToken == "" && len(flat.Data) > 0 {
		res.AccessToken, res.UserID = flat.Data[0].AccessToken, flat.Data[0].UserID.String()
	}
	if res.AccessToken == "" {
		return nil, fmt.Errorf("empty access token in response: %s", string(body))
	}
	return res, nil
}

// exchangeInstagramLongLived upgrades a short-lived token to a 60-day one.
func exchangeInstagramLongLived(clientSecret, shortToken string) (string, error) {
	q := url.Values{}
	q.Set("grant_type", "ig_exchange_token")
	q.Set("client_secret", clientSecret)
	q.Set("access_token", shortToken)
	resp, err := http.Get("https://graph.instagram.com/access_token?" + q.Encode())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("long-lived token error: %s", string(body))
	}
	var tr struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tr); err != nil || tr.AccessToken == "" {
		return "", fmt.Errorf("bad long-lived token response: %s", string(body))
	}
	return tr.AccessToken, nil
}

type instagramProfile struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

func fetchInstagramProfile(token string) (*instagramProfile, error) {
	resp, err := http.Get(fmt.Sprintf("%s/me?fields=user_id,username,name&access_token=%s", InstagramGraphURL, url.QueryEscape(token)))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("profile error: %s", string(body))
	}
	var raw struct {
		UserID   json.Number `json:"user_id"`
		ID       json.Number `json:"id"`
		Username string      `json:"username"`
		Name     string      `json:"name"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	p := &instagramProfile{UserID: raw.UserID.String(), Username: raw.Username, Name: raw.Name}
	if p.UserID == "" {
		p.UserID = raw.ID.String()
	}
	return p, nil
}

// subscribeInstagramWebhook subscribes the app to this Instagram account's messaging events.
func subscribeInstagramWebhook(igUserID, token string) error {
	u := fmt.Sprintf("%s/%s/subscribed_apps?subscribed_fields=%s&access_token=%s", InstagramGraphURL, igUserID, instagramSubscribedFields, url.QueryEscape(token))
	resp, err := http.Post(u, "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBodyBytes))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("subscribe error: %s", string(body))
	}
	return nil
}
