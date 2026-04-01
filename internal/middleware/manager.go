package middleware

import "blok/internal/config"

type MDWManager struct {
	cfg config.BlokConfig
}

func NewMDWManager(cfg config.BlokConfig) *MDWManager {
	return &MDWManager{cfg: cfg}
}
