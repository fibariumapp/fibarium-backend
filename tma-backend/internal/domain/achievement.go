package domain

import (
	"time"
)

type AchievementID uint32

type AchievementType uint32

var (
	AchievementTypeHundredSpins      AchievementType = 1
	AchievementTypeThreeHundredSpins AchievementType = 2
	AchievementTypeTenTasks          AchievementType = 3
	AchievementTypeFirstGuild        AchievementType = 4
	AchievementTypeInvitedTenUsers   AchievementType = 5
	AchievementTypeTenGuilds         AchievementType = 6
)

type Achievement struct {
	CreatedAt       time.Time
	Description     *string
	BannerURL       *string
	Name            string
	LogoURL         string
	UserID          UserID
	Points          Points
	ID              AchievementID
	AchievementType AchievementType
	IsClaimed       bool
	IsActive        bool
}

type UserAchievementStatus struct {
	Exist     bool
	IsClaimed bool
	Points    Points
}

func (uas UserAchievementStatus) CanBeClaimed() bool {
	return uas.Exist && uas.IsClaimed == false
}

func (uas UserAchievementStatus) AlreadyClaimed() bool {
	return uas.Exist && uas.IsClaimed
}
