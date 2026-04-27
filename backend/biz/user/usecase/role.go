package usecase

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/samber/do"

	"github.com/chaitin/MonkeyCode/backend/consts"
	"github.com/chaitin/MonkeyCode/backend/domain"
	"github.com/chaitin/MonkeyCode/backend/errcode"
)

type RoleUsecase struct {
	roleRepo domain.RoleRepo
	bindingRepo domain.UserRoleBindingRepo
	logger *slog.Logger
}

func NewRoleUsecase(i *do.Injector) (domain.RoleUsecase, error) {
	return &RoleUsecase{
		roleRepo:    do.MustInvoke[domain.RoleRepo](i),
		bindingRepo: do.MustInvoke[domain.UserRoleBindingRepo](i),
		logger:      do.MustInvoke[*slog.Logger](i).With("module", "usecase.role"),
	}, nil
}

func (u *RoleUsecase) CreateRole(ctx context.Context, name, description string, permissions []string) (*domain.Role, error) {
	if name == "" {
		return nil, errcode.ErrInvalidRoleName
	}
	if name == string(consts.RoleSuperAdmin) {
		return nil, errcode.ErrCannotCreateSuperAdminRole
	}

	existing, err := u.roleRepo.GetByName(ctx, name)
	if err == nil && existing != nil {
		return nil, errcode.ErrRoleAlreadyExists
	}

	role := &domain.Role{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		Permissions: permissions,
	}

	if err := u.roleRepo.Create(ctx, role); err != nil {
		u.logger.ErrorContext(ctx, "create role failed", "error", err, "name", name)
		return nil, errcode.ErrDatabaseOperation.Wrap(err)
	}

	return role, nil
}

func (u *RoleUsecase) GetRole(ctx context.Context, roleID uuid.UUID) (*domain.Role, error) {
	role, err := u.roleRepo.Get(ctx, roleID)
	if err != nil {
		return nil, errcode.ErrRoleNotFound.Wrap(err)
	}
	return role, nil
}

func (u *RoleUsecase) UpdateRole(ctx context.Context, roleID uuid.UUID, name, description string, permissions []string) error {
	role, err := u.roleRepo.Get(ctx, roleID)
	if err != nil {
		return errcode.ErrRoleNotFound.Wrap(err)
	}

	if role.Name == string(consts.RoleSuperAdmin) {
		return errcode.ErrCannotModifySuperAdminRole
	}

	if name != "" && name != role.Name {
		existing, err := u.roleRepo.GetByName(ctx, name)
		if err == nil && existing != nil && existing.ID != roleID {
			return errcode.ErrRoleAlreadyExists
		}
	}

	if err := u.roleRepo.Update(ctx, roleID, name, description, permissions); err != nil {
		u.logger.ErrorContext(ctx, "update role failed", "error", err, "role_id", roleID)
		return errcode.ErrDatabaseOperation.Wrap(err)
	}

	return nil
}

func (u *RoleUsecase) DeleteRole(ctx context.Context, roleID uuid.UUID) error {
	role, err := u.roleRepo.Get(ctx, roleID)
	if err != nil {
		return errcode.ErrRoleNotFound.Wrap(err)
	}

	if role.Name == string(consts.RoleSuperAdmin) {
		return errcode.ErrCannotDeleteSuperAdminRole
	}

	if err := u.roleRepo.Delete(ctx, roleID); err != nil {
		u.logger.ErrorContext(ctx, "delete role failed", "error", err, "role_id", roleID)
		return errcode.ErrDatabaseOperation.Wrap(err)
	}

	return nil
}

func (u *RoleUsecase) ListRoles(ctx context.Context) ([]*domain.Role, error) {
	roles, err := u.roleRepo.List(ctx)
	if err != nil {
		return nil, errcode.ErrDatabaseQuery.Wrap(err)
	}
	return roles, nil
}

func (u *RoleUsecase) AssignRolesToUser(ctx context.Context, userID uuid.UUID, roleIDs []uuid.UUID) error {
	if err := u.bindingRepo.DeleteByUser(ctx, userID); err != nil {
		return errcode.ErrDatabaseOperation.Wrap(fmt.Errorf("delete existing bindings failed: %w", err))
	}

	for _, roleID := range roleIDs {
		binding := &domain.UserRoleBinding{
			ID:     uuid.New(),
			UserID: userID,
			RoleID: roleID,
		}
		if err := u.bindingRepo.Create(ctx, binding); err != nil {
			u.logger.ErrorContext(ctx, "create role binding failed", "error", err, "user_id", userID, "role_id", roleID)
			return errcode.ErrDatabaseOperation.Wrap(err)
		}
	}

	return nil
}

func (u *RoleUsecase) GetRolesByUser(ctx context.Context, userID uuid.UUID) ([]*domain.Role, error) {
	return u.bindingRepo.GetRolesByUser(ctx, userID)
}

func (u *RoleUsecase) HasPermission(ctx context.Context, userID uuid.UUID, permission string) (bool, error) {
	roles, err := u.bindingRepo.GetRolesByUser(ctx, userID)
	if err != nil {
		return false, err
	}
	for _, role := range roles {
		for _, p := range role.Permissions {
			if p == permission || p == "*" {
				return true, nil
			}
		}
	}
	return false, nil
}
