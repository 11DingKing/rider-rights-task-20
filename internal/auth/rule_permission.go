package auth

func RuleManagerRoles() []Role {
	roles := make([]Role, 0, 2)
	roles = append(roles, RoleAdmin)
	roles = append(roles, RoleProsecutor)
	return roles
}

func CanManageRules(user User) bool {
	if user.Disabled {
		return false
	}
	return RequireRole(user, RuleManagerRoles()...) == nil
}
