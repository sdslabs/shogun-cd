package dto

type KeyInput struct {
	Alias string `json:"alias" binding:"required,min=3,max=32"`
	Owner string `json:"owner" binding:"required,email"`
}
