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

// Thông tin người dùng trả về sau khi đăng nhập
type LoginProfile struct {
	ID					int64 	`json:"id"`
	Username			string	`json:"username"`
	FullName			string	`json:"full_name"`
	MustChangePassword	bool	`json:"must_change_password"`
}


// Dữ liệu trả về khi đăng nhập thành công
type LoginResponse struct {
	AccessToken 	string			`json:"access_token"`
	TokenType		string			`json:"token_type"`
	ExpiresIn		int				`json:"expires_in"`
	User 			LoginProfile	`json:"user"`
}