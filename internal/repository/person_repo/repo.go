package personrepo

import "my_tree_research/internal/repository/db"

type PersonRepo struct {
	q db.Querier
}

func NewPersonRepo(q db.Querier) PersonRepository {
	return &PersonRepo{q: q}
}
