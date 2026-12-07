package sleeper

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGetNflScheduleRegularSeason(t *testing.T) {
	// Create mock schedule data
	mockSchedule := NflSchedule{
		{
			Status: "scheduled",
			Date:   "2023-09-10",
			Home:   "SF",
			Week:   1,
			GameID: "game1",
			Away:   "PIT",
		},
		{
			Status: "scheduled",
			Date:   "2023-09-11",
			Home:   "NYJ",
			Week:   1,
			GameID: "game2",
			Away:   "BUF",
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockSchedule)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/schedule/nfl/regular/2023" {
			t.Errorf("Expected path /schedule/nfl/regular/2023, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(mockData)
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test successful request
	schedule, err := client.GetNflSchedule(context.Background(), 2023, SeasonRegular)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify schedule data
	if len(schedule) != 2 {
		t.Errorf("Expected 2 games, got %d", len(schedule))
	}
	if schedule[0].Home != "SF" {
		t.Errorf("Expected home team 'SF', got '%s'", schedule[0].Home)
	}
	if schedule[0].Away != "PIT" {
		t.Errorf("Expected away team 'PIT', got '%s'", schedule[0].Away)
	}
	if schedule[0].Week != 1 {
		t.Errorf("Expected week 1, got %d", schedule[0].Week)
	}
}

func TestGetNflSchedulePostseason(t *testing.T) {
	// Create mock schedule data
	mockSchedule := NflSchedule{
		{
			Status: "scheduled",
			Date:   "2023-01-14",
			Home:   "KC",
			Week:   1,
			GameID: "game1",
			Away:   "MIA",
		},
		{
			Status: "scheduled",
			Date:   "2023-01-15",
			Home:   "BUF",
			Week:   1,
			GameID: "game2",
			Away:   "PIT",
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockSchedule)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/schedule/nfl/post/2023" {
			t.Errorf("Expected path /schedule/nfl/post/2023, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(mockData)
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test successful request
	schedule, err := client.GetNflSchedule(context.Background(), 2023, SeasonPost)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify schedule data
	if len(schedule) != 2 {
		t.Errorf("Expected 2 games, got %d", len(schedule))
	}
	if schedule[0].Home != "KC" {
		t.Errorf("Expected home team 'KC', got '%s'", schedule[0].Home)
	}
	if schedule[0].Away != "MIA" {
		t.Errorf("Expected away team 'MIA', got '%s'", schedule[0].Away)
	}
}

func TestGetNflScheduleInvalidYear(t *testing.T) {
	// Create client
	client := NewClient()

	// Test year before 2009
	_, err := client.GetNflSchedule(context.Background(), 2008, SeasonRegular)
	if err == nil {
		t.Error("Expected error for year before 2009, got nil")
	}

	// Test year in future
	futureYear := time.Now().Year() + 1
	_, err = client.GetNflSchedule(context.Background(), futureYear, SeasonRegular)
	if err == nil {
		t.Error("Expected error for future year, got nil")
	}
}

func TestGetNflScheduleInvalidSeason(t *testing.T) {
	client := NewClient()

	_, err := client.GetNflSchedule(context.Background(), 2023, SeasonType("pre"))
	if err == nil {
		t.Error("Expected error for invalid season type, got nil")
	}
}

func TestGetNflScheduleError(t *testing.T) {
	// Create test server that returns 404
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test error response
	_, err := client.GetNflSchedule(context.Background(), 2023, SeasonRegular)
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetNflScheduleInvalidResponse(t *testing.T) {
	// Create test server that returns invalid JSON
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("invalid json"))
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test invalid JSON response
	_, err := client.GetNflSchedule(context.Background(), 2023, SeasonRegular)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetNflScheduleEmptyResponse(t *testing.T) {
	// Create test server that returns empty schedule
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("[]"))
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test empty response
	schedule, err := client.GetNflSchedule(context.Background(), 2023, SeasonRegular)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify empty schedule
	if len(schedule) != 0 {
		t.Errorf("Expected empty schedule, got %d games", len(schedule))
	}
}

func TestGetNflScoresRegularSeason(t *testing.T) {
	mockData := []byte(`[
		{
			"status": "complete",
			"date": "2023-09-10",
			"metadata": {
				"away_team": "CHI",
				"home_team": "CAR",
				"away_score": 59,
				"home_score": 37,
				"away_score_quarter1": 14,
				"home_score_quarter4": 6,
				"quarter": "F",
				"quarter_num": 4,
				"status": "closed",
				"week": 1,
				"season": 2023,
				"season_type": 1,
				"spread": {"CAR": 14.5, "CHI": -14, "updated_at": 1789330560217},
				"pickem_spread": {"CAR": 2.5, "CHI": -2.5, "is_locked": true, "updated_at": 1788851727134},
				"stadium_details": {"name": "Bank of America Stadium", "city": "Charlotte", "state": null, "zip": null}
			},
			"start_time": 1789318800000,
			"week": 1,
			"season": "2023",
			"season_type": "regular",
			"sport": "nfl",
			"game_id": "202310105",
			"provider_week": null,
			"schedule_hash": null,
			"reactions": {"fire": 12},
			"total_views": 100
		}
	]`)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/scores/nfl/regular/2023" {
			t.Errorf("Expected path /scores/nfl/regular/2023, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(mockData)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	scores, err := client.GetNflScores(context.Background(), 2023, SeasonRegular)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(scores) != 1 {
		t.Fatalf("Expected 1 game, got %d", len(scores))
	}

	game := scores[0]
	if game.GameID != "202310105" {
		t.Errorf("Expected game ID 202310105, got %s", game.GameID)
	}
	if game.Metadata.AwayTeam != "CHI" || game.Metadata.HomeTeam != "CAR" {
		t.Errorf("Expected CHI at CAR, got %s at %s", game.Metadata.AwayTeam, game.Metadata.HomeTeam)
	}
	if game.Metadata.AwayScore != 59 || game.Metadata.HomeScore != 37 {
		t.Errorf("Expected score 59-37, got %d-%d", game.Metadata.AwayScore, game.Metadata.HomeScore)
	}
	if game.Metadata.Spread.Teams["CHI"] != -14 {
		t.Errorf("Expected CHI spread -14, got %v", game.Metadata.Spread.Teams["CHI"])
	}
	if !game.Metadata.PickemSpread.IsLocked {
		t.Error("Expected pickem spread to be locked")
	}
	if game.Metadata.PickemSpread.Teams["CAR"] != 2.5 {
		t.Errorf("Expected CAR pickem spread 2.5, got %v", game.Metadata.PickemSpread.Teams["CAR"])
	}
	if game.Metadata.StadiumDetails.State != nil {
		t.Errorf("Expected null stadium state, got %v", *game.Metadata.StadiumDetails.State)
	}
	if game.ProviderWeek != nil {
		t.Errorf("Expected null provider week, got %v", game.ProviderWeek)
	}
	if game.Reactions["fire"] != 12 {
		t.Errorf("Expected 12 fire reactions, got %d", game.Reactions["fire"])
	}
}

func TestGetNflScoresPostseason(t *testing.T) {
	mockData := []byte(`[{"status":"complete","date":"2023-01-14","metadata":{"away_team":"MIA","home_team":"KC","away_score":7,"home_score":26,"quarter_num":""},"week":1,"season":"2023","season_type":"post","sport":"nfl","game_id":"post1","provider_week":null,"schedule_hash":null}]`)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/scores/nfl/post/2023" {
			t.Errorf("Expected path /scores/nfl/post/2023, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(mockData)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	scores, err := client.GetNflScores(context.Background(), 2023, SeasonPost)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(scores) != 1 {
		t.Fatalf("Expected 1 game, got %d", len(scores))
	}
	if scores[0].Metadata.HomeTeam != "KC" {
		t.Errorf("Expected home team KC, got %s", scores[0].Metadata.HomeTeam)
	}
	if scores[0].Metadata.QuarterNum != "" {
		t.Errorf("Expected empty quarter_num, got %v", scores[0].Metadata.QuarterNum)
	}
}

func TestGetNflScoresInvalidYear(t *testing.T) {
	client := NewClient()

	_, err := client.GetNflScores(context.Background(), 2008, SeasonRegular)
	if err == nil {
		t.Error("Expected error for year before 2009, got nil")
	}

	_, err = client.GetNflScores(context.Background(), time.Now().Year()+1, SeasonRegular)
	if err == nil {
		t.Error("Expected error for future year, got nil")
	}
}

func TestGetNflScoresError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetNflScores(context.Background(), 2023, SeasonRegular)
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetNflScoresInvalidResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("invalid json"))
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetNflScores(context.Background(), 2023, SeasonRegular)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetNflScoresEmptyResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("[]"))
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	scores, err := client.GetNflScores(context.Background(), 2023, SeasonRegular)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if len(scores) != 0 {
		t.Errorf("Expected empty scores, got %d games", len(scores))
	}
}
