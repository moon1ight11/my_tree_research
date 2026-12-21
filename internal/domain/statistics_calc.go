package domain

import (
	"math"
	"sort"

	"github.com/google/uuid"
)

// ComputeStatistics — чистая функция. Вход: все люди пользователя, rootID, текущий год.
func ComputeStatistics(people []Person, rootID *uuid.UUID, currentYear int) Statistics {
	stats := Statistics{}

	// Индекс по id
	byID := make(map[uuid.UUID]Person, len(people))
	childrenOf := make(map[uuid.UUID][]uuid.UUID) // parentID → []childID
	for _, p := range people {
		byID[p.ID] = p
		if p.FatherID != nil {
			childrenOf[*p.FatherID] = append(childrenOf[*p.FatherID], p.ID)
		}
		if p.MotherID != nil {
			childrenOf[*p.MotherID] = append(childrenOf[*p.MotherID], p.ID)
		}
	}

	// --- Базовые счётчики ---
	stats.TotalPeople = len(people)
	for _, p := range people {
		switch p.IsAlive {
		case AliveAlive:
			stats.Alive++
		case AliveDead:
			stats.Dead++
		default:
			stats.StatusUnknown++
		}
		switch p.Gender {
		case GenderMale:
			stats.Male++
		case GenderFemale:
			stats.Female++
		default:
			stats.GenderUnknown++
		}
	}

	// --- Средняя продолжительность жизни ---
	stats.AvgLifespan = avgLifespan(people, nil)
	male := GenderMale
	female := GenderFemale
	stats.AvgLifespanMale = avgLifespan(people, &male)
	stats.AvgLifespanFemale = avgLifespan(people, &female)

	// Если корень не задан — родственные категории и ветки не считаем
	if rootID == nil {
		return stats
	}
	root, ok := byID[*rootID]
	if !ok {
		return stats
	}

	// --- Поколения (BFS от корня) ---
	gens := computeGenerations(root.ID, byID, childrenOf)

	// --- Распределение по поколениям ---
	genCount := map[int]int{}
	minGen, maxGen := 0, 0
	first := true
	for _, g := range gens {
		genCount[g]++
		if first {
			minGen, maxGen = g, g
			first = false
		} else {
			if g < minGen {
				minGen = g
			}
			if g > maxGen {
				maxGen = g
			}
		}
	}
	if !first {
		stats.GenerationsCount = maxGen - minGen + 1
	}
	gensList := make([]GenerationCount, 0, len(genCount))
	for g, c := range genCount {
		gensList = append(gensList, GenerationCount{Generation: g, Count: c})
	}
	sort.Slice(gensList, func(i, j int) bool { return gensList[i].Generation < gensList[j].Generation })
	stats.PeopleByGeneration = gensList

	// --- Родственные категории ---
	stats.Siblings, stats.Cousins = countSiblingsAndCousins(root, gens, byID)
	stats.UnclesAunts = countUnclesAunts(root, gens)
	stats.Children = countChildren(root, byID, childrenOf)
	stats.Grandchildren = countGrandchildren(root, byID, childrenOf)
	stats.Nephews = countNephews(root, gens, byID)

	// --- Ветки ---
	stats.FathersBranch = computeBranch(root.FatherID, root.MotherID, root, byID, childrenOf)
	stats.MothersBranch = computeBranch(root.MotherID, root.FatherID, root, byID, childrenOf)

	return stats
}

// avgLifespan — средняя (death_year - birth_year) по людям с обоими годами.
// gender == nil → все; иначе фильтр по полу.
func avgLifespan(people []Person, gender *Gender) *float64 {
	var sum, count int
	for _, p := range people {
		if p.BirthYear == nil || p.DeathYear == nil {
			continue
		}
		if gender != nil && p.Gender != *gender {
			continue
		}
		sum += *p.DeathYear - *p.BirthYear
		count++
	}
	if count == 0 {
		return nil
	}
	v := math.Round(float64(sum)/float64(count)*10) / 10
	return &v
}

// computeGenerations — BFS от корня по связям родитель-ребёнок в обе стороны.
// generation(root) = 0; родитель = −1; ребёнок = +1.
// При конфликте (два пути дают разное поколение) берётся ближайшее к корню
// (минимальное по модулю): спуск к общему ребёнку не должен «поднимать» предка.
func computeGenerations(rootID uuid.UUID, byID map[uuid.UUID]Person, childrenOf map[uuid.UUID][]uuid.UUID) map[uuid.UUID]int {
	gens := map[uuid.UUID]int{rootID: 0}
	queue := []uuid.UUID{rootID}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		curGen := gens[cur]
		p, ok := byID[cur]
		if !ok {
			continue
		}

		// Вверх: родители → gen − 1
		if p.FatherID != nil {
			relax(*p.FatherID, curGen-1, gens, &queue)
		}
		if p.MotherID != nil {
			relax(*p.MotherID, curGen-1, gens, &queue)
		}

		// Вниз: дети → gen + 1
		for _, childID := range childrenOf[cur] {
			relax(childID, curGen+1, gens, &queue)
		}
	}
	return gens
}

func relax(id uuid.UUID, newGen int, gens map[uuid.UUID]int, queue *[]uuid.UUID) {
	if old, ok := gens[id]; ok {
		if absInt(newGen) < absInt(old) {
			gens[id] = newGen
			*queue = append(*queue, id)
		}
		return
	}
	gens[id] = newGen
	*queue = append(*queue, id)
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// countSiblingsAndCousins:
// siblings — дети отца или матери корня (общие родители с корнем), кроме самого корня.
// cousins — все остальные на уровне 0, кроме корня и siblings.
func countSiblingsAndCousins(root Person, gens map[uuid.UUID]int, byID map[uuid.UUID]Person) (siblings, cousins int) {
	rootParents := map[uuid.UUID]bool{}
	if root.FatherID != nil {
		rootParents[*root.FatherID] = true
	}
	if root.MotherID != nil {
		rootParents[*root.MotherID] = true
	}

	for id, g := range gens {
		if g != 0 || id == root.ID {
			continue
		}
		p := byID[id]
		isSibling := (p.FatherID != nil && rootParents[*p.FatherID]) ||
			(p.MotherID != nil && rootParents[*p.MotherID])
		if isSibling {
			siblings++
		} else {
			cousins++
		}
	}
	return
}

// countUnclesAunts — все на уровне −1, кроме отца и матери корня.
func countUnclesAunts(root Person, gens map[uuid.UUID]int) int {
	n := 0
	for id, g := range gens {
		if g != -1 {
			continue
		}
		if (root.FatherID != nil && id == *root.FatherID) ||
			(root.MotherID != nil && id == *root.MotherID) {
			continue
		}
		n++
	}
	return n
}

// countChildren — люди с father_id = root.id или mother_id = root.id.
func countChildren(root Person, byID map[uuid.UUID]Person, childrenOf map[uuid.UUID][]uuid.UUID) int {
	return len(childrenOf[root.ID])
}

// countGrandchildren — люди, у которых родитель — ребёнок корня.
func countGrandchildren(root Person, byID map[uuid.UUID]Person, childrenOf map[uuid.UUID][]uuid.UUID) int {
	n := 0
	for _, childID := range childrenOf[root.ID] {
		n += len(childrenOf[childID])
	}
	return n
}

// countNephews — люди на уровне +1, у которых родитель — sibling корня (не сам корень).
func countNephews(root Person, gens map[uuid.UUID]int, byID map[uuid.UUID]Person) int {
	// Сначала определим siblings (как в countSiblingsAndCousins)
	rootParents := map[uuid.UUID]bool{}
	if root.FatherID != nil {
		rootParents[*root.FatherID] = true
	}
	if root.MotherID != nil {
		rootParents[*root.MotherID] = true
	}
	siblingIDs := map[uuid.UUID]bool{}
	for id, g := range gens {
		if g != 0 || id == root.ID {
			continue
		}
		p := byID[id]
		if (p.FatherID != nil && rootParents[*p.FatherID]) ||
			(p.MotherID != nil && rootParents[*p.MotherID]) {
			siblingIDs[id] = true
		}
	}

	n := 0
	for id, g := range gens {
		if g != 1 {
			continue
		}
		p := byID[id]
		if (p.FatherID != nil && siblingIDs[*p.FatherID]) ||
			(p.MotherID != nil && siblingIDs[*p.MotherID]) {
			n++
		}
	}
	return n
}

// computeBranch — ветка от родителя (father/mother), зеркально filterByBranch во фронте.
// BFS от parentID в обе стороны; противоположный родитель и сам корень в ветку не входят
// и не проходятся насквозь. Так общая линия (например, ребёнок корня) достижима от обоих
// родителей, а ветка противоположного родителя — нет.
func computeBranch(parentID *uuid.UUID, otherParentID *uuid.UUID, root Person, byID map[uuid.UUID]Person, childrenOf map[uuid.UUID][]uuid.UUID) BranchStats {
	if parentID == nil {
		return BranchStats{}
	}
	if _, ok := byID[*parentID]; !ok {
		return BranchStats{}
	}

	visited := map[uuid.UUID]bool{}
	queue := []uuid.UUID{*parentID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if visited[cur] || cur == root.ID || (otherParentID != nil && cur == *otherParentID) {
			continue
		}
		visited[cur] = true

		p, ok := byID[cur]
		if !ok {
			continue
		}
		if p.FatherID != nil && !visited[*p.FatherID] {
			queue = append(queue, *p.FatherID)
		}
		if p.MotherID != nil && !visited[*p.MotherID] {
			queue = append(queue, *p.MotherID)
		}
		for _, childID := range childrenOf[cur] {
			if !visited[childID] {
				queue = append(queue, childID)
			}
		}
	}

	var branchPeople []Person
	for id := range visited {
		if p, ok := byID[id]; ok {
			branchPeople = append(branchPeople, p)
		}
	}

	male := GenderMale
	female := GenderFemale
	return BranchStats{
		Total:             len(branchPeople),
		AvgLifespanMale:   avgLifespan(branchPeople, &male),
		AvgLifespanFemale: avgLifespan(branchPeople, &female),
	}
}
