package auth

import "testing"

func TestCounselorCannotManageDispatchRules(t *testing.T) {
	user := User{ID: "counselor-1", Role: RoleCounselor}
	if CanManageRules(user) {
		t.Fatal("counselor was allowed to manage dispatch rules")
	}
	if !CanManageRules(User{ID: "prosecutor-1", Role: RoleProsecutor}) {
		t.Fatal("prosecutor lost dispatch rule permission")
	}
}
