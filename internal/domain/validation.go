package domain

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

const (
	minYear         = 1000
	maxNameLen      = 100
	maxTextLen      = 5000
	maxEventDescLen = 1000
	minPasswordLen  = 8
	maxEmailLen     = 255
)

func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("%w: email is required", ErrInvalidData)
	}
	if len(email) > maxEmailLen {
		return fmt.Errorf("%w: email too long", ErrInvalidData)
	}
	if !emailRegex.MatchString(email) {
		return fmt.Errorf("%w: invalid email format", ErrInvalidData)
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < minPasswordLen {
		return fmt.Errorf("%w: password must be at least %d characters", ErrInvalidData, minPasswordLen)
	}
	return nil
}

// NormalizeEmail — нормализация к lower (решение E2).
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidateYear(year *int, currentYear int) error {
	if year == nil {
		return nil
	}
	if *year < minYear || *year > currentYear+1 {
		return fmt.Errorf("%w: year must be between %d and %d", ErrInvalidData, minYear, currentYear+1)
	}
	return nil
}

func ValidatePerson(p *Person, currentYear int) error {
	if p.FirstName == "" {
		return fmt.Errorf("%w: first_name is required", ErrInvalidData)
	}
	if len(p.FirstName) > maxNameLen {
		return fmt.Errorf("%w: first_name too long", ErrInvalidData)
	}
	if p.LastName == "" {
		return fmt.Errorf("%w: last_name is required", ErrInvalidData)
	}
	if len(p.LastName) > maxNameLen {
		return fmt.Errorf("%w: last_name too long", ErrInvalidData)
	}
	if p.MiddleName != nil && len(*p.MiddleName) > maxNameLen {
		return fmt.Errorf("%w: middle_name too long", ErrInvalidData)
	}
	if p.MaidenName != nil && len(*p.MaidenName) > maxNameLen {
		return fmt.Errorf("%w: maiden_name too long", ErrInvalidData)
	}
	if !p.Gender.Valid() {
		return fmt.Errorf("%w: invalid gender", ErrInvalidData)
	}
	if !p.IsAlive.Valid() {
		return fmt.Errorf("%w: invalid is_alive", ErrInvalidData)
	}
	if err := ValidateYear(p.BirthYear, currentYear); err != nil {
		return err
	}
	if err := ValidateYear(p.DeathYear, currentYear); err != nil {
		return err
	}
	if p.BirthYear != nil && p.DeathYear != nil && *p.DeathYear < *p.BirthYear {
		return fmt.Errorf("%w: death_year cannot be before birth_year", ErrInvalidData)
	}
	// текстовые поля до 5000
	for name, v := range map[string]*string{
		"birth_place": p.BirthPlace, "death_cause": p.DeathCause,
		"death_place": p.DeathPlace, "burial_place": p.BurialPlace,
		"occupation": p.Occupation, "spouse_info": p.SpouseInfo,
		"search_info": p.SearchInfo,
	} {
		if v != nil && len(*v) > maxTextLen {
			return fmt.Errorf("%w: %s too long", ErrInvalidData, name)
		}
	}
	return nil
}

func ValidateLifeEvent(e *LifeEvent, currentYear int) error {
	if err := ValidateYear(&e.Year, currentYear); err != nil {
		return err
	}
	if e.Description == "" {
		return fmt.Errorf("%w: description is required", ErrInvalidData)
	}
	if len(e.Description) > maxEventDescLen {
		return fmt.Errorf("%w: description too long", ErrInvalidData)
	}
	if e.OrderNumber < 0 {
		return fmt.Errorf("%w: order_number must be >= 0", ErrInvalidData)
	}
	return nil
}

var _ = time.Now // заглушка, если time не используется напрямую
