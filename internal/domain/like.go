package domain

import "time"

type Like struct {
	LikeID    int
	UserID    UserID
	VideoID   VideoID
	PhotoID   PhotoID
	CreatedAt time.Time
}
