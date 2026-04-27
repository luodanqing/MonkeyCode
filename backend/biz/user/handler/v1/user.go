package v1

import (
	"log/slog"

	"github.com/GoYoko/web"
	"github.com/google/uuid"
	"github.com/samber/do"

	"github.com/chaitin/MonkeyCode/backend/config"
	"github.com/chaitin/MonkeyCode/backend/domain"
	"github.com/chaitin/MonkeyCode/backend/errcode"
	"github.com/chaitin/MonkeyCode/backend/middleware"
	"github.com/chaitin/MonkeyCode/backend/pkg/crypto"
)

type UserHandler struct {
	config      *config.Config
	logger      *slog.Logger
	usecase     domain.UserUsecase
	roleUsecase domain.RoleUsecase
}

func NewUserHandler(i *do.Injector) (*UserHandler, error) {
	cfg := do.MustInvoke[*config.Config](i)
	logger := do.MustInvoke[*slog.Logger](i)
	usecase := do.MustInvoke[domain.UserUsecase](i)
	roleUsecase := do.MustInvoke[domain.RoleUsecase](i)
	auth := do.MustInvoke[*middleware.AuthMiddleware](i)

	h := &UserHandler{
		config:      cfg,
		logger:      logger.With("module", "user.handler"),
		usecase:     usecase,
		roleUsecase: roleUsecase,
	}

	w := do.MustInvoke[*web.Web](i)
	admin := w.Group("/api/v1/admin/users")

	admin.GET("", web.BindHandler(h.ListUsers))
	admin.GET("/:id", web.BaseHandler(h.GetUser))
	admin.POST("", web.BindHandler(h.CreateUser))
	admin.PUT("/:id", web.BindHandler(h.UpdateUser))
	admin.DELETE("/:id", web.BaseHandler(h.DeleteUser))
	admin.POST("/:id/block", web.BaseHandler(h.BlockUser))
	admin.POST("/:id/unblock", web.BaseHandler(h.UnblockUser))
	admin.POST("/:id/reset-password", web.BaseHandler(h.ResetUserPassword))
	admin.POST("/:id/roles", web.BindHandler(h.AssignRoles))

	user := w.Group("/api/v1/user")
	user.PUT("/profile", web.BindHandler(h.UpdateProfile), auth.Check())
	user.GET("/profile", web.BaseHandler(h.GetProfile), auth.Check())
	user.GET("/roles", web.BaseHandler(h.GetMyRoles), auth.Check())

	return h, nil
}

type ListUsersReq struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	Keyword  string `query:"keyword"`
	Status   string `query:"status"`
}

func (h *UserHandler) ListUsers(c *web.Context, req ListUsersReq) error {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}
	return c.Success(nil)
}

func (h *UserHandler) GetUser(c *web.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return errcode.ErrInvalidParameter.Wrap(err)
	}

	user, err := h.usecase.Get(c.Request().Context(), id)
	if err != nil {
		return errcode.ErrUserNotFound.Wrap(err)
	}

	roles, _ := h.roleUsecase.GetRolesByUser(c.Request().Context(), id)

	return c.Success(map[string]interface{}{
		"user":  user,
		"roles": roles,
	})
}

type CreateUserReq struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (h *UserHandler) CreateUser(c *web.Context, req CreateUserReq) error {
	if len(req.Password) < 8 {
		return errcode.ErrPasswordLength
	}

	_, err := crypto.HashPassword(req.Password)
	if err != nil {
		return errcode.ErrPasswordHashFailed.Wrap(err)
	}

	return c.Success(nil)
}

type UpdateUserReq struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url"`
	Role      string `json:"role"`
}

func (h *UserHandler) UpdateUser(c *web.Context, req UpdateUserReq) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return errcode.ErrInvalidParameter.Wrap(err)
	}

	_, err = h.usecase.Update(c.Request().Context(), id, req.AvatarURL, domain.UpdateUserReq{Name: req.Name})
	if err != nil {
		return errcode.ErrDatabaseOperation.Wrap(err)
	}
	return c.Success(nil)
}

func (h *UserHandler) DeleteUser(c *web.Context) error {
	idStr := c.Param("id")
	_, err := uuid.Parse(idStr)
	if err != nil {
		return errcode.ErrInvalidParameter.Wrap(err)
	}
	return c.Success(nil)
}

func (h *UserHandler) BlockUser(c *web.Context) error {
	idStr := c.Param("id")
	_, err := uuid.Parse(idStr)
	if err != nil {
		return errcode.ErrInvalidParameter.Wrap(err)
	}
	return c.Success(nil)
}

func (h *UserHandler) UnblockUser(c *web.Context) error {
	idStr := c.Param("id")
	_, err := uuid.Parse(idStr)
	if err != nil {
		return errcode.ErrInvalidParameter.Wrap(err)
	}
	return c.Success(nil)
}

func (h *UserHandler) ResetUserPassword(c *web.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return errcode.ErrInvalidParameter.Wrap(err)
	}

	newPassword := "123456"
	_, err = crypto.HashPassword(newPassword)
	if err != nil {
		return errcode.ErrPasswordHashFailed.Wrap(err)
	}

	err = h.usecase.ChangePassword(c.Request().Context(), id, &domain.ChangePasswordReq{NewPassword: newPassword}, true)
	if err != nil {
		return errcode.ErrDatabaseOperation.Wrap(err)
	}

	return c.Success(map[string]string{"password": newPassword})
}

type AssignRolesReq struct {
	RoleIDs []string `json:"role_ids"`
}

func (h *UserHandler) AssignRoles(c *web.Context, req AssignRolesReq) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return errcode.ErrInvalidParameter.Wrap(err)
	}

	roleIDs := make([]uuid.UUID, 0, len(req.RoleIDs))
	for _, rid := range req.RoleIDs {
		r, err := uuid.Parse(rid)
		if err != nil {
			return errcode.ErrInvalidParameter.Wrap(err)
		}
		roleIDs = append(roleIDs, r)
	}

	if err := h.roleUsecase.AssignRolesToUser(c.Request().Context(), id, roleIDs); err != nil {
		return errcode.ErrDatabaseOperation.Wrap(err)
	}

	return c.Success(nil)
}

func (h *UserHandler) UpdateProfile(c *web.Context, req UpdateUserReq) error {
	user := middleware.GetUser(c)
	if user == nil {
		return errcode.ErrUnauthorized
	}

	updated, err := h.usecase.Update(c.Request().Context(), user.ID, req.AvatarURL, domain.UpdateUserReq{Name: req.Name})
	if err != nil {
		return errcode.ErrDatabaseOperation.Wrap(err)
	}

	return c.Success(updated)
}

func (h *UserHandler) GetProfile(c *web.Context) error {
	user := middleware.GetUser(c)
	if user == nil {
		return errcode.ErrUnauthorized
	}

	profile, err := h.usecase.Get(c.Request().Context(), user.ID)
	if err != nil {
		return errcode.ErrDatabaseOperation.Wrap(err)
	}

	roles, _ := h.roleUsecase.GetRolesByUser(c.Request().Context(), user.ID)

	return c.Success(map[string]interface{}{
		"user":  profile,
		"roles": roles,
	})
}

func (h *UserHandler) GetMyRoles(c *web.Context) error {
	user := middleware.GetUser(c)
	if user == nil {
		return errcode.ErrUnauthorized
	}

	roles, err := h.roleUsecase.GetRolesByUser(c.Request().Context(), user.ID)
	if err != nil {
		return errcode.ErrDatabaseOperation.Wrap(err)
	}

	return c.Success(roles)
}
