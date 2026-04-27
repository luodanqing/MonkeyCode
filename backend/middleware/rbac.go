package middleware

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/samber/do"

	"github.com/chaitin/MonkeyCode/backend/consts"
	"github.com/chaitin/MonkeyCode/backend/domain"
)

type RBACMiddleware struct {
	roleUsecase domain.RoleUsecase
}

func NewRBACMiddleware(i *do.Injector) *RBACMiddleware {
	usecase := do.MustInvoke[domain.RoleUsecase](i)
	return &RBACMiddleware{
		roleUsecase: usecase,
	}
}

func RequireRole(roles ...consts.SystemRole) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			user := GetUser(c)
			if user == nil {
				return c.String(http.StatusUnauthorized, "Unauthorized")
			}

			userRoles, err := do.MustInvoke[domain.RoleUsecase](nil).GetRolesByUser(c.Request().Context(), user.ID)
			if err != nil {
				return c.String(http.StatusForbidden, "Forbidden")
			}

			for _, ur := range userRoles {
				for _, role := range roles {
					if string(ur.Name) == string(role) {
						return next(c)
					}
				}
			}

			return c.String(http.StatusForbidden, "Forbidden")
		}
	}
}

func RequirePermission(permissions ...consts.Permission) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			user := GetUser(c)
			if user == nil {
				return c.String(http.StatusUnauthorized, "Unauthorized")
			}

			ctx := c.Request().Context()
			userRoles, err := do.MustInvoke[domain.RoleUsecase](nil).GetRolesByUser(ctx, user.ID)
			if err != nil {
				return c.String(http.StatusForbidden, "Forbidden")
			}

			for _, role := range userRoles {
				for _, p := range role.Permissions {
					if p == "*" {
						return next(c)
					}
				}
			}

			for _, userRole := range userRoles {
				for _, up := range userRole.Permissions {
					for _, required := range permissions {
						if string(up) == string(required) {
							return next(c)
						}
					}
				}
			}

			return c.String(http.StatusForbidden, "Forbidden")
		}
	}
}

func (r *RBACMiddleware) HasRole(ctx echo.Context, userID uuid.UUID, roles ...consts.SystemRole) (bool, error) {
	userRoles, err := r.roleUsecase.GetRolesByUser(ctx.Request().Context(), userID)
	if err != nil {
		return false, err
	}

	for _, ur := range userRoles {
		for _, role := range roles {
			if string(ur.Name) == string(role) {
				return true, nil
			}
		}
	}
	return false, nil
}

func (r *RBACMiddleware) HasPermission(ctx echo.Context, userID uuid.UUID, permissions ...consts.Permission) (bool, error) {
	userRoles, err := r.roleUsecase.GetRolesByUser(ctx.Request().Context(), userID)
	if err != nil {
		return false, err
	}

	for _, role := range userRoles {
		for _, p := range role.Permissions {
			if p == "*" {
				return true, nil
			}
		}
	}

	for _, userRole := range userRoles {
		for _, up := range userRole.Permissions {
			for _, required := range permissions {
				if string(up) == string(required) {
					return true, nil
				}
			}
		}
	}

	return false, nil
}
