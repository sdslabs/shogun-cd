package dto

type LoginInput struct {
	Email    string `json:"email" form:"email" binding:"required_without=APIKey,omitempty,email"`
	Password string `json:"password" form:"password" binding:"required_without=APIKey"`
	APIKey   string `json:"api_key" form:"api_key" binding:"required_without_all=Email Password,excluded_with=Email Password"`
}

type RegisterInput struct {
	Email    string `json:"email" form:"email" binding:"required,email"`
	Password string `json:"password" form:"password" binding:"required"`
}
