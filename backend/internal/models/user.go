package models

import "github.com/golang-jwt/jwt/v5"


type LoginUser struct{
	ID					int64 	`json:"id"`
	Username			string	`json:"username"`
	PasswordHash 		string	`json:"-"`
	Fullname			string	`json:"full_name"`
	Status				string	`json:"status"`
	FailedLoginCount	int32	`json:"-"`
	MustChangePassword	bool	`json:"must_change_password"`
}


// request - đăng nhập
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}


type AccessTokenClaims struct {
	SessionID int64 `json:"sid"`
	TokenUse string `json:"token_use"`

	jwt.RegisteredClaims
}