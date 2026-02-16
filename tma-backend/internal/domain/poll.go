package domain

import (
	"time"
)

type PollID string // telegram PollID

type PollStatus uint32

var (
	PollStatusUnspecified PollStatus = 0
	PollStatusActive      PollStatus = 1
	PollStatusCompleted   PollStatus = 2
)

type CreatePollRequest struct {
	DeadlineAt      time.Time  `json:"deadline_at"` // unix time in seconds
	ID              PollID     `json:"id"`
	Question        string     `json:"question"`
	Explanation     string     `json:"explanation,omitempty"`
	Options         []string   `json:"options"`
	Creator         TelegramID `json:"creator"`
	ChatID          ChatID     `json:"chat_id"`
	CorrectOptionID int        `json:"correct_option_id"`
	BotAdminID      int64      `json:"bot_admin_id"`
	Points          Points     `json:"points"`
}

type Poll struct {
	DeadlineAt      time.Time // unix time in seconds
	PollID          PollID
	Question        string
	Explanation     string
	Options         []string
	ChatID          ChatID
	CorrectOptionID int64
	BotAdminID      int64
	Points          Points
	Status          PollStatus
}

type PollShort struct {
	PollID PollID
	ChatID ChatID
	Points Points
}

type PollUserWinnerResult struct {
	PollID PollID
	List   []TelegramID
	ChatID ChatID
}

type PollUserAnswer struct {
	PollID     PollID
	TelegramID TelegramID
	IsCorrect  bool
}
