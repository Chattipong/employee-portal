// Package rest is the HTTP delivery layer (Gin). It translates HTTP to use
// case calls and back; it holds no business rules.
package rest

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type loginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type meResponse struct {
	UserID     string `json:"user_id"`
	EmployeeID string `json:"employee_id"`
	Role       string `json:"role"`
}

type errorResponse struct {
	Error string `json:"error"`
}
