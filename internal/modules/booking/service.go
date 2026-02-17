package booking

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ronnakrit/chat-api/internal/config"
)

type Service struct {
	repo *Repository
	cfg  *config.Config
}

func NewService(repo *Repository, cfg *config.Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

// ---- Google OAuth ----

func (s *Service) GetAuthURL(tenantID string) string {
	redirectURI := s.getRedirectURI()
	return fmt.Sprintf(
		"https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=%s&access_type=offline&prompt=consent&state=%s",
		url.QueryEscape(s.cfg.GoogleClientID),
		url.QueryEscape(redirectURI),
		url.QueryEscape("https://www.googleapis.com/auth/calendar https://www.googleapis.com/auth/calendar.events https://www.googleapis.com/auth/userinfo.email"),
		url.QueryEscape(tenantID),
	)
}

func (s *Service) getRedirectURI() string {
	// Always use the production URL for Google OAuth redirect
	return "https://game.expert8sols.com/api/google/callback"
}

type googleTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
}

type googleUserInfo struct {
	Email string `json:"email"`
}

func (s *Service) ExchangeCode(ctx context.Context, code, tenantID string) error {
	redirectURI := s.getRedirectURI()

	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", s.cfg.GoogleClientID)
	data.Set("client_secret", s.cfg.GoogleClientSecret)
	data.Set("redirect_uri", redirectURI)
	data.Set("grant_type", "authorization_code")

	resp, err := http.Post("https://oauth2.googleapis.com/token", "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("token exchange failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return fmt.Errorf("token exchange returned %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp googleTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return fmt.Errorf("failed to parse token response: %w", err)
	}

	// Get user email
	email := ""
	if tokenResp.AccessToken != "" {
		email = s.getUserEmail(tokenResp.AccessToken)
	}

	expiry := time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)

	token := &GoogleCalendarToken{
		TenantID:     tenantID,
		GoogleEmail:  email,
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		TokenExpiry:  expiry,
	}

	return s.repo.SaveToken(token)
}

func (s *Service) getUserEmail(accessToken string) string {
	req, _ := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var info googleUserInfo
	json.NewDecoder(resp.Body).Decode(&info)
	return info.Email
}

func (s *Service) GetConnectionStatus(tenantID string) (*GoogleCalendarToken, error) {
	return s.repo.GetToken(tenantID)
}

func (s *Service) Disconnect(tenantID string) error {
	return s.repo.DeleteToken(tenantID)
}

func (s *Service) getValidAccessToken(tenantID string) (string, error) {
	token, err := s.repo.GetToken(tenantID)
	if err != nil {
		return "", err
	}
	if token == nil {
		return "", fmt.Errorf("google calendar not connected")
	}

	log.Printf("[Google] Token expiry: %s, now: %s", token.TokenExpiry.Format(time.RFC3339), time.Now().Format(time.RFC3339))

	// Check if token is expired (with 5 min buffer)
	if time.Now().After(token.TokenExpiry.Add(-5 * time.Minute)) {
		log.Printf("[Google] Token expired, refreshing...")
		newToken, err := s.refreshAccessToken(token.RefreshToken)
		if err != nil {
			return "", fmt.Errorf("failed to refresh token: %w", err)
		}
		expiry := time.Now().Add(time.Duration(newToken.ExpiresIn) * time.Second)
		if err := s.repo.UpdateAccessToken(tenantID, newToken.AccessToken, expiry); err != nil {
			log.Printf("[Google] Failed to save refreshed token: %v", err)
		}
		return newToken.AccessToken, nil
	}

	return token.AccessToken, nil
}

func (s *Service) refreshAccessToken(refreshToken string) (*googleTokenResponse, error) {
	data := url.Values{}
	data.Set("client_id", s.cfg.GoogleClientID)
	data.Set("client_secret", s.cfg.GoogleClientSecret)
	data.Set("refresh_token", refreshToken)
	data.Set("grant_type", "refresh_token")

	resp, err := http.Post("https://oauth2.googleapis.com/token", "application/x-www-form-urlencoded", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("refresh token returned %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp googleTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}
	return &tokenResp, nil
}

// ---- Google Calendar API ----

type googleCalendarEvent struct {
	ID          string `json:"id"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	Start       struct {
		DateTime string `json:"dateTime"`
		Date     string `json:"date"`
	} `json:"start"`
	End struct {
		DateTime string `json:"dateTime"`
		Date     string `json:"date"`
	} `json:"end"`
	Status string `json:"status"`
}

type googleCalendarListResponse struct {
	Items []googleCalendarEvent `json:"items"`
}

func (s *Service) GetCalendarEvents(tenantID string, startTime, endTime time.Time) ([]CalendarEvent, error) {
	accessToken, err := s.getValidAccessToken(tenantID)
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf(
		"https://www.googleapis.com/calendar/v3/calendars/primary/events?timeMin=%s&timeMax=%s&singleEvents=true&orderBy=startTime&maxResults=250",
		url.QueryEscape(startTime.Format(time.RFC3339)),
		url.QueryEscape(endTime.Format(time.RFC3339)),
	)

	log.Printf("[Google Calendar] Fetching events: %s to %s", startTime.Format(time.RFC3339), endTime.Format(time.RFC3339))

	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch calendar events: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("[Google Calendar] API error %d: %s", resp.StatusCode, string(body))
		return nil, fmt.Errorf("calendar API returned %d: %s", resp.StatusCode, string(body))
	}

	var calResp googleCalendarListResponse
	if err := json.NewDecoder(resp.Body).Decode(&calResp); err != nil {
		return nil, err
	}

	// Get bookings from DB to mark which events are bookings
	bookings, _ := s.repo.ListBookings(tenantID, startTime, endTime)
	bookingEventIDs := make(map[string]bool)
	for _, b := range bookings {
		if b.GoogleEventID != "" {
			bookingEventIDs[b.GoogleEventID] = true
		}
	}

	var events []CalendarEvent
	for _, e := range calResp.Items {
		if e.Status == "cancelled" {
			continue
		}
		var start, end time.Time
		if e.Start.DateTime != "" {
			start, _ = time.Parse(time.RFC3339, e.Start.DateTime)
			end, _ = time.Parse(time.RFC3339, e.End.DateTime)
		} else if e.Start.Date != "" {
			start, _ = time.Parse("2006-01-02", e.Start.Date)
			end, _ = time.Parse("2006-01-02", e.End.Date)
		}

		events = append(events, CalendarEvent{
			ID:          e.ID,
			Title:       e.Summary,
			Description: e.Description,
			StartTime:   start,
			EndTime:     end,
			IsBooking:   bookingEventIDs[e.ID],
			Status:      e.Status,
		})
	}

	return events, nil
}

func (s *Service) CreateGoogleEvent(tenantID string, booking *Booking) (string, error) {
	accessToken, err := s.getValidAccessToken(tenantID)
	if err != nil {
		return "", err
	}

	channelLabel := ""
	if booking.ChannelType != "" {
		channelLabel = fmt.Sprintf("[%s] ", strings.ToUpper(booking.ChannelType))
	}

	eventBody := map[string]interface{}{
		"summary":     channelLabel + booking.Title,
		"description": fmt.Sprintf("ลูกค้า: %s\nโทร: %s\nช่องทาง: %s %s\n\n%s", booking.CustomerName, booking.CustomerPhone, booking.ChannelType, booking.ChannelName, booking.Description),
		"start": map[string]string{
			"dateTime": booking.StartTime.Format(time.RFC3339),
			"timeZone": "Asia/Bangkok",
		},
		"end": map[string]string{
			"dateTime": booking.EndTime.Format(time.RFC3339),
			"timeZone": "Asia/Bangkok",
		},
	}

	bodyBytes, _ := json.Marshal(eventBody)
	log.Printf("[Google Calendar] Creating event: %s at %s", booking.Title, booking.StartTime.Format(time.RFC3339))

	req, _ := http.NewRequest("POST", "https://www.googleapis.com/calendar/v3/calendars/primary/events", strings.NewReader(string(bodyBytes)))
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to create calendar event: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	log.Printf("[Google Calendar] Create event response %d: %s", resp.StatusCode, string(respBody))

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("create event returned %d: %s", resp.StatusCode, string(respBody))
	}

	var created googleCalendarEvent
	json.Unmarshal(respBody, &created)
	log.Printf("[Google Calendar] Created event ID: %s", created.ID)
	return created.ID, nil
}

func (s *Service) DeleteGoogleEvent(tenantID, eventID string) error {
	accessToken, err := s.getValidAccessToken(tenantID)
	if err != nil {
		return err
	}

	apiURL := fmt.Sprintf("https://www.googleapis.com/calendar/v3/calendars/primary/events/%s", eventID)
	req, _ := http.NewRequest("DELETE", apiURL, nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 204 && resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete event returned %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

// ---- Booking CRUD ----

func (s *Service) ListBookings(tenantID string, startTime, endTime time.Time) ([]Booking, error) {
	return s.repo.ListBookings(tenantID, startTime, endTime)
}

func (s *Service) GetBooking(tenantID, id string) (*Booking, error) {
	return s.repo.GetBooking(tenantID, id)
}

func (s *Service) CreateBooking(tenantID string, b *Booking) error {
	b.TenantID = tenantID
	if b.Status == "" {
		b.Status = "confirmed"
	}

	// Save to DB first
	if err := s.repo.CreateBooking(b); err != nil {
		return err
	}

	// Try to create Google Calendar event
	eventID, err := s.CreateGoogleEvent(tenantID, b)
	if err != nil {
		log.Printf("[Booking] Failed to create Google Calendar event: %v", err)
		// Don't fail the booking if Google Calendar fails
	} else {
		b.GoogleEventID = eventID
		s.repo.UpdateBookingGoogleEventID(b.ID, eventID)
	}

	return nil
}

func (s *Service) CancelBooking(tenantID, id string) error {
	booking, err := s.repo.GetBooking(tenantID, id)
	if err != nil {
		return err
	}
	if booking == nil {
		return fmt.Errorf("booking not found")
	}

	// Cancel in DB
	if err := s.repo.CancelBooking(tenantID, id); err != nil {
		return err
	}

	// Delete from Google Calendar
	if booking.GoogleEventID != "" {
		if err := s.DeleteGoogleEvent(tenantID, booking.GoogleEventID); err != nil {
			log.Printf("[Booking] Failed to delete Google Calendar event: %v", err)
		}
	}

	return nil
}

func (s *Service) GetFreeSlots(tenantID string, date time.Time) ([]FreeSlot, error) {
	loc, _ := time.LoadLocation("Asia/Bangkok")
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 9, 0, 0, 0, loc) // 09:00
	dayEnd := time.Date(date.Year(), date.Month(), date.Day(), 18, 0, 0, 0, loc)  // 18:00

	events, err := s.GetCalendarEvents(tenantID, dayStart, dayEnd)
	if err != nil {
		log.Printf("[Booking] GetCalendarEvents failed for free slots, showing all slots as free: %v", err)
		events = []CalendarEvent{} // Show all slots as free if calendar fails
	}

	// Build busy intervals
	type interval struct {
		start, end time.Time
	}
	var busy []interval
	for _, e := range events {
		if !e.StartTime.IsZero() && !e.EndTime.IsZero() {
			busy = append(busy, interval{e.StartTime, e.EndTime})
		}
	}

	// Generate 1-hour slots from 09:00 to 18:00
	var slots []FreeSlot
	slotDuration := 1 * time.Hour
	for t := dayStart; t.Before(dayEnd); t = t.Add(slotDuration) {
		slotEnd := t.Add(slotDuration)
		isFree := true
		for _, b := range busy {
			// Check overlap
			if t.Before(b.end) && slotEnd.After(b.start) {
				isFree = false
				break
			}
		}
		if isFree {
			slots = append(slots, FreeSlot{StartTime: t, EndTime: slotEnd})
		}
	}

	return slots, nil
}
