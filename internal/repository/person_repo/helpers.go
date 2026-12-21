package personrepo

import "my_tree_research/internal/domain"

func scanPerson(row interface{ Scan(...any) error }, p *domain.Person) error {
	return row.Scan(
		&p.ID, &p.UserID, &p.FirstName, &p.LastName, &p.MiddleName, &p.MaidenName,
		&p.Gender, &p.BirthYear, &p.BirthPlace, &p.DeathYear, &p.DeathCause,
		&p.DeathPlace, &p.BurialPlace, &p.Occupation, &p.SpouseInfo, &p.IsAlive,
		&p.PhotoPath, &p.SearchInfo, &p.FatherID, &p.MotherID, &p.CreatedAt, &p.UpdatedAt,
	)
}
