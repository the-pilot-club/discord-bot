//go:build qa_replay

package quiz

import (
	"errors"
	"github.com/bwmarrin/discordgo"
	"github.com/the-pilot-club/tpcgo"
	"testing"
)

func TestJobReplay(t *testing.T) {
	client := &fakeQuizAnswerClient{question: &tpcgo.QuizQuestion{ID: "q", CorrectAnswer: "A", OptionA: "Choice"}, responses: []*tpcgo.QuizUserResponse{quizResponse("u")}, resetErr: errors.New("temporary reset failure")}
	discord := &fakeQuizAnswerDiscord{members: map[string]quizMemberResult{"g/u": {member: &discordgo.Member{}}}}
	total := 0
	deps := quizAnswerDependencies{quizClient: client, discord: discord, guildIDs: []string{"g"}, quizChannelID: func(string) string { return "c" }, awardXp: func(_, _ string, n int) error { total += n; return nil }}
	if sendQuizAnswer(deps) == nil {
		t.Fatal("expected reset failure")
	}
	client.resetErr = nil
	if err := sendQuizAnswer(deps); err != nil {
		t.Fatal(err)
	}
	if total != 25 {
		t.Fatalf("one correct response, failed reset then retry: %d XP and %d announcements", total, len(discord.messages))
	}
}
