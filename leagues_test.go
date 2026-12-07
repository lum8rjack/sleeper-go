package sleeper

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetAllLeagesForUser(t *testing.T) {
	// Create mock league data
	mockLeagues := []League{
		{
			LeagueID: "123",
			Name:     "Test League 1",
			Sport:    "nfl",
			Season:   "2023",
		},
		{
			LeagueID: "456",
			Name:     "Test League 2",
			Sport:    "nfl",
			Season:   "2023",
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockLeagues)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/user/123/leagues/nfl/2023" {
			t.Errorf("Expected path /v1/user/123/leagues/nfl/2023, got %s", r.URL.Path)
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
	leagues, err := client.GetAllLeaguesForUser(context.Background(), "123", "nfl", 2023)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(leagues) != 2 {
		t.Errorf("Expected 2 leagues, got %d", len(leagues))
	}
	if leagues[0].LeagueID != "123" {
		t.Errorf("Expected league ID '123', got '%s'", leagues[0].LeagueID)
	}
}

func TestGetLeague(t *testing.T) {
	// Create mock league data
	mockLeague := League{
		LeagueID: "123",
		Name:     "Test League",
		Sport:    "nfl",
		Season:   "2023",
		Settings: struct {
			BenchLock                int `json:"bench_lock"`
			CapacityOverride         int `json:"capacity_override"`
			CommissionerDirectInvite int `json:"commissioner_direct_invite"`
			DailyWaivers             int `json:"daily_waivers"`
			DailyWaiversHour         int `json:"daily_waivers_hour"`
			DisableAdds              int `json:"disable_adds"`
			DraftRounds              int `json:"draft_rounds"`
			LeagueAverageMatch       int `json:"league_average_match"`
			Leg                      int `json:"leg"`
			MaxKeepers               int `json:"max_keepers"`
			NumTeams                 int `json:"num_teams"`
			OffseasonAdds            int `json:"offseason_adds"`
			PickTrading              int `json:"pick_trading"`
			PlayoffRoundType         int `json:"playoff_round_type"`
			PlayoffSeedType          int `json:"playoff_seed_type"`
			PlayoffTeams             int `json:"playoff_teams"`
			PlayoffType              int `json:"playoff_type"`
			PlayoffWeekStart         int `json:"playoff_week_start"`
			ReserveAllowCov          int `json:"reserve_allow_cov"`
			ReserveAllowDnr          int `json:"reserve_allow_dnr"`
			ReserveAllowDoubtful     int `json:"reserve_allow_doubtful"`
			ReserveAllowNa           int `json:"reserve_allow_na"`
			ReserveAllowOut          int `json:"reserve_allow_out"`
			ReserveAllowSus          int `json:"reserve_allow_sus"`
			ReserveSlots             int `json:"reserve_slots"`
			TaxiAllowVets            int `json:"taxi_allow_vets"`
			TaxiDeadline             int `json:"taxi_deadline"`
			TaxiSlots                int `json:"taxi_slots"`
			TaxiYears                int `json:"taxi_years"`
			TradeDeadline            int `json:"trade_deadline"`
			TradeReviewDays          int `json:"trade_review_days"`
			Type                     int `json:"type"`
			WaiverBidMin             int `json:"waiver_bid_min"`
			WaiverBudget             int `json:"waiver_budget"`
			WaiverClearDays          int `json:"waiver_clear_days"`
			WaiverDayOfWeek          int `json:"waiver_day_of_week"`
			WaiverType               int `json:"waiver_type"`
		}{
			NumTeams: 10,
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockLeague)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/league/123" {
			t.Errorf("Expected path /v1/league/123, got %s", r.URL.Path)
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
	league, err := client.GetLeague(context.Background(), "123")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if league.LeagueID != "123" {
		t.Errorf("Expected league ID '123', got '%s'", league.LeagueID)
	}
	if league.Settings.NumTeams != 10 {
		t.Errorf("Expected 10 teams, got %d", league.Settings.NumTeams)
	}
}

func TestGetRosters(t *testing.T) {
	// Create mock roster data
	mockRosters := []Roster{
		{
			RosterID: 1,
			OwnerID:  "123",
			Players:  []string{"player1", "player2"},
			Settings: struct {
				Fpts             int `json:"fpts"`
				Losses           int `json:"losses"`
				Ties             int `json:"ties"`
				TotalMoves       int `json:"total_moves"`
				WaiverBudgetUsed int `json:"waiver_budget_used"`
				WaiverPosition   int `json:"waiver_position"`
				Wins             int `json:"wins"`
			}{
				Wins:   5,
				Losses: 2,
			},
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockRosters)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/league/123/rosters" {
			t.Errorf("Expected path /v1/league/123/rosters, got %s", r.URL.Path)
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
	rosters, err := client.GetRosters(context.Background(), "123")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(rosters) != 1 {
		t.Errorf("Expected 1 roster, got %d", len(rosters))
	}
	if rosters[0].RosterID != 1 {
		t.Errorf("Expected roster ID 1, got %d", rosters[0].RosterID)
	}
}

func TestGetLeagueUsers(t *testing.T) {
	// Create mock league users data
	mockUsers := []LeagueUser{
		{
			UserID:      "123",
			DisplayName: "Test User",
			Avatar:      "https://example.com/avatar.jpg",
			IsBot:       false,
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockUsers)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/league/123/users" {
			t.Errorf("Expected path /v1/league/123/users, got %s", r.URL.Path)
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
	users, err := client.GetLeagueUsers(context.Background(), "123")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(users) != 1 {
		t.Errorf("Expected 1 user, got %d", len(users))
	}
	if users[0].UserID != "123" {
		t.Errorf("Expected user ID '123', got '%s'", users[0].UserID)
	}
}

func TestGetMatchups(t *testing.T) {
	// Create mock matchup data
	mockMatchups := []Matchup{
		{
			MatchupID: 1,
			RosterID:  1,
			Points:    100.5,
			Starters:  []string{"player1", "player2"},
		},
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockMatchups)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/league/123/matchups/1" {
			t.Errorf("Expected path /v1/league/123/matchups/1, got %s", r.URL.Path)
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
	matchups, err := client.GetMatchups(context.Background(), "123", 1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(matchups) != 1 {
		t.Errorf("Expected 1 matchup, got %d", len(matchups))
	}
	if matchups[0].MatchupID != 1 {
		t.Errorf("Expected matchup ID 1, got %d", matchups[0].MatchupID)
	}
}

func TestGetSportState(t *testing.T) {
	// Create mock sport state data
	mockState := SportState{
		DisplayWeek: 1,
		Season:      "2023",
		SeasonType:  "regular",
		Week:        1,
	}

	// Convert mock data to JSON
	mockData, err := json.Marshal(mockState)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	// Create test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/state/nfl" {
			t.Errorf("Expected path /v1/state/nfl, got %s", r.URL.Path)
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
	state, err := client.GetSportState(context.Background(), "nfl")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if state.DisplayWeek != 1 {
		t.Errorf("Expected display week 1, got %d", state.DisplayWeek)
	}
	if state.Season != "2023" {
		t.Errorf("Expected season '2023', got '%s'", state.Season)
	}
}

func TestGetLeagueError(t *testing.T) {
	// Create test server that returns 404
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	// Create client with test server URL
	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	// Test league not found
	_, err := client.GetLeague(context.Background(), "nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent league, got nil")
	}
}

func TestGetLeagueInvalidResponse(t *testing.T) {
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
	_, err := client.GetLeague(context.Background(), "123")
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetPlayoffsWinnersBracket(t *testing.T) {
	mockRounds := []PlayoffRound{
		{
			L:  1,
			M:  1,
			R:  1,
			T1: 3,
			T2: 6,
			W:  3,
		},
	}

	mockData, err := json.Marshal(mockRounds)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/league/123/winners_bracket" {
			t.Errorf("Expected path /v1/league/123/winners_bracket, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(mockData)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	rounds, err := client.GetPlayoffsWinnersBracket(context.Background(), "123")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(rounds) != 1 {
		t.Fatalf("Expected 1 round, got %d", len(rounds))
	}
	if rounds[0].W != 3 {
		t.Errorf("Expected winner 3, got %d", rounds[0].W)
	}
	if rounds[0].T2 != 6 {
		t.Errorf("Expected t2 6, got %d", rounds[0].T2)
	}
}

func TestGetPlayoffsLosersBracket(t *testing.T) {
	mockRounds := []PlayoffRound{
		{
			L:  1,
			M:  1,
			R:  1,
			T1: 4,
			T2: 5,
			W:  5,
		},
	}

	mockData, err := json.Marshal(mockRounds)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/league/123/losers_bracket" {
			t.Errorf("Expected path /v1/league/123/losers_bracket, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(mockData)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	rounds, err := client.GetPlayoffsLosersBracket(context.Background(), "123")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(rounds) != 1 {
		t.Fatalf("Expected 1 round, got %d", len(rounds))
	}
	if rounds[0].W != 5 {
		t.Errorf("Expected winner 5, got %d", rounds[0].W)
	}
}

func TestGetTransactions(t *testing.T) {
	mockTransactions := []Transaction{
		{
			Adds:          map[string]int{"3163": 1},
			Created:       1700000000000,
			Status:        "complete",
			TransactionID: "tx1",
			Type:          "trade",
		},
	}

	mockData, err := json.Marshal(mockTransactions)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/league/123/transactions/1" {
			t.Errorf("Expected path /v1/league/123/transactions/1, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(mockData)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	transactions, err := client.GetTransactions(context.Background(), "123", 1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(transactions) != 1 {
		t.Fatalf("Expected 1 transaction, got %d", len(transactions))
	}
	if transactions[0].TransactionID != "tx1" {
		t.Errorf("Expected transaction ID tx1, got %s", transactions[0].TransactionID)
	}
	if transactions[0].Type != "trade" {
		t.Errorf("Expected type trade, got %s", transactions[0].Type)
	}
	if transactions[0].Adds["3163"] != 1 {
		t.Errorf("Expected add for player 3163 to roster 1, got %d", transactions[0].Adds["3163"])
	}
}

func TestGetLeagueTradedPicks(t *testing.T) {
	mockPicks := []TradedPick{
		{
			OwnerID:         1,
			PreviousOwnerID: 2,
			Round:           1,
			RosterID:        1,
			Season:          "2024",
		},
	}

	mockData, err := json.Marshal(mockPicks)
	if err != nil {
		t.Fatalf("Failed to marshal mock data: %v", err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/league/123/traded_picks" {
			t.Errorf("Expected path /v1/league/123/traded_picks, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write(mockData)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	picks, err := client.GetLeagueTradedPicks(context.Background(), "123")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(picks) != 1 {
		t.Fatalf("Expected 1 traded pick, got %d", len(picks))
	}
	if picks[0].Season != "2024" {
		t.Errorf("Expected season 2024, got %s", picks[0].Season)
	}
	if picks[0].PreviousOwnerID != 2 {
		t.Errorf("Expected previous owner 2, got %d", picks[0].PreviousOwnerID)
	}
}

func TestGetPlayoffsWinnersBracketError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetPlayoffsWinnersBracket(context.Background(), "123")
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetPlayoffsLosersBracketError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetPlayoffsLosersBracket(context.Background(), "123")
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetTransactionsError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetTransactions(context.Background(), "123", 1)
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetLeagueTradedPicksError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetLeagueTradedPicks(context.Background(), "123")
	if err == nil {
		t.Error("Expected error for 404 response, got nil")
	}
}

func TestGetPlayoffsWinnersBracketInvalidResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("invalid json"))
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetPlayoffsWinnersBracket(context.Background(), "123")
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetPlayoffsLosersBracketInvalidResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("invalid json"))
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetPlayoffsLosersBracket(context.Background(), "123")
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetTransactionsInvalidResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("invalid json"))
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetTransactions(context.Background(), "123", 1)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestGetLeagueTradedPicksInvalidResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("invalid json"))
	}))
	defer ts.Close()

	client := NewClientWithOptions(ClientOptions{
		BaseURL: ts.URL,
	})

	_, err := client.GetLeagueTradedPicks(context.Background(), "123")
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}
