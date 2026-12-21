package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func intPtr(i int) *int { return &i }

func TestComputeStatistics_SimpleTree(t *testing.T) {
	rootID := uuid.New()
	fatherID := uuid.New()
	motherID := uuid.New()
	siblingID := uuid.New()
	childID := uuid.New()

	people := []Person{
		{ID: rootID, Gender: GenderMale, IsAlive: AliveAlive, BirthYear: intPtr(1980), FatherID: &fatherID, MotherID: &motherID},
		{ID: fatherID, Gender: GenderMale, IsAlive: AliveDead, BirthYear: intPtr(1950), DeathYear: intPtr(2010)},
		{ID: motherID, Gender: GenderFemale, IsAlive: AliveAlive, BirthYear: intPtr(1955)},
		{ID: siblingID, Gender: GenderFemale, IsAlive: AliveAlive, BirthYear: intPtr(1985), FatherID: &fatherID, MotherID: &motherID},
		{ID: childID, Gender: GenderMale, IsAlive: AliveAlive, BirthYear: intPtr(2010), FatherID: &rootID},
	}

	stats := ComputeStatistics(people, &rootID, 2024)

	assert.Equal(t, 5, stats.TotalPeople)
	assert.Equal(t, 4, stats.Alive)
	assert.Equal(t, 1, stats.Dead)
	assert.Equal(t, 1, stats.Siblings)
	assert.Equal(t, 0, stats.Cousins)
	assert.Equal(t, 1, stats.Children)
	assert.Equal(t, 0, stats.Grandchildren)
	require.NotNil(t, stats.AvgLifespan)
	assert.InDelta(t, 60.0, *stats.AvgLifespan, 0.01) // (2010-1950)/1
}

func TestComputeStatistics_NoRoot(t *testing.T) {
	people := []Person{
		{ID: uuid.New(), Gender: GenderMale, IsAlive: AliveAlive, BirthYear: intPtr(1980)},
	}
	stats := ComputeStatistics(people, nil, 2024)
	assert.Equal(t, 1, stats.TotalPeople)
	assert.Equal(t, 0, stats.Siblings)
	assert.Equal(t, 0, stats.GenerationsCount)
}

func TestComputeStatistics_ExtendedFamily(t *testing.T) {
	root := uuid.New()
	father := uuid.New()
	mother := uuid.New()
	grandfather := uuid.New() // отец отца
	uncle := uuid.New()       // брат отца
	cousin := uuid.New()      // сын дяди
	sibling := uuid.New()     // брат root
	nephew := uuid.New()      // сын брата
	child := uuid.New()       // ребёнок root
	grandchild := uuid.New()  // внук root

	people := []Person{
		{ID: root, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &father, MotherID: &mother},
		{ID: father, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &grandfather},
		{ID: mother, Gender: GenderFemale, IsAlive: AliveAlive},
		{ID: grandfather, Gender: GenderMale, IsAlive: AliveDead, BirthYear: intPtr(1900), DeathYear: intPtr(1970)},
		{ID: uncle, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &grandfather},
		{ID: cousin, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &uncle},
		{ID: sibling, Gender: GenderFemale, IsAlive: AliveAlive, FatherID: &father, MotherID: &mother},
		{ID: nephew, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &sibling},
		{ID: child, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &root},
		{ID: grandchild, Gender: GenderFemale, IsAlive: AliveAlive, FatherID: &child},
	}

	stats := ComputeStatistics(people, &root, 2024)

	assert.Equal(t, 1, stats.Siblings)         // sibling
	assert.Equal(t, 1, stats.Cousins)          // cousin (сын дяди)
	assert.Equal(t, 1, stats.UnclesAunts)      // uncle (на уровне -1, не отец/мать)
	assert.Equal(t, 1, stats.Nephews)          // nephew (уровень +1, родитель — sibling)
	assert.Equal(t, 1, stats.Children)         // child
	assert.Equal(t, 1, stats.Grandchildren)    // grandchild
	assert.Equal(t, 5, stats.GenerationsCount) // grandfather(-2) .. grandchild(+2)
}

func TestComputeStatistics_Branches(t *testing.T) {
    root := uuid.New()
    father := uuid.New()
    mother := uuid.New()
    fatherFather := uuid.New()   // дед по отцу
    motherMother := uuid.New()   // бабушка по матери
    paternalUncle := uuid.New()  // брат отца
    maternalAunt := uuid.New()   // сестра матери
    child := uuid.New()          // общий ребёнок root и (нет супруга в модели)

    people := []Person{
        {ID: root, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &father, MotherID: &mother},
        {ID: father, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &fatherFather},
        {ID: mother, Gender: GenderFemale, IsAlive: AliveAlive, MotherID: &motherMother},
        {ID: fatherFather, Gender: GenderMale, IsAlive: AliveDead, BirthYear: intPtr(1900), DeathYear: intPtr(1960)},
        {ID: motherMother, Gender: GenderFemale, IsAlive: AliveDead, BirthYear: intPtr(1905), DeathYear: intPtr(1980)},
        {ID: paternalUncle, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &fatherFather},
        {ID: maternalAunt, Gender: GenderFemale, IsAlive: AliveAlive, MotherID: &motherMother},
        {ID: child, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &root},
    }

    stats := ComputeStatistics(people, &root, 2024)

    // Папина ветка: father, fatherFather, paternalUncle
    assert.Equal(t, 3, stats.FathersBranch.Total)
    // Мамина ветка: mother, motherMother, maternalAunt
    assert.Equal(t, 3, stats.MothersBranch.Total)

    // Средняя продолжительность в папиной ветке: fatherFather (60 лет) — 1 человек с обоими годами
    assert.NotNil(t, stats.FathersBranch.AvgLifespanMale)
    assert.InDelta(t, 60.0, *stats.FathersBranch.AvgLifespanMale, 0.01)

    // В маминой: motherMother (75 лет)
    assert.NotNil(t, stats.MothersBranch.AvgLifespanFemale)
    assert.InDelta(t, 75.0, *stats.MothersBranch.AvgLifespanFemale, 0.01)
}

func TestComputeStatistics_Branches_SharedChildFromBothBranches(t *testing.T) {
	root := uuid.New()
	father := uuid.New()
	mother := uuid.New()
	paternalGrandfather := uuid.New()
	child := uuid.New()
	grandchild := uuid.New()

	people := []Person{
		{ID: root, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &father, MotherID: &mother},
		{ID: father, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &paternalGrandfather},
		{ID: mother, Gender: GenderFemale, IsAlive: AliveAlive},
		{ID: paternalGrandfather, Gender: GenderMale, IsAlive: AliveAlive},
		{ID: child, Gender: GenderMale, IsAlive: AliveAlive, FatherID: &root},
		{ID: grandchild, Gender: GenderFemale, IsAlive: AliveAlive, FatherID: &child},
	}

	stats := ComputeStatistics(people, &root, 2024)

	// Корень не входит ни в одну ветку: мамина ветка не проходит через него к его
	// детям, папина — только его кровные предки/потомки по отцовской линии.
	assert.Equal(t, 2, stats.FathersBranch.Total) // father, paternalGrandfather
	assert.Equal(t, 1, stats.MothersBranch.Total) // mother
}