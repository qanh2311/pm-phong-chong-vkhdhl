package models

type Role struct {
	ID          int64    `json:"id"`
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Description *string  `json:"description,omitempty"`
	IsSystem    bool     `json:"is_system"`
	IsActive    bool     `json:"is_active"`
	Permissions []Permission `json:"permissions"`
}

type Permission struct {
	ID          int64   `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Module      string  `json:"module"`
	Description *string `json:"description,omitempty"`
}

type RoleRequest struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	IsActive    *bool   `json:"is_active"`
	PermissionIDs []int64 `json:"permission_ids"`
}
