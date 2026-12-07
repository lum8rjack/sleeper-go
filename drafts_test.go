package sleeper

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetDraftsForUser(t *testing.T) {
	// Create mock draft data
	mockDrafts := []Draft{
		{
			DraftID:  "123",
			LeagueID: "456",
			Sport:    "nfl",
			Season:   "2023",
			Status:   "complete",
			Settings: DraftSettings{
				Rounds: 15,
				Teams:  12,
			},
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockDrafts)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/user/123/drafts/nfl/2023" {
			t.Errorf("Expected path /v1/user/123/drafts/nfl/2023, got %s", r.URL.Path)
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
	drafts, err := client.GetDraftsForUser(context.Background(), "123", "nfl", 2023)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(drafts) != 1 {
		t.Errorf("Expected 1 draft, got %d", len(drafts))
	}
	if drafts[0].DraftID != "123" {
		t.Errorf("Expected draft ID '123', got '%s'", drafts[0].DraftID)
	}
	if drafts[0].Settings.Rounds != 15 {
		t.Errorf("Expected 15 rounds, got %d", drafts[0].Settings.Rounds)
	}
}

func TestGetDraftsForLeague(t *testing.T) {
	// Create mock draft data
	mockDrafts := []Draft{
		{
			DraftID:  "123",
			LeagueID: "456",
			Sport:    "nfl",
			Season:   "2023",
			Status:   "complete",
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockDrafts)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/league/456/drafts" {
			t.Errorf("Expected path /v1/league/456/drafts, got %s", r.URL.Path)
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
	drafts, err := client.GetDraftsForLeague(context.Background(), "456")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(drafts) != 1 {
		t.Errorf("Expected 1 draft, got %d", len(drafts))
	}
	if drafts[0].LeagueID != "456" {
		t.Errorf("Expected league ID '456', got '%s'", drafts[0].LeagueID)
	}
}

func TestGetDraft(t *testing.T) {
	// Create mock draft data
	mockDraft := Draft{
		DraftID:  "123",
		LeagueID: "456",
		Sport:    "nfl",
		Season:   "2023",
		Status:   "complete",
		Metadata: DraftMetadata{
			Name: "Test Draft",
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockDraft)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/draft/123" {
			t.Errorf("Expected path /v1/draft/123, got %s", r.URL.Path)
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
	draft, err := client.GetDraft(context.Background(), "123")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if draft.DraftID != "123" {
		t.Errorf("Expected draft ID '123', got '%s'", draft.DraftID)
	}
	if draft.Metadata.Name != "Test Draft" {
		t.Errorf("Expected draft name 'Test Draft', got '%s'", draft.Metadata.Name)
	}
}

func TestGetAllDraftPicks(t *testing.T) {
	// Create mock draft picks data
	mockPicks := []DraftPlayer{
		{
			Round:    1,
			RosterID: 1,
			PlayerID: "player1",
			PickNo:   1,
			Metadata: DraftPlayerMetadata{
				Position: "QB",
				Team:     "SF",
			},
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockPicks)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/draft/123/picks" {
			t.Errorf("Expected path /v1/draft/123/picks, got %s", r.URL.Path)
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
	picks, err := client.GetAllDraftPicks(context.Background(), "123")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(picks) != 1 {
		t.Errorf("Expected 1 pick, got %d", len(picks))
	}
	if picks[0].Round != 1 {
		t.Errorf("Expected round 1, got %d", picks[0].Round)
	}
	if picks[0].Metadata.Position != "QB" {
		t.Errorf("Expected position 'QB', got '%s'", picks[0].Metadata.Position)
	}
}

func TestGetDraftTradedPicks(t *testing.T) {
	// Create mock traded picks data
	mockTradedPicks := []TradedPick{
		{
			OwnerID:         1,
			PreviousOwnerID: 2,
			Round:           1,
			RosterID:        1,
			Season:          "2023",
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockTradedPicks)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/draft/123/traded_picks" {
			t.Errorf("Expected path /v1/draft/123/traded_picks, got %s", r.URL.Path)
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
	picks, err := client.GetDraftTradedPicks(context.Background(), "123")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(picks) != 1 {
		t.Errorf("Expected 1 traded pick, got %d", len(picks))
	}
	if picks[0].Round != 1 {
		t.Errorf("Expected round 1, got %d", picks[0].Round)
	}
	if picks[0].PreviousOwnerID != 2 {
		t.Errorf("Expected previous owner ID 2, got %d", picks[0].PreviousOwnerID)
	}
}

func TestGetDraftError(t *testing.T) {
	// Create test server that returns 404
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test draft not found
	_, err := client.GetDraft(context.Background(), "nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent draft, got nil")
	}
}

func TestGetDraftInvalidResponse(t *testing.T) {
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
	_, err := client.GetDraft(context.Background(), "123")
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}
