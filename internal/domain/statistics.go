package domain

type BranchStats struct {
	Total             int      `json:"total"`
	AvgLifespanMale   *float64 `json:"avg_lifespan_male"`
	AvgLifespanFemale *float64 `json:"avg_lifespan_female"`
}

type GenerationCount struct {
	Generation int `json:"generation"`
	Count      int `json:"count"`
}

type Statistics struct {
	TotalPeople        int               `json:"total_people"`
	Alive              int               `json:"alive"`
	Dead               int               `json:"dead"`
	StatusUnknown      int               `json:"status_unknown"`
	Male               int               `json:"male"`
	Female             int               `json:"female"`
	GenderUnknown      int               `json:"gender_unknown"`
	AvgLifespan        *float64          `json:"avg_lifespan"`
	AvgLifespanMale    *float64          `json:"avg_lifespan_male"`
	AvgLifespanFemale  *float64          `json:"avg_lifespan_female"`
	Siblings           int               `json:"siblings"`
	Nephews            int               `json:"nephews"`
	UnclesAunts        int               `json:"uncles_aunts"`
	Cousins            int               `json:"cousins"`
	Children           int               `json:"children"`
	Grandchildren      int               `json:"grandchildren"`
	GenerationsCount   int               `json:"generations_count"`
	PeopleByGeneration []GenerationCount `json:"people_by_generation"`
	FathersBranch      BranchStats       `json:"fathers_branch"`
	MothersBranch      BranchStats       `json:"mothers_branch"`
}
