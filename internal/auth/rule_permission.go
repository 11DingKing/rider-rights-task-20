package auth

func RuleManagerRoles() []Role {
	return []Role{
		RoleAdmin,
		RoleProsecutor,
		RoleCounselor,
	}
}

func CanManageRules(user User) bool {
	return RequireRole(user, RuleManagerRoles()...) == nil
}
