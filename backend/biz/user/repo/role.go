package repo

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/samber/do"

	"github.com/chaitin/MonkeyCode/backend/db"
	"github.com/chaitin/MonkeyCode/backend/db/role"
	"github.com/chaitin/MonkeyCode/backend/domain"
)

type roleRepo struct {
	db     *db.Client
	logger *slog.Logger
}

func NewRoleRepo(i *do.Injector) (domain.RoleRepo, error) {
	return &roleRepo{
		db:     do.MustInvoke[*db.Client](i),
		logger: do.MustInvoke[*slog.Logger](i).With("module", "repo.role"),
	}, nil
}

func (r *roleRepo) Create(ctx context.Context, dRole *domain.Role) error {
	role, err := r.db.Role.Create().
		SetID(dRole.ID).
		SetName(dRole.Name).
		SetDescription(dRole.Description).
		SetPermissions(dRole.Permissions).
		Save(ctx)
	if err != nil {
		return err
	}
	dRole.ID = role.ID
	return nil
}

func (r *roleRepo) Get(ctx context.Context, roleID uuid.UUID) (*domain.Role, error) {
	role, err := r.db.Role.Get(ctx, roleID)
	if err != nil {
		return nil, err
	}
	return r.toDomain(role), nil
}

func (r *roleRepo) Update(ctx context.Context, roleID uuid.UUID, name, description string, permissions []string) error {
	update := r.db.Role.UpdateOneID(roleID)
	if name != "" {
		update = update.SetName(name)
	}
	if description != "" {
		update = update.SetDescription(description)
	}
	if permissions != nil {
		update = update.SetPermissions(permissions)
	}
	return update.Exec(ctx)
}

func (r *roleRepo) Delete(ctx context.Context, roleID uuid.UUID) error {
	return r.db.Role.DeleteOneID(roleID).Exec(ctx)
}

func (r *roleRepo) List(ctx context.Context) ([]*domain.Role, error) {
	roles, err := r.db.Role.Query().All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*domain.Role, len(roles))
	for i, role := range roles {
		result[i] = r.toDomain(role)
	}
	return result, nil
}

func (r *roleRepo) GetByName(ctx context.Context, name string) (*domain.Role, error) {
	role, err := r.db.Role.Query().Where(role.NameEQ(name)).First(ctx)
	if err != nil {
		return nil, err
	}
	return r.toDomain(role), nil
}

func (r *roleRepo) toDomain(role *db.Role) *domain.Role {
	if role == nil {
		return nil
	}
	return &domain.Role{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: role.Permissions,
		CreatedAt:   role.CreatedAt.Unix(),
		UpdatedAt:   role.UpdatedAt.Unix(),
	}
}
