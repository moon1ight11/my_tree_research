package positionrepo

import "my_tree_research/internal/repository/db"

type PositionRepo struct {
	q db.Querier
}

func NewPositionRepo(q db.Querier) PositionRepository {
	return &PositionRepo{q: q}
}
