package http

import (
	"service-alat-berat/internal/domain"
	"service-alat-berat/internal/usecase"
)

type userInput struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Password string `json:"password"`
	RoleID   int64  `json:"roleId"`
	Active   bool   `json:"active"`
}

type roleInput struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Permissions []domain.Permission `json:"permissions"`
}

// userDTO sengaja tidak memuat hash password.
type userDTO struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	RoleID   int64  `json:"roleId"`
	RoleName string `json:"roleName"`
	Active   bool   `json:"active"`
}

type roleDTO struct {
	ID          int64               `json:"id"`
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Permissions []domain.Permission `json:"permissions"`
	IsSystem    bool                `json:"isSystem"`
}

type meDTO struct {
	userDTO
	Permissions []domain.Permission `json:"permissions"`
}

func toUser(u usecase.UserWithRole) userDTO {
	return userDTO{u.User.ID, u.User.Name, u.User.Username, u.Role.ID, u.Role.Name, u.User.Active}
}

func toRole(r domain.Role) roleDTO {
	return roleDTO{r.ID, r.Name, r.Description, nonNil(r.Permissions), r.IsSystem}
}

func toMe(a usecase.Actor) meDTO {
	return meDTO{toUser(usecase.UserWithRole{User: a.User, Role: a.Role}), nonNil(a.Role.Permissions)}
}

func nonNil(p []domain.Permission) []domain.Permission {
	if p == nil {
		return []domain.Permission{}
	}
	return p
}
