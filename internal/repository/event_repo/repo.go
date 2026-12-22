package eventrepo

import "my_tree_research/internal/repository/db"

type EventRepo struct {
	q db.Querier
}

func NewEventRepo(q db.Querier) EventRepository {
	return &EventRepo{q: q}
}
