package sleeper

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetNflProjections(t *testing.T) {
	// Create mock projections data
	mockProjections := Projections{
		{
			Date:       "2023-09-10",
			Week:       1,
			Season:     "2023",
			SeasonType: "regular",
			Sport:      "nfl",
			PlayerID:   "player1",
			GameID:     "game1",
			Team:       "SF",
			Company:    "sleeper",
			Opponent:   "PIT",
			Category:   "projection",
			Stats: ProjectionStats{
				PassYd:  250.5,
				PassTd:  2.0,
				PassInt: 0.5,
				RushYd:  25.0,
				RushTd:  0.5,
				Rec:     5.0,
				RecYd:   50.0,
				RecTd:   0.5,
				PtsPpr:  25.5,
			},
		},
		{
			Date:       "2023-09-10",
			Week:       1,
			Season:     "2023",
			SeasonType: "regular",
			Sport:      "nfl",
			PlayerID:   "player2",
			GameID:     "game1",
			Team:       "PIT",
			Company:    "sleeper",
			Opponent:   "SF",
			Category:   "projection",
			Stats: ProjectionStats{
				RushYd: 100.0,
				RushTd: 1.0,
				Rec:    3.0,
				RecYd:  30.0,
				RecTd:  0.5,
				PtsPpr: 20.5,
			},
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockProjections)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedPath := "/projections/nfl/2023/1"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
		}
		if r.URL.Query().Get("season_type") != "regular" {
			t.Errorf("Expected season_type regular, got %s", r.URL.Query().Get("season_type"))
		}
		gotPositions := r.URL.Query()["position[]"]
		wantPositions := []string{"FLEX", "K", "QB", "RB", "TE", "WR", "DEF"}
		if len(gotPositions) != len(wantPositions) {
			t.Errorf("Expected positions %v, got %v", wantPositions, gotPositions)
		}
		for i, position := range wantPositions {
			if i >= len(gotPositions) || gotPositions[i] != position {
				t.Errorf("Expected positions %v, got %v", wantPositions, gotPositions)
				break
			}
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
	projections, err := client.GetNflProjections(context.Background(), 2023, 1, SeasonRegular)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify projections data
	if len(projections) != 2 {
		t.Errorf("Expected 2 projections, got %d", len(projections))
	}

	// Test first player's stats
	if projections[0].Stats.PassYd != 250.5 {
		t.Errorf("Expected PassYd 250.5, got %f", projections[0].Stats.PassYd)
	}
	if projections[0].Stats.PassTd != 2.0 {
		t.Errorf("Expected PassTd 2.0, got %f", projections[0].Stats.PassTd)
	}
	if projections[0].Stats.PtsPpr != 25.5 {
		t.Errorf("Expected PtsPpr 25.5, got %f", projections[0].Stats.PtsPpr)
	}

	// Test second player's stats
	if projections[1].Stats.RushYd != 100.0 {
		t.Errorf("Expected RushYd 100.0, got %f", projections[1].Stats.RushYd)
	}
	if projections[1].Stats.RushTd != 1.0 {
		t.Errorf("Expected RushTd 1.0, got %f", projections[1].Stats.RushTd)
	}
	if projections[1].Stats.PtsPpr != 20.5 {
		t.Errorf("Expected PtsPpr 20.5, got %f", projections[1].Stats.PtsPpr)
	}
}

func TestGetNflProjectionsError(t *testing.T) {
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
	_, err := client.GetNflProjections(context.Background(), 2023, 1, SeasonRegular)
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetNflProjectionsInvalidResponse(t *testing.T) {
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
	_, err := client.GetNflProjections(context.Background(), 2023, 1, SeasonRegular)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetNflProjectionsEmptyResponse(t *testing.T) {
	// Create test server that returns empty projections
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
	projections, err := client.GetNflProjections(context.Background(), 2023, 1, SeasonRegular)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify empty projections
	if len(projections) != 0 {
		t.Errorf("Expected empty projections, got %d projections", len(projections))
	}
}

func TestGetNflProjectionsPostseason(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/projections/nfl/2023/1" {
			t.Errorf("Expected path /projections/nfl/2023/1, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("season_type") != "post" {
			t.Errorf("Expected season_type post, got %s", r.URL.Query().Get("season_type"))
		}
		if len(r.URL.Query()["position[]"]) != 7 {
			t.Errorf("Expected 7 positions, got %v", r.URL.Query()["position[]"])
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("[]"))
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetNflProjections(context.Background(), 2023, 1, SeasonPost)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
}

func TestGetNflProjectionsInvalidSeason(t *testing.T) {
	client := NewClient()

	_, err := client.GetNflProjections(context.Background(), 2023, 1, SeasonType("pre"))
	if err == nil {
		t.Error("Expected error for invalid season type, got nil")
	}
}
