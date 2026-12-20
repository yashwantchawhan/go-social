package store

const (
	RoleUserLevel      = 10
	RoleModeratorLevel = 20
	RoleAdminLevel     = 30
)

type Role struct {
	ID    int64
	Name  string
	Level int
}

func validRoleLevel(level int) bool {
	switch level {
	case RoleUserLevel,
		RoleModeratorLevel,
		RoleAdminLevel:
		return true
	default:
		return false
	}
}

func (r Role) HasAtLeast(required int) bool {
	return validRoleLevel(r.Level) &&
		validRoleLevel(required) &&
		r.Level >= required
}
