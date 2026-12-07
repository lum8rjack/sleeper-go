package sleeper

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetNflPlayer(t *testing.T) {
	// Create mock player data
	mockPlayer := Player{
		PlayerID:  "123",
		FirstName: "John",
		LastName:  "Doe",
		Position:  "QB",
		Team:      "SF",
		Status:    "ACT",
		Height:    "6'2\"",
		Weight:    "220",
		BirthDate: "1990-01-01",
		College:   "Stanford",
		Number:    12,
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockPlayer)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedPath := "/players/nfl/123"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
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
	player, err := client.GetNflPlayer(context.Background(), "123")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify player data
	if player.PlayerID != "123" {
		t.Errorf("Expected PlayerID '123', got '%s'", player.PlayerID)
	}
	if player.FirstName != "John" {
		t.Errorf("Expected FirstName 'John', got '%s'", player.FirstName)
	}
	if player.Position != "QB" {
		t.Errorf("Expected Position 'QB', got '%s'", player.Position)
	}
}

func TestGetNflPlayerResearch(t *testing.T) {
	// Create mock research data
	mockResearch := map[string]PlayerResearch{
		"123": {
			Owned:   0.85,
			Started: 0.75,
		},
		"456": {
			Owned:   0.65,
			Started: 0.55,
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockResearch)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedPath := "/players/nfl/research/regular/2023/1"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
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
	research, err := client.GetNflPlayerResearch(context.Background(), 2023, 1, SeasonRegular)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify research data
	if len(research) != 2 {
		t.Errorf("Expected 2 players, got %d", len(research))
	}
	if research["123"].Owned != 0.85 {
		t.Errorf("Expected Owned 0.85, got %f", research["123"].Owned)
	}
	if research["123"].Started != 0.75 {
		t.Errorf("Expected Started 0.75, got %f", research["123"].Started)
	}
}

func TestGetNflPlayerSeasonStats(t *testing.T) {
	// Create mock stats data
	mockStats := PlayerStats{
		Date:       "2023-09-10",
		Week:       1,
		Season:     "2023",
		SeasonType: "regular",
		Sport:      "nfl",
		PlayerID:   "123",
		GameID:     "game1",
		Team:       "SF",
		Company:    "sleeper",
		Opponent:   "PIT",
		Stats: PlayerStatLine{
			PassYd:  4000.0,
			PassTd:  30.0,
			PassInt: 10.0,
			RushYd:  200.0,
			RushTd:  2.0,
			PtsPpr:  350.0,
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockStats)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedPath := "/stats/nfl/player/123"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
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
	stats, err := client.GetNflPlayerSeasonStats(context.Background(), "123", 2023, SeasonRegular)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify stats data
	if stats.Stats.PassYd != 4000.0 {
		t.Errorf("Expected PassYd 4000.0, got %f", stats.Stats.PassYd)
	}
	if stats.Stats.PassTd != 30.0 {
		t.Errorf("Expected PassTd 30.0, got %f", stats.Stats.PassTd)
	}
	if stats.Stats.PtsPpr != 350.0 {
		t.Errorf("Expected PtsPpr 350.0, got %f", stats.Stats.PtsPpr)
	}
}

func TestGetNflPlayerError(t *testing.T) {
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
	_, err := client.GetNflPlayer(context.Background(), "123")
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetNflPlayerResearchError(t *testing.T) {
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
	_, err := client.GetNflPlayerResearch(context.Background(), 2023, 1, SeasonRegular)
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetNflPlayerSeasonStatsError(t *testing.T) {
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
	_, err := client.GetNflPlayerSeasonStats(context.Background(), "123", 2023, SeasonRegular)
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetNflPlayerInvalidResponse(t *testing.T) {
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
	_, err := client.GetNflPlayer(context.Background(), "123")
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetNflPlayerResearchInvalidResponse(t *testing.T) {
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
	_, err := client.GetNflPlayerResearch(context.Background(), 2023, 1, SeasonRegular)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetNflPlayerSeasonStatsInvalidResponse(t *testing.T) {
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
	_, err := client.GetNflPlayerSeasonStats(context.Background(), "123", 2023, SeasonRegular)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetNflPlayerNews(t *testing.T) {
	// First item omits analysis; second omits url.
	mockData := []byte(`[
		{
			"metadata": {
				"description": "Completed 25 of 36 passes.",
				"title": "Goff tops 300 yards",
				"topic_id": "1431871268998615040",
				"url": "https://www.fantasypros.com/nfl/news/622800"
			},
			"source": "fantasy_pros",
			"sport": "nfl",
			"player_id": "3163",
			"published": 1795747222718,
			"source_key": "622800"
		},
		{
			"metadata": {
				"analysis": "Stable quarterback option.",
				"description": "Goff completed 25 of 36 passes.",
				"title": "Goff tops 300 yards in Week 12 loss",
				"topic_id": "1431818407799422976"
			},
			"source": "rotowire",
			"sport": "nfl",
			"player_id": "3163",
			"published": 1795734530000,
			"source_key": "650002"
		}
	]`)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedPath := "/players/nfl/3163/news"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
		}
		if r.URL.Query().Get("limit") != "6" {
			t.Errorf("Expected limit 6, got %s", r.URL.Query().Get("limit"))
		}
		w.WriteHeader(http.StatusOK)
		w.Write(mockData)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	news, err := client.GetNflPlayerNews(context.Background(), "3163", 6)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(news) != 2 {
		t.Fatalf("Expected 2 news items, got %d", len(news))
	}

	if news[0].Metadata.Title != "Goff tops 300 yards" {
		t.Errorf("Expected title %q, got %q", "Goff tops 300 yards", news[0].Metadata.Title)
	}
	if news[0].Metadata.Analysis != "" {
		t.Errorf("Expected empty analysis, got %q", news[0].Metadata.Analysis)
	}
	if news[0].Metadata.URL != "https://www.fantasypros.com/nfl/news/622800" {
		t.Errorf("Expected url, got %q", news[0].Metadata.URL)
	}
	if news[0].Source != "fantasy_pros" {
		t.Errorf("Expected source fantasy_pros, got %s", news[0].Source)
	}
	if news[0].PlayerID != "3163" {
		t.Errorf("Expected player_id 3163, got %s", news[0].PlayerID)
	}
	if news[0].Published != 1795747222718 {
		t.Errorf("Expected published 1795747222718, got %d", news[0].Published)
	}
	if news[0].SourceKey != "622800" {
		t.Errorf("Expected source_key 622800, got %s", news[0].SourceKey)
	}

	if news[1].Metadata.Analysis != "Stable quarterback option." {
		t.Errorf("Expected analysis, got %q", news[1].Metadata.Analysis)
	}
	if news[1].Metadata.URL != "" {
		t.Errorf("Expected empty url, got %q", news[1].Metadata.URL)
	}
	if news[1].Source != "rotowire" {
		t.Errorf("Expected source rotowire, got %s", news[1].Source)
	}
}

func TestGetNflPlayerNewsError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetNflPlayerNews(context.Background(), "3163", 6)
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetNflPlayerNewsInvalidResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("invalid json"))
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetNflPlayerNews(context.Background(), "3163", 6)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}
