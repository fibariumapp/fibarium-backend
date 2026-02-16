package domain

type SavePreparedInlineMessageReq struct {
	PhotoURL     string
	ThumbnailURL string
	Title        string
	Caption      string
	ButtonText   string
	ButtonURL    string
	UserID       UserID
}
