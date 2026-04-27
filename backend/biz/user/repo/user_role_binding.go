package repo

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/samber/do"

	"github.com/chaitin/MonkeyCode/backend/db"
	"github.com/chaitin/MonkeyCode/backend/db/userrolebinding"
	"github.com/chaitin/MonkeyCode/backend/domain"
)

type userRoleBindingRepo struct {
	db     *db.Client
	logger *slog.Logger
}

func NewUserRoleBindingRepo(i *do.Injector) (domain.UserRoleBindingRepo, error) {
	return &userRoleBindingRepo{
		db:     do.MustInvoke[*db.Client](i),
		logger: do.MustInvoke[*slog.Logger](i).With("module", "repo.user_role_binding"),
	}, nil
}

func (r *userRoleBindingRepo) Create(ctx context.Context, binding *domain.UserRoleBinding) error {
	b, err := r.db.UserRoleBinding.Create().
		SetID(binding.ID).
		SetUserID(binding.UserID).
		SetRoleID(binding.RoleID).
		Save(ctx)
	if err != nil {
		return err
	}
	binding.ID = b.ID
	return nil
}

func (r *userRoleBindingRepo) DeleteByUser(ctx context.Context, userID uuid.UUID) error {
	bindings, err := r.db.UserRoleBinding.Query().
		Where(userrolebinding.UserIDEQ(userID)).
		All(ctx)
	if err != nil {
		return err
	}
	ids := make([]uuid.UUID, len(bindings))
	for i, b := range bindings {
		ids[i] = b.ID
	}
	_, err = r.db.UserRoleBinding.Delete().Where(userrolebinding.IDIn(ids...)).Exec(ctx)
	return err
}

func (r *userRoleBindingRepo) GetRolesByUser(ctx context.Context, userID uuid.UUID) ([]*domain.Role, error) {
	bindings, err := r.db.UserRoleBinding.Query().
		Where(userrolebinding.UserIDEQ(userID)).
		WithRole().
		All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*domain.Role, len(bindings))
	for i, b := range bindings {
		if b.Edges.Role != nil {
			result[i] = &domain.Role{
				ID:          b.Edges.Role.ID,
				Name:        b.Edges.Role.Name,
				Description: b.Edges.Role.Description,
				Permissions: b.Edges.Role.Permissions,
				CreatedAt:   b.Edges.Role.CreatedAt.Unix(),
				UpdatedAt:   b.Edges.Role.UpdatedAt.Unix(),
			}
		}
	}
	return result, nil
}

func (r *userRoleBindingRepo) GetUsersByRole(ctx context.Context, roleID uuid.UUID) ([]*domain.User, error) {
	bindings, err := r.db.UserRoleBinding.Query().
		Where(userrolebinding.RoleIDEQ(roleID)).
		WithUser().
		All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*domain.User, len(bindings))
	for i, b := range bindings {
		if b.Edges.User != nil {
			result[i] = &domain.User{
				ID:        b.Edges.User.ID,
				Name:      b.Edges.User.Name,
				AvatarURL: b.Edges.User.AvatarURL,
				Email:     b.Edges.User.Email,
				Role:      b.Edges.User.Role,
				Status:    b.Edges.User.Status,
				IsBlocked: b.Edges.User.IsBlocked,
			}
		}
	}
	return result, nil
}
