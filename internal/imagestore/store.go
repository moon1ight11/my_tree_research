package imagestore

import "my_tree_research/internal/config"

type Store struct {
	cfg config.UploadsConfig
}

func NewImageStore(cfg config.UploadsConfig) *Store {
	return &Store{cfg: cfg}
}
