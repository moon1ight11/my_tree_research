package domain

import (
    "testing"

    "github.com/stretchr/testify/assert"
)

func TestValidateEmail(t *testing.T) {
    cases := []struct {
        name string
        in   string
        ok   bool
    }{
        {"valid", "user@example.com", true},
        {"valid with plus", "user+tag@example.co.uk", true},
        {"empty", "", false},
        {"no at", "user.example.com", false},
        {"no domain", "user@", false},
        {"no tld", "user@example", false},
        {"spaces", "user @example.com", false},
        {"too long", string(make([]byte, 256)) + "@example.com", false},
    }
    for _, c := range cases {
        t.Run(c.name, func(t *testing.T) {
            err := ValidateEmail(c.in)
            if c.ok {
                assert.NoError(t, err)
            } else {
                assert.Error(t, err)
            }
        })
    }
}

func TestValidatePassword(t *testing.T) {
    assert.NoError(t, ValidatePassword("12345678"))
    assert.Error(t, ValidatePassword("1234567"))
    assert.Error(t, ValidatePassword(""))
}

func TestValidateYear(t *testing.T) {
    y := func(v int) *int { return &v }
    assert.NoError(t, ValidateYear(nil, 2024))
    assert.NoError(t, ValidateYear(y(1000), 2024))
    assert.NoError(t, ValidateYear(y(2025), 2024))
    assert.Error(t, ValidateYear(y(999), 2024))
    assert.Error(t, ValidateYear(y(2026), 2024)) // > current+1
}

func TestValidatePerson(t *testing.T) {
    base := func() *Person {
        return &Person{
            FirstName: "Иван",
            LastName:  "Иванов",
            Gender:    GenderMale,
            IsAlive:   AliveAlive,
        }
    }

    assert.NoError(t, ValidatePerson(base(), 2024))

    p := base()
    p.FirstName = ""
    assert.Error(t, ValidatePerson(p, 2024))

    p = base()
    p.LastName = ""
    assert.Error(t, ValidatePerson(p, 2024))

    p = base()
    p.Gender = "invalid"
    assert.Error(t, ValidatePerson(p, 2024))

    p = base()
    p.IsAlive = "invalid"
    assert.Error(t, ValidatePerson(p, 2024))

    p = base()
    by, dy := 2000, 1990
    p.BirthYear = &by
    p.DeathYear = &dy
    assert.Error(t, ValidatePerson(p, 2024)) // death < birth

    p = base()
    long := string(make([]byte, 5001))
    p.Occupation = &long
    assert.Error(t, ValidatePerson(p, 2024))
}

func TestValidateLifeEvent(t *testing.T) {
    e := &LifeEvent{Year: 1945, Description: "Родился", OrderNumber: 0}
    assert.NoError(t, ValidateLifeEvent(e, 2024))

    e.Year = 999
    assert.Error(t, ValidateLifeEvent(e, 2024))

    e.Year = 1945
    e.Description = ""
    assert.Error(t, ValidateLifeEvent(e, 2024))

    e.Description = "ok"
    e.OrderNumber = -1
    assert.Error(t, ValidateLifeEvent(e, 2024))
}