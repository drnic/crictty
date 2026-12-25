package cricbuzz

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/ashish0kumar/crictty/internal/models"
)

func TestParseLiveMatches(t *testing.T) {
	// The data is split across fragments at arbitrary points
	page := []byte(`<script>self.__next_f.push([1,"[{\"matchInfo\":{\"matchId\":1,\"state\":\"In Progress\",\"team1\":{\"teamSName\":\"AUS\"},\"te"])</script>` +
		`<script>self.__next_f.push([1,"am2\":{\"teamSName\":\"NZ\"}}},{\"matchInfo\":{\"matchId\":2,\"state\":\"Preview\"}},` +
		`{\"matchInfo\":{\"matchId\":3,\"state\":\"Stumps\",\"team1\":{\"teamSName\":\"RSA\"},\"team2\":{\"teamSName\":\"ENG\"}}},` +
		`{\"matchInfo\":{\"matchId\":1,\"state\":\"In Progress\"}},{\"matchInfo\":{\"matchId\":4,\"state\":\"Complete\"}}]"])</script>`)
	got, err := parseLiveMatches(page)
	want := []LiveMatch{{1, "AUS vs NZ"}, {3, "RSA vs ENG"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, %v, want %v", got, err, want)
	}
	if _, err := parseLiveMatches([]byte("<html></html>")); err == nil {
		t.Error("expected an error for a page without match data")
	}
}

func TestParseScorecard(t *testing.T) {
	got, err := parseScorecard([]byte(`{"scoreCard":[{"inningsId":1,
		"batTeamDetails":{"batsmenData":{
			"bat_10":{"batName":"Tail","outDesc":"not out","runs":1,"balls":1,"strikeRate":100},
			"bat_2":{"batName":"Opener","outDesc":"b Bowler","runs":47,"balls":51,"strikeRate":"92.16"},
			"bat_11":{"batName":"Waiting","outDesc":"","runs":0,"balls":0}}},
		"bowlTeamDetails":{"bowlersData":{"bowl_1":{"bowlName":"Bowler","overs":3.4,"wickets":1,"economy":10}}},
		"scoreDetails":{"revisedOvers":12}}]}`))
	if err != nil || len(got) != 1 {
		t.Fatalf("got %v, %v", got, err)
	}
	bat := got[0].BatsmanDetails
	if len(bat) != 2 || bat[0].Name != "Opener" || bat[0].StrikeRate != "92.16" || bat[1].Name != "Tail" {
		t.Errorf("unexpected batters %+v", bat)
	}
	if b := got[0].BowlerDetails; len(b) != 1 || b[0].Overs != "3.4" || b[0].Economy != "10.00" {
		t.Errorf("unexpected bowlers %+v", b)
	}
	if got[0].RevisedOvers != 12 {
		t.Errorf("unexpected revised overs %v", got[0].RevisedOvers)
	}
}

func TestDecodeMiniscore(t *testing.T) {
	var m models.CricbuzzJSON
	err := json.Unmarshal([]byte(`{"miniscore":{"target":null,"oversRem":"22.1","requiredRunRate":4.24,"batsmanStriker":{"name":"Smith","runs":88,"strikeRate":"60.1"}}}`), &m)
	if s := m.Miniscore; err != nil || s.OversRem != 22.1 || s.Target != 0 || s.BatsmanStriker.BatRuns != 88 {
		t.Errorf("got %+v, %v", s, err)
	}
	// Matches that have not started have no miniscore
	if err := json.Unmarshal([]byte(`{"miniscore":null}`), &m); err != nil {
		t.Error(err)
	}
}
