package domain

import (
	"context"

	"github.com/google/uuid"
)

type RoleRepo interface {
	Create(ctx context.Context, role *Role) error
	Get(ctx context.Context, roleID uuid.UUID) (*Role, error)
	Update(ctx context.Context, roleID uuid.UUID, name, description string, permissions []string) error
	Delete(ctx context.Context, roleID uuid.UUID) error
	List(ctx context.Context) ([]*Role, error)
	GetByName(ctx context.Context, name string) (*Role, error)
}

type RoleUsecase interface {
	CreateRole(ctx context.Context, name, description string, permissions []string) (*Role, error)
	GetRole(ctx context.Context, roleID uuid.UUID) (*Role, error)
	UpdateRole(ctx context.Context, roleID uuid.UUID, name, description string, permissions []string) error
	DeleteRole(ctx context.Context, roleID uuid.UUID) error
	ListRoles(ctx context.Context) ([]*Role, error)
	AssignRolesToUser(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID) error
	GetRolesByUser(ctx context.Context, userID uuid.UUID) ([]*Role, error)
	HasPermission(ctx context.Context, userID uuid.UUID, permission string) (bool, error)
}

type UserRoleBindingRepo interface {
	Create(ctx context.Context, binding *UserRoleBinding) error
	DeleteByUser(ctx context.Context, userID uuid.UUID) error
	GetRolesByUser(ctx context.Context, userID uuid.UUID) ([]*Role, error)
	GetUsersByRole(ctx context.Context, roleID uuid.UUID) ([]*User, error)
}

type Role struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Permissions []string  `json:"permissions"`
	CreatedAt   int64     `json:"created_at"`
	UpdatedAt   int64     `json:"updated_at"`
}

type UserRoleBinding struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	RoleID    uuid.UUID `json:"role_id"`
	CreatedAt int64     `json:"created_at"`
}
