package positionhandler

type PositionRequest struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type PositionResponse struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}
