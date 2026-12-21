package jwt

import (
	"fmt"
	"my_tree_research/internal/config"
	"time"
)

type JWTManager struct {
	secret []byte
	ttl    time.Duration
}

func NewManager(cfg config.JWTConfig) (*JWTManager, error) {
	if len(cfg.Secret) < 32 {
		return nil, fmt.Errorf("jwt: secret must be at least 32 bytes")
	}
	if cfg.TTLHours <= 0 {
		return nil, fmt.Errorf("jwt: ttl must be positive")
	}
	return &JWTManager{
		secret: []byte(cfg.Secret),
		ttl:    time.Duration(cfg.TTLHours) * time.Hour,
	}, nil
}
