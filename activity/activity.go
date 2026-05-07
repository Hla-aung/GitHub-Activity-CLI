package activity

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/fatih/color"
)

type Repo struct {
	Name string `json:"name"`
}

type Commit struct {
	Message string `json:"message"`
}

type Payload struct {
	Action  string   `json:"action"`
	Ref     string   `json:"ref"`
	RefType string   `json:"ref_type"`
	Commits []Commit `json:"commits"`
}

type Event struct {
	Type      string  `json:"type"`
	Repo      Repo    `json:"repo"`
	CreatedAt string  `json:"created_at"`
	Payload   Payload `json:"payload"`
}

func FetchUserActivity(username string, limit int) ([]Event, error) {
	fmt.Printf("Fetching activity for %v...\n", username)

	url := fmt.Sprintf("https://api.github.com/users/%s/events?per_page=%d", username, limit)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to fetch user activity")
	}

	var events = []Event{}

	err = json.NewDecoder(resp.Body).Decode(&events)

	if err != nil {
		return nil, err
	}

	return events, nil
}

func ShowUserActivity(events []Event) error {
	if(len(events) <= 0){
		return fmt.Errorf("no recent activity")
	}

	for _, event := range events{
		switch event.Type {
		case "PushEvent":
			color.Green("- Pushed %d commit(s) to %s\n", len(event.Payload.Commits), event.Repo.Name)
		case "IssuesEvent":
			color.Red("- %s a new issue in %s\n", event.Payload.Action, event.Repo.Name)
		case "WatchEvent":
			color.Yellow("- Starred %s\n", event.Repo.Name)
		case "CreateEvent":
			color.Blue("- Created %s in %s\n", event.Payload.RefType, event.Repo.Name)
		default:
			fmt.Printf("- %s in %s\n", event.Type, event.Repo.Name)
		}
	}

	return nil
}