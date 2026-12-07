package sleeper

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetTeamMatchups(t *testing.T) {
	// Create mock data for getFantasyInfo
	mockUsers := []LeagueUser{
		{
			UserID:      "1",
			DisplayName: "User 1",
			Metadata: LeagueUserMetadata{
				TeamName: "Team 1",
			},
		},
		{
			UserID:      "2",
			DisplayName: "User 2",
			Metadata: LeagueUserMetadata{
				TeamName: "Team 2",
			},
		},
	}

	mockRosters := []Roster{
		{
			RosterID: 1,
			OwnerID:  "1",
			Settings: RosterSettings{
				Wins:   5,
				Losses: 2,
			},
		},
		{
			RosterID: 2,
			OwnerID:  "2",
			Settings: RosterSettings{
				Wins:   3,
				Losses: 4,
			},
		},
	}

	mockMatchups := []Matchup{
		{
			MatchupID: 1,
			RosterID:  1,
			Points:    100.5,
		},
		{
			MatchupID: 1,
			RosterID:  2,
			Points:    90.5,
		},
	}

	// Create test server for league endpoint
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/league/123":
			league := League{
				Sport: "nfl",
			}
			data, _ := json.Marshal(league)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/state/nfl":
			state := SportState{
				Week:        1,
				SeasonType:  "regular",
				DisplayWeek: 1,
			}
			data, _ := json.Marshal(state)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/league/123/users":
			data, _ := json.Marshal(mockUsers)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/league/123/rosters":
			data, _ := json.Marshal(mockRosters)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/league/123/matchups/1":
			data, _ := json.Marshal(mockMatchups)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test successful request
	matchups, err := client.GetTeamMatchups(context.Background(), "123", 1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(matchups) != 1 {
		t.Errorf("Expected 1 matchup, got %d", len(matchups))
	}
	if matchups[0].Teamname1 != "Team 1" {
		t.Errorf("Expected team 1 name 'Team 1', got '%s'", matchups[0].Teamname1)
	}
	if matchups[0].Teamname2 != "Team 2" {
		t.Errorf("Expected team 2 name 'Team 2', got '%s'", matchups[0].Teamname2)
	}
	if matchups[0].Team1Wins != 5 {
		t.Errorf("Expected team 1 wins 5, got %d", matchups[0].Team1Wins)
	}
	if matchups[0].Team2Wins != 3 {
		t.Errorf("Expected team 2 wins 3, got %d", matchups[0].Team2Wins)
	}
}

func TestGetScoreboards(t *testing.T) {
	// Create mock data for getFantasyInfo
	mockUsers := []LeagueUser{
		{
			UserID:      "1",
			DisplayName: "User 1",
			Metadata: LeagueUserMetadata{
				TeamName: "Team 1",
			},
		},
		{
			UserID:      "2",
			DisplayName: "User 2",
			Metadata: LeagueUserMetadata{
				TeamName: "Team 2",
			},
		},
	}

	mockRosters := []Roster{
		{
			RosterID: 1,
			OwnerID:  "1",
		},
		{
			RosterID: 2,
			OwnerID:  "2",
		},
	}

	mockMatchups := []Matchup{
		{
			MatchupID: 1,
			RosterID:  1,
			Points:    100.5,
		},
		{
			MatchupID: 1,
			RosterID:  2,
			Points:    90.5,
		},
	}

	// Create test server for league endpoint
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/league/123":
			league := League{
				Sport: "nfl",
			}
			data, _ := json.Marshal(league)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/state/nfl":
			state := SportState{
				Week:        1,
				SeasonType:  "regular",
				DisplayWeek: 1,
			}
			data, _ := json.Marshal(state)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/league/123/users":
			data, _ := json.Marshal(mockUsers)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/league/123/rosters":
			data, _ := json.Marshal(mockRosters)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/league/123/matchups/1":
			data, _ := json.Marshal(mockMatchups)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test successful request
	scoreboards, err := client.GetScoreboards(context.Background(), "123", 1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(scoreboards) != 1 {
		t.Errorf("Expected 1 scoreboard, got %d", len(scoreboards))
	}
	if scoreboards[0].Teamname1 != "Team 1" {
		t.Errorf("Expected team 1 name 'Team 1', got '%s'", scoreboards[0].Teamname1)
	}
	if scoreboards[0].Teamname2 != "Team 2" {
		t.Errorf("Expected team 2 name 'Team 2', got '%s'", scoreboards[0].Teamname2)
	}
	if scoreboards[0].Points1 != 100.5 {
		t.Errorf("Expected team 1 points 100.5, got %f", scoreboards[0].Points1)
	}
	if scoreboards[0].Points2 != 90.5 {
		t.Errorf("Expected team 2 points 90.5, got %f", scoreboards[0].Points2)
	}
}

func TestGetFantasyInfoError(t *testing.T) {
	// Create test server that returns 404 for league
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test league not found
	_, err := client.GetTeamMatchups(context.Background(), "nonexistent", 1)
	if err == nil {
		t.Error("Expected error for nonexistent league, got nil")
	}
}

func TestGetFantasyInfoInvalidResponse(t *testing.T) {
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
	_, err := client.GetTeamMatchups(context.Background(), "123", 1)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetFantasyInfoDefaultTeamName(t *testing.T) {
	// Create mock data with empty team name
	mockUsers := []LeagueUser{
		{
			UserID:      "1",
			DisplayName: "User 1",
			Metadata:    LeagueUserMetadata{},
		},
	}

	mockRosters := []Roster{
		{
			RosterID: 1,
			OwnerID:  "1",
		},
	}

	mockMatchups := []Matchup{
		{
			MatchupID: 1,
			RosterID:  1,
			Points:    100.5,
		},
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/league/123":
			league := League{
				Sport: "nfl",
			}
			data, _ := json.Marshal(league)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/state/nfl":
			state := SportState{
				Week:        1,
				SeasonType:  "regular",
				DisplayWeek: 1,
			}
			data, _ := json.Marshal(state)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/league/123/users":
			data, _ := json.Marshal(mockUsers)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/league/123/rosters":
			data, _ := json.Marshal(mockRosters)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		case "/v1/league/123/matchups/1":
			data, _ := json.Marshal(mockMatchups)
			w.WriteHeader(http.StatusOK)
			w.Write(data)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test default team name
	matchups, err := client.GetTeamMatchups(context.Background(), "123", 1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if matchups[0].Teamname1 != "Team User 1" {
		t.Errorf("Expected default team name 'Team User 1', got '%s'", matchups[0].Teamname1)
	}
}

func TestMatchupAndScoreboardOrder(t *testing.T) {
	users := []byte(`[
		{"user_id":"1","display_name":"Late","metadata":{"team_name":"Late A"}},
		{"user_id":"2","display_name":"Late Two","metadata":{"team_name":"Late B"}},
		{"user_id":"3","display_name":"Early","metadata":{"team_name":"Early A"}},
		{"user_id":"4","display_name":"Early Two","metadata":{"team_name":"Early B"}}
	]`)
	rosters := []byte(`[
		{"roster_id":1,"owner_id":"1","settings":{"wins":1,"losses":0}},
		{"roster_id":2,"owner_id":"2","settings":{"wins":0,"losses":1}},
		{"roster_id":3,"owner_id":"3","settings":{"wins":2,"losses":0}},
		{"roster_id":4,"owner_id":"4","settings":{"wins":0,"losses":2}}
	]`)
	games := []byte(`[
		{"matchup_id":2,"roster_id":1,"points":10},
		{"matchup_id":2,"roster_id":2,"points":20},
		{"matchup_id":1,"roster_id":3,"points":30},
		{"matchup_id":1,"roster_id":4,"points":40}
	]`)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/league/123/users":
			w.Write(users)
		case "/v1/league/123/rosters":
			w.Write(rosters)
		case "/v1/league/123/matchups/1":
			w.Write(games)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	matchups, err := client.GetTeamMatchups(context.Background(), "123", 1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(matchups) != 2 {
		t.Fatalf("Expected 2 matchups, got %d", len(matchups))
	}
	if matchups[0].Teamname1 != "Early A" || matchups[0].Teamname2 != "Early B" {
		t.Errorf("Expected first matchup Early A vs Early B, got %s vs %s", matchups[0].Teamname1, matchups[0].Teamname2)
	}
	if matchups[1].Teamname1 != "Late A" || matchups[1].Teamname2 != "Late B" {
		t.Errorf("Expected second matchup Late A vs Late B, got %s vs %s", matchups[1].Teamname1, matchups[1].Teamname2)
	}

	scoreboards, err := client.GetScoreboards(context.Background(), "123", 1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(scoreboards) != 2 {
		t.Fatalf("Expected 2 scoreboards, got %d", len(scoreboards))
	}
	if scoreboards[0].Teamname1 != "Early A" || scoreboards[0].Points1 != 30 {
		t.Errorf("Expected first scoreboard Early A with 30 points, got %s %.1f", scoreboards[0].Teamname1, scoreboards[0].Points1)
	}
	if scoreboards[1].Teamname1 != "Late A" || scoreboards[1].Points1 != 10 {
		t.Errorf("Expected second scoreboard Late A with 10 points, got %s %.1f", scoreboards[1].Teamname1, scoreboards[1].Points1)
	}
}
