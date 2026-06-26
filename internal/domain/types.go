package domain

import "github.com/google/uuid"

type UserID uuid.UUID
type VideoID uuid.UUID
type PhotoID uuid.UUID

func (v VideoID) String() string {
	return uuid.UUID(v).String()
}

func (p PhotoID) String() string {
	return uuid.UUID(p).String()
}

func (u UserID) String() string {
	return uuid.UUID(u).String()
}
