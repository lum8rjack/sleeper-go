# sleeper-go
Go library for the [Sleeper](https://sleeper.com/) fantasy sports free read-only API. According to their [documentation](https://docs.sleeper.com), stay under 1000 API calls per minute, otherwise, you risk being IP-blocked.

## Usage
Example code that gets the users for the specified league and outputs their display name and team name.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/lum8rjack/sleeper-go"
)

func main() {
    leagueID := "123456789012345678" // Fake league Id
	botClient := sleeper.NewClient()

	leagueUsers, err := botClient.GetLeagueUsers(context.Background(), leagueID)
	if err != nil {
		log.Fatal(err)
	}
	for _, user := range leagueUsers {
		fmt.Printf("%s (Team name: %s)\n", user.DisplayName, user.Metadata.TeamName)
	}
}

```

Sample output:
```bash
2KSports (Team name: Game of End Zones)
TOBOT (Team name: Saving Matt Ryan)
...
```

Every client call takes a `context.Context`. A non-200 response is returned as an `APIError`, which includes the HTTP status code. `ClientOptions.AvatarURL` overrides the avatar CDN base. Leave it empty to use `https://sleepercdn.com/avatars`.

## Custom Methods

I created a few custom methods that require correlating results from multiple API calls in order to receive the data.

### GetMatchups

This method gets the matchups for the specified week and returns each team and their wins and losses.
```go
type TeamMatchup struct {
	Teamname1   string
	Teamname2   string
	Team1Losses int
	Team2Losses int
	Team1Wins   int
	Team2Wins   int
}

func (c *Client) GetTeamMatchups(ctx context.Context, leagueID string, week int) ([]TeamMatchup, error)
```

### GetScoreboards

This method gets the scoreboard for each matchup for the specified week and returns each team and points.
```go
type Scoreboard struct {
	Teamname1 string  `json:"teamname_1"`
	Teamname2 string  `json:"teamname_2"`
	Points1   float32 `json:"points_1"`
	Points2   float32 `json:"points_2"`
}

func (c *Client) GetScoreboards(ctx context.Context, leagueID string, week int) ([]Scoreboard, error)
```

### Players

The players API is not intended to be called every time you need to look up players due to the large file size. It should not be called more than once per day.

With this in mind, I have created additional methods to save the players information to disk and read the saved file from disk. 

```go
// Get all players - use this sparingly
func (c *Client) GetAllPlayers(ctx context.Context, sport string) (Players, error)

// Get all players and save the details to a file
func (c *Client) SaveAllPlayers(ctx context.Context, sport string, file string) error

// Load players from a saved file
func LoadPlayers(file string) (Players, error)
```

## Sleeper API Implementation Status

The following table shows the implementation status of all known Sleeper API endpoints in this library. The table includes both officially documented endpoints from Sleeper's API documentation as well as several undocumented endpoints that were discovered during development. All endpoints, both documented and undocumented, have been fully implemented.

| Category       | Function                                                                 | Description                                                                 | Implemented |
|----------------|--------------------------------------------------------------------------|-----------------------------------------------------------------------------|-------------|
| User           | `GetUserByUsername(ctx context.Context, username string)`                                     | Get user details by username                                                | ✅          |
| User           | `GetUserByID(ctx context.Context, userID string)`                                             | Get user details by user ID                                                 | ✅          |
| Avatars        | `GetAvatar(ctx context.Context, avatarID string)`                                             | Get full-size avatar image                                                  | ✅          |
| Avatars        | `GetAvatarThumbnail(ctx context.Context, avatarID string)`                                    | Get thumbnail avatar image                                                  | ✅          |
| Leagues        | `GetAllLeaguesForUser(ctx context.Context, userID string, sport string, season int)`           | Get all leagues a user is in for a specific sport and season                | ✅          |
| Leagues        | `GetLeague(ctx context.Context, leagueID string)`                                             | Get details of a specific league                                            | ✅          |
| Leagues        | `GetRosters(ctx context.Context, leagueID string)`                                            | Get all rosters in a league                                                 | ✅          |
| Leagues        | `GetLeagueUsers(ctx context.Context, leagueID string)`                                        | Get all users in a league                                                   | ✅          |
| Leagues        | `GetMatchups(ctx context.Context, leagueID string, week int)`                                 | Get all matchups for a specific week in a league                            | ✅          |
| Leagues        | `GetPlayoffsWinnersBracket(ctx context.Context, leagueID string)`                             | Get the winners bracket for league playoffs                                 | ✅          |
| Leagues        | `GetPlayoffsLosersBracket(ctx context.Context, leagueID string)`                              | Get the losers bracket for league playoffs                                  | ✅          |
| Leagues        | `GetTransactions(ctx context.Context, leagueID string, round int)`                            | Get all transactions for a specific round in a league                       | ✅          |
| Leagues        | `GetTradedPicks(ctx context.Context, leagueID string)`                                        | Get all traded draft picks in a league                                      | ✅          |
| Leagues        | `GetSportState(ctx context.Context, sport string)`                                            | Get current state of a sport (season, week, etc.)                           | ✅          |
| Drafts         | `GetDraftsForUser(ctx context.Context, userID string, sport string, season int)`              | Get all drafts a user is in for a specific sport and season                 | ✅          |
| Drafts         | `GetDraftsForLeague(ctx context.Context, leagueID string)`                                    | Get all drafts in a league                                                  | ✅          |
| Drafts         | `GetDraft(ctx context.Context, draftID string)`                                               | Get details of a specific draft                                             | ✅          |
| Drafts         | `GetAllDraftPicks(ctx context.Context, draftID string)`                                       | Get all picks in a draft                                                    | ✅          |
| Drafts         | `GetDraftTradedPicks(ctx context.Context, draftID string)`                                    | Get all traded picks in a draft                                             | ✅          |
| Players        | `GetAllPlayers(ctx context.Context, sport string)`                                            | Get all players for a sport (large response, use sparingly)                 | ✅          |
| Players        | `GetTrendingPlayers(ctx context.Context, sport string, trendingType string, hours int, limit int)`    | Get trending players with optional lookback hours and limit                 | ✅          |
| Undocumented   | `GetNflProjections(ctx context.Context, year int, week int, seasonType SeasonType)`           | Get projections for every position in a regular season or postseason        | ✅          |
| Undocumented   | `GetNflPlayerSeasonStats(ctx context.Context, playerID string, year int, seasonType SeasonType)` | Get season stats for a specific NFL player                                  | ✅          |
| Undocumented   | `GetNflPlayer(ctx context.Context, playerID string)`                                          | Get detailed information for a specific NFL player                          | ✅          |
| Undocumented   | `GetNflPlayerResearch(ctx context.Context, year int, week int, seasonType SeasonType)`        | Get player research data (ownership, start rates) for a specific week       | ✅          |
| Undocumented   | `GetNflPlayerNews(ctx context.Context, playerID string, limit int)`                           | Get recent news for a specific NFL player                                   | ✅          |
| Undocumented   | `GetNflTeamDepthChart(ctx context.Context, team string)`                                      | Get depth chart for a specific NFL team                                     | ✅          |
| Undocumented   | `GetNflSchedule(ctx context.Context, year int, seasonType SeasonType)`                        | Get NFL schedule for a regular season or postseason                         | ✅          |
| Undocumented   | `GetNflScores(ctx context.Context, year int, seasonType SeasonType)`                          | Get NFL scores for a regular season or postseason                           | ✅          |

## License

MIT
