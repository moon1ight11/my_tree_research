package userrepo

import "my_tree_research/internal/repository/db"

type UserRepo struct {
	q db.Querier
}

func NewUserRepo(q db.Querier) UserRepository {
	return &UserRepo{q: q}
}
