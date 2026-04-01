package domain

import "errors"

var ErrUserNotFound = errors.New("user not found")

var ErrUserAllreadyExists = errors.New("user all ready exists")

var ErrVideoNotFound = errors.New("vide not found")

var ErrVideoAllreadyExists = errors.New("vide all ready exists")
