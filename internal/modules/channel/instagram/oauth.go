package instagram

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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
