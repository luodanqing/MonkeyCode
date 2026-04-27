package v1

import (
	"log/slog"

	"github.com/GoYoko/web"
	"github.com/google/uuid"
	"github.com/samber/do"

	"github.com/chaitin/MonkeyCode/backend/config"
	"github.com/chaitin/MonkeyCode/backend/domain"
	"github.com/chaitin/MonkeyCode/backend/errcode"
)

type RoleHandler struct {
	config *config.Config
	logger *slog.Logger
	usecase domain.RoleUsecase
}

func NewRoleHandler(i *do.Injector) (*RoleHandler, error) {
	cfg := do.MustInvoke[*config.Config](i)
	logger := do.MustInvoke[*slog.Logger](i)
	usecase := do.MustInvoke[domain.RoleUsecase](i)

	h := &RoleHandler{
		config:  cfg,
		logger:  logger.With("module", "role.handler"),
		usecase: usecase,
	}

	w := do.MustInvoke[*web.Web](i)
	admin := w.Group("/api/v1/admin/roles")

	admin.GET("", web.BaseHandler(h.ListRoles))
	admin.GET("/:id", web.BaseHandler(h.GetRole))
	admin.POST("", web.BindHandler(h.CreateRole))
	admin.PUT("/:id", web.BindHandler(h.UpdateRole))
	admin.DELETE("/:id", web.BaseHandler(h.DeleteRole))

	return h, nil
}

func (h *RoleHandler) ListRoles(c *web.Context) error {
	roles, err := h.usecase.ListRoles(c.Request().Context())
	if err != nil {
		return errcode.ErrDatabaseQuery.Wrap(err)
	}
	return c.Success(roles)
}

func (h *RoleHandler) GetRole(c *web.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return errcode.ErrInvalidParameter.Wrap(err)
	}

	role, err := h.usecase.GetRole(c.Request().Context(), id)
	if err != nil {
		return errcode.ErrRoleNotFound.Wrap(err)
	}
	return c.Success(role)
}

type CreateRoleReq struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

func (h *RoleHandler) CreateRole(c *web.Context, req CreateRoleReq) error {
	role, err := h.usecase.CreateRole(c.Request().Context(), req.Name, req.Description, req.Permissions)
	if err != nil {
		return err
	}
	return c.Success(role)
}

func (h *RoleHandler) UpdateRole(c *web.Context, req CreateRoleReq) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return errcode.ErrInvalidParameter.Wrap(err)
	}

	err = h.usecase.UpdateRole(c.Request().Context(), id, req.Name, req.Description, req.Permissions)
	if err != nil {
		return err
	}
	return c.Success(nil)
}

func (h *RoleHandler) DeleteRole(c *web.Context) error {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return errcode.ErrInvalidParameter.Wrap(err)
	}

	err = h.usecase.DeleteRole(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.Success(nil)
}
