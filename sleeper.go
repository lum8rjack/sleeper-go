// Package sleeper provides a client for interacting with the Sleeper API.
//
// The Sleeper API is a read-only API that provides data about NFL games, players, and teams.
// Be mindful of the frequency of calls. A general rule is to stay under 1000 API calls per minute, otherwise, you risk being IP-blocked.
//
// The API is documented at https://docs.sleeper.app/api.
package sleeper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

const (
	sleeperBaseURL string = "https://api.sleeper.app"
)

// SeasonType is the regular-season or postseason segment in Sleeper URLs.
type SeasonType string

const (
	SeasonRegular SeasonType = "regular"
	SeasonPost    SeasonType = "post"
)

func (s SeasonType) validate() error {
	switch s {
	case SeasonRegular, SeasonPost:
		return nil
	default:
		return fmt.Errorf("invalid season type %q", s)
	}
}

var (
	errorCodes = map[int]string{
		400: "Bad Request",
		404: "Not Found",
		429: "Too Many Requests",
		500: "Internal Server Error",
		503: "Service Unavailable",
	}
)

// Client for interacting with the read-only Sleeper API.
type Client struct {
	httpClient *http.Client
	sleeperURL string
	avatarURL  string
	limiter    *rate.Limiter
}

// ClientOptions configures a Client. Zero values keep the defaults.
type ClientOptions struct {
	BaseURL   string
	AvatarURL string // Avatar CDN base, including /avatars. Empty uses https://sleepercdn.com/avatars.
	Timeout   time.Duration
	RateLimit float64 // Rate limit in requests per second
}

// Create a new Sleeper Client.
func NewClient() Client {
	client := Client{
		httpClient: &http.Client{
			Timeout: time.Minute,
		},
		sleeperURL: sleeperBaseURL,
		avatarURL:  avatarBaseURL,
		limiter:    rate.NewLimiter(rate.Limit(1000/60), 1), // Default: 1000 req/min, burst 1
	}
	return client
}

// NewClientWithOptions creates a new Sleeper Client with the given options.
func NewClientWithOptions(opts ClientOptions) Client {
	client := Client{
		httpClient: &http.Client{
			Timeout: time.Minute,
		},
		sleeperURL: sleeperBaseURL,
		avatarURL:  avatarBaseURL,
		limiter:    rate.NewLimiter(rate.Limit(1000/60), 1), // Default: 1000 req/min, burst 1
	}

	// Set the timeout for the HTTP client
	if opts.Timeout > 0 {
		client.httpClient.Timeout = opts.Timeout
	}

	// Set the base URL for the Sleeper API
	if opts.BaseURL != "" {
		client.sleeperURL = opts.BaseURL
	}

	if opts.AvatarURL != "" {
		client.avatarURL = opts.AvatarURL
	}

	// Set the rate limit for the Sleeper API
	if opts.RateLimit > 0 {
		client.limiter = rate.NewLimiter(rate.Limit(opts.RateLimit), 1)
	}

	return client
}

// Get the base URL for the Sleeper API.
func (c *Client) BaseURL() string {
	return c.sleeperURL
}

// APIError is returned when Sleeper responds with a non-200 status code.
type APIError struct {
	StatusCode int
	Status     string
}

func (e *APIError) Error() string {
	if e.Status != "" {
		return fmt.Sprintf("web request error: %d %s", e.StatusCode, e.Status)
	}
	return fmt.Sprintf("web request error: %d", e.StatusCode)
}

// Send a basic HTTP GET request.
func (c *Client) getRequest(ctx context.Context, url string) ([]byte, error) {
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		status := errorCodes[resp.StatusCode]
		return nil, &APIError{StatusCode: resp.StatusCode, Status: status}
	}

	return io.ReadAll(resp.Body)
}

// getJSON performs a GET request and decodes the JSON body into dest.
func (c *Client) getJSON(ctx context.Context, url string, dest any) error {
	data, err := c.getRequest(ctx, url)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

// validateSeasonYear reports whether Sleeper has data for year.
// Sleeper only has data from 2009 to the present.
func validateSeasonYear(year int) error {
	if year < 2009 || year > time.Now().Year() {
		return errors.New("invalid year - must be between 2009 and current")
	}
	return nil
}
