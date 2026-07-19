package models

type User struct {
	ID       int
	Username string
	Password string
	Email    string
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6,max=20"`
	Email    string `json:"email" binding:"required,email"`
}

type UpdateUserRequest struct {
	Password string `json:"password" binding:"required,min=6,max=20"`
}

type DeleteUserRequest struct {
	Password string `json:"password" binding:"required,min=6,max=20"`
}
