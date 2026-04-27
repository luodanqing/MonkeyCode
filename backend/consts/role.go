package consts

type SystemRole string

const (
	RoleSuperAdmin SystemRole = "super_admin"
	RoleAdmin      SystemRole = "admin"
	RoleDeveloper  SystemRole = "developer"
	RoleUser       SystemRole = "user"
)

var DefaultRoles = []SystemRole{RoleSuperAdmin, RoleAdmin, RoleDeveloper, RoleUser}

type Permission string

const (
	PermissionUserRead    Permission = "user:read"
	PermissionUserWrite   Permission = "user:write"
	PermissionUserDelete  Permission = "user:delete"
	PermissionUserBlock   Permission = "user:block"
	PermissionRoleRead    Permission = "role:read"
	PermissionRoleWrite   Permission = "role:write"
	PermissionRoleDelete  Permission = "role:delete"
	PermissionProjectRead Permission = "project:read"
	PermissionProjectWrite Permission = "project:write"
	PermissionProjectDelete Permission = "project:delete"
)

var RolePermissions = map[SystemRole][]Permission{
	RoleSuperAdmin: {
		"*",
	},
	RoleAdmin: {
		PermissionUserRead,
		PermissionUserWrite,
		PermissionUserBlock,
		PermissionRoleRead,
		PermissionProjectRead,
		PermissionProjectWrite,
	},
	RoleDeveloper: {
		PermissionProjectRead,
		PermissionProjectWrite,
	},
	RoleUser: {
		PermissionProjectRead,
	},
}
