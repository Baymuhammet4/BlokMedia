package request

import "blok/internal/domain"

type RegisterUser struct {
	Username  string `json:"username"`
	UserPhoto string `json:"user_photo"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

func (r RegisterUser) ToDomain() domain.User {
	return domain.User{
		Username:  r.Username,
		UserPhoto: r.UserPhoto,
		Email:     r.Email,
		Password:  r.Password,
	}
}

type LoginUser struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (l LoginUser) ToDomain() domain.User {
	return domain.User{
		Username: l.Username,
		Password: l.Password,
	}
}

type UpdateUser struct {
	Username    string `json:"username"`
	UserPhoto   string `json:"user_photo"`
	Email       string `json:"email"`
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (r UpdateUser) ToDomain() domain.User {
	return domain.User{
		Username:    r.Username,
		UserPhoto:   r.UserPhoto,
		Email:       r.Email,
		NewPassword: r.NewPassword,
		OldPassword: r.OldPassword,
	}
}
