package eventhandler

type EventRequest struct {
	Year        int    `json:"year"`
	Description string `json:"description"`
	OrderNumber int    `json:"order_number"`
}
