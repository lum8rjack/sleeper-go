package sleeper

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type NflSchedule []struct {
	Status string `json:"status"`
	Date   string `json:"date"`
	Home   string `json:"home"`
	Week   int    `json:"week"`
	GameID string `json:"game_id"`
	Away   string `json:"away"`
}

// Get NFL schedule.
// `GET https://api.sleeper.app/schedule/nfl/<regular or post>/<year>`
func (c *Client) GetNflSchedule(ctx context.Context, year int, seasonType SeasonType) (NflSchedule, error) {
	schedule := NflSchedule{}
	if err := seasonType.validate(); err != nil {
		return schedule, err
	}

	// Sleeper only has data from 2009 to present
	if year < 2009 || year > time.Now().Year() {
		return schedule, errors.New("invalid year - must be between 2009 and current")
	}

	url := fmt.Sprintf("%s/schedule/nfl/%s/%d", c.sleeperURL, seasonType, year)

	data, err := c.getRequest(ctx, url)
	if err != nil {
		return schedule, err
	}

	err = json.Unmarshal(data, &schedule)

	return schedule, err
}

// ScoreMarket is a spread, moneyline, or pick'em line.
// Team abbreviations are the map keys. IsLocked is only set on pick'em spreads.
type ScoreMarket struct {
	UpdatedAt int64              `json:"updated_at"`
	IsLocked  bool               `json:"is_locked"`
	Teams     map[string]float64 `json:"-"`
}

func (m *ScoreMarket) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	m.Teams = make(map[string]float64, len(raw))
	for key, value := range raw {
		switch key {
		case "updated_at":
			if err := json.Unmarshal(value, &m.UpdatedAt); err != nil {
				return err
			}
		case "is_locked":
			if err := json.Unmarshal(value, &m.IsLocked); err != nil {
				return err
			}
		default:
			var line float64
			if err := json.Unmarshal(value, &line); err != nil {
				return err
			}
			m.Teams[key] = line
		}
	}

	return nil
}

type ScorePickStats struct {
	PickCount  int `json:"pick_count"`
	TotalCount int `json:"total_count"`
}

type ScoreStadium struct {
	Capacity       int     `json:"capacity"`
	City           string  `json:"city"`
	Country        string  `json:"country"`
	Name           string  `json:"name"`
	PlayingSurface string  `json:"playing_surface"`
	State          *string `json:"state"`
	Type           string  `json:"type"`
	Zip            *string `json:"zip"`
}

type NflScoreMetadata struct {
	AwayRecord           string         `json:"away_record"`
	AwayScore            int            `json:"away_score"`
	AwayScoreOvertime    int            `json:"away_score_overtime"`
	AwayScoreQuarter1    int            `json:"away_score_quarter1"`
	AwayScoreQuarter2    int            `json:"away_score_quarter2"`
	AwayScoreQuarter3    int            `json:"away_score_quarter3"`
	AwayScoreQuarter4    int            `json:"away_score_quarter4"`
	AwayTeam             string         `json:"away_team"`
	AwayUsedTimeouts     int            `json:"away_used_timeouts"`
	Canceled             bool           `json:"canceled"`
	Channel              string         `json:"channel"`
	ChannelID            string         `json:"channel_id"`
	CloseGame            bool           `json:"close_game"`
	Closed               bool           `json:"closed"`
	ContractEventIDs     string         `json:"contract_event_ids"`
	DateTime             string         `json:"date_time"`
	Day                  string         `json:"day"`
	DisplayPriority      int            `json:"display_priority"`
	Down                 string         `json:"down"`
	DownAndDistance      string         `json:"down_and_distance"`
	EventName            string         `json:"event_name"`
	EventNameOverride    string         `json:"event_name_override"`
	FantasyDataID        int            `json:"fantasydata_id"`
	ForecastDescription  string         `json:"forecast_description"`
	ForecastTempHigh     int            `json:"forecast_temp_high"`
	ForecastTempLow      int            `json:"forecast_temp_low"`
	ForecastWindSpeed    int            `json:"forecast_wind_speed"`
	GameKey              string         `json:"game_key"`
	GeniusID             string         `json:"genius_id"`
	GeoLat               string         `json:"geo_lat"`
	GeoLong              string         `json:"geo_long"`
	Has1stQuarterStarted bool           `json:"has1st_quarter_started"`
	Has2ndQuarterStarted bool           `json:"has2nd_quarter_started"`
	Has3rdQuarterStarted bool           `json:"has3rd_quarter_started"`
	Has4thQuarterStarted bool           `json:"has4th_quarter_started"`
	HasStarted           bool           `json:"has_started"`
	HomeRecord           string         `json:"home_record"`
	HomeScore            int            `json:"home_score"`
	HomeScoreOvertime    int            `json:"home_score_overtime"`
	HomeScoreQuarter1    int            `json:"home_score_quarter1"`
	HomeScoreQuarter2    int            `json:"home_score_quarter2"`
	HomeScoreQuarter3    int            `json:"home_score_quarter3"`
	HomeScoreQuarter4    int            `json:"home_score_quarter4"`
	HomeTeam             string         `json:"home_team"`
	HomeUsedTimeouts     int            `json:"home_used_timeouts"`
	IsInProgress         bool           `json:"is_in_progress"`
	IsOver               bool           `json:"is_over"`
	IsOvertime           bool           `json:"is_overtime"`
	Moneyline            ScoreMarket    `json:"moneyline"`
	OddsJamFixtureID     string         `json:"oddsjam_fixture_id"`
	PickStats            ScorePickStats `json:"pick_stats"`
	PickemSpread         ScoreMarket    `json:"pickem_spread"`
	PicksLines           bool           `json:"picks_lines"`
	Possession           string         `json:"possession"`
	PostgameTopicID      string         `json:"postgame_topic_id"`
	PregamePollID        string         `json:"pregame_poll_id"`
	PregameTopicID       string         `json:"pregame_topic_id"`
	PrimaryContractEvent string         `json:"primary_contract_event_id"`
	Quarter              string         `json:"quarter"`
	QuarterNum           any            `json:"quarter_num"`
	RedZone              string         `json:"red_zone"`
	Season               int            `json:"season"`
	SeasonType           int            `json:"season_type"`
	SportradarGameID     string         `json:"sportradar_game_id"`
	Spread               ScoreMarket    `json:"spread"`
	StadiumDetails       ScoreStadium   `json:"stadium_details"`
	Status               string         `json:"status"`
	TimeRemaining        string         `json:"time_remaining"`
	Week                 int            `json:"week"`
	YardLine             string         `json:"yard_line"`
	YardLineTerritory    string         `json:"yard_line_territory"`
}

type NflScores []NflScore

type NflScore struct {
	Status         string           `json:"status"`
	Date           string           `json:"date"`
	Metadata       NflScoreMetadata `json:"metadata"`
	StartTime      int64            `json:"start_time"`
	Week           int              `json:"week"`
	Season         string           `json:"season"`
	SeasonType     string           `json:"season_type"`
	Sport          string           `json:"sport"`
	GameID         string           `json:"game_id"`
	ProviderID     string           `json:"provider_id"`
	UpdatedAt      int64            `json:"updated_at"`
	Reactions      map[string]int   `json:"reactions"`
	LastUpdated    int64            `json:"last_updated"`
	ProviderWeek   any              `json:"provider_week"`
	ScheduleHash   any              `json:"schedule_hash"`
	TotalComments  int              `json:"total_comments"`
	TotalReactions int              `json:"total_reactions"`
	TotalViews     int              `json:"total_views"`
}

// Get NFL scores.
// `GET https://api.sleeper.app/scores/nfl/<regular or post>/<year>`
func (c *Client) GetNflScores(ctx context.Context, year int, seasonType SeasonType) (NflScores, error) {
	scores := NflScores{}
	if err := seasonType.validate(); err != nil {
		return scores, err
	}

	// Sleeper only has data from 2009 to present
	if year < 2009 || year > time.Now().Year() {
		return scores, errors.New("invalid year - must be between 2009 and current")
	}

	url := fmt.Sprintf("%s/scores/nfl/%s/%d", c.sleeperURL, seasonType, year)

	data, err := c.getRequest(ctx, url)
	if err != nil {
		return scores, err
	}

	err = json.Unmarshal(data, &scores)

	return scores, err
}
