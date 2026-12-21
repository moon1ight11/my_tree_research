package personhandler

import (
	"my_tree_research/internal/domain"

	"github.com/google/uuid"
)

func toPersonResponse(p *domain.Person, currentYear int) PersonResponse {
	return PersonResponse{
		ID:          p.ID,
		UserID:      p.UserID,
		FirstName:   p.FirstName,
		LastName:    p.LastName,
		MiddleName:  p.MiddleName,
		MaidenName:  p.MaidenName,
		Gender:      string(p.Gender),
		BirthYear:   p.BirthYear,
		BirthPlace:  p.BirthPlace,
		DeathYear:   p.DeathYear,
		DeathCause:  p.DeathCause,
		DeathPlace:  p.DeathPlace,
		BurialPlace: p.BurialPlace,
		Occupation:  p.Occupation,
		SpouseInfo:  p.SpouseInfo,
		IsAlive:     string(p.IsAlive),
		PhotoPath:   p.PhotoPath,
		SearchInfo:  p.SearchInfo,
		FatherID:    p.FatherID,
		MotherID:    p.MotherID,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		Age:         p.Age(currentYear),
	}
}

func (r *PersonRequest) toDomain() *domain.Person {
	p := &domain.Person{
		FirstName:   r.FirstName,
		LastName:    r.LastName,
		MiddleName:  r.MiddleName,
		MaidenName:  r.MaidenName,
		Gender:      domain.Gender(r.Gender),
		BirthYear:   r.BirthYear,
		BirthPlace:  r.BirthPlace,
		DeathYear:   r.DeathYear,
		DeathCause:  r.DeathCause,
		DeathPlace:  r.DeathPlace,
		BurialPlace: r.BurialPlace,
		Occupation:  r.Occupation,
		SpouseInfo:  r.SpouseInfo,
		IsAlive:     domain.AliveStatus(r.IsAlive),
		SearchInfo:  r.SearchInfo,
	}
	if r.Gender == "" {
		p.Gender = domain.GenderUnknown
	}
	if r.IsAlive == "" {
		p.IsAlive = domain.AliveUnknown
	}
	if r.FatherID != nil {
		if id, err := uuid.Parse(*r.FatherID); err == nil {
			p.FatherID = &id
		}
	}
	if r.MotherID != nil {
		if id, err := uuid.Parse(*r.MotherID); err == nil {
			p.MotherID = &id
		}
	}
	return p
}
