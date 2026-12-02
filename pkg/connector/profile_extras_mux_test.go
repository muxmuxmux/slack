package connector

import (
	"testing"

	"github.com/slack-go/slack"
)

func TestSlackProfileExtras(t *testing.T) {
	got := slackProfileExtras(&slack.User{Profile: slack.UserProfile{Title: " Engineer ", Pronouns: "she/her"}})
	if got["title"] != "Engineer" || got["pronouns"] != "she/her" {
		t.Fatalf("extras = %v", got)
	}
	if got := slackProfileExtras(&slack.User{}); len(got) != 0 {
		t.Fatalf("empty profile extras = %v", got)
	}
}
