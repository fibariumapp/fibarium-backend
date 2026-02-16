package domain

type UserRank struct {
	Rank        uint32
	TotalPoints Points
	ID          UserID
}

type LeaderboardUser struct {
	Username    string
	TotalPoints Points
	ID          UserID
}
