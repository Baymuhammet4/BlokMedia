package domain

import "errors"

var ErrUserNotFound = errors.New("user not found")

var ErrUserAllreadyExists = errors.New("user all ready exists")

var ErrVideoNotFound = errors.New("video not found")

var ErrVideoAllreadyExists = errors.New("video all ready exists")

var ErrPhotoNotFound = errors.New("photo not found")

var ErrPhotoAllreadyExists = errors.New("photo all ready exists")

var ErrCommentNotFound = errors.New("comment not found")

var ErrCommentAllreadyExists = errors.New("comment all ready exists")
