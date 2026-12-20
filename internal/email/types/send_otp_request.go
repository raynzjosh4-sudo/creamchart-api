package types

type SendOTPRequest struct {
	Email    string `json:"email"`
	Purpose  string `json:"purpose"`
	Username string `json:"username"`
}
