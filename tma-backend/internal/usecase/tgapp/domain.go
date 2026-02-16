package tgapp

import (
	"tma-backend/internal/domain"
)

type GameSpinUserUpdateList []GameSpinUserUpdate

type GameSpinUserUpdate struct {
	ID        uint32
	Points    uint32
	Increase  domain.GameSpinsCount
	CreatedAt int64
}

func (v GameSpinUserUpdateList) Len() int           { return len(v) }
func (v GameSpinUserUpdateList) Swap(i, j int)      { v[i], v[j] = v[j], v[i] }
func (v GameSpinUserUpdateList) Less(i, j int) bool { return v[i].CreatedAt < v[j].CreatedAt }

type gameSpinsCreateForUserResult struct {
	UserID      domain.UserID
	BonusPoints domain.Points
	BasePoints  domain.Points
}
