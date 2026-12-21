package eventrepo

import "my_tree_research/internal/domain"

func scanEvent(row interface{ Scan(...any) error }, e *domain.LifeEvent) error {
	return row.Scan(
		&e.ID, &e.PersonID, &e.Year, &e.Description, &e.OrderNumber,
		&e.CreatedAt, &e.UpdatedAt,
	)
}
