package userhandler

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type MeResponse struct {
	UserID       string  `json:"user_id"`
	RootPersonID *string `json:"root_person_id"`
}
