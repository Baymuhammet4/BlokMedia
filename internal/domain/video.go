package domain

import "time"

type Video struct {
	VideoID      VideoID
	UserID       UserID
	Title        string
	Description  string
	VideoURL     string
	ThumbnailURL string
	LikesCount   int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
