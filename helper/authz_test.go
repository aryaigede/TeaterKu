package helper

import "testing"

func TestAuthorizerCan(t *testing.T) {
	roles := map[string][]string{
		"admin": {PermMovieManage, PermGenreManage},
		"user":  {},
	}
	a := NewAuthorizer(roles)

	tests := []struct {
		name, role, permission string
		want                   bool
	}{
		{"admin punya movie:manage", "admin", PermMovieManage, true},
		{"admin punya genre:manage", "admin", PermGenreManage, true},
		{"admin tidak punya report:read di data ini", "admin", PermReportRead, false},
		{"user tanpa permission", "user", PermMovieManage, false},
		{"role tidak dikenal", "hantu", PermMovieManage, false},
		{"permission tidak dikenal", "admin", "film:terbang", false},
		{"role kosong", "", PermMovieManage, false},
		{"permission kosong", "admin", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := a.Can(tt.role, tt.permission); got != tt.want {
				t.Errorf("Can(%q, %q) = %v, want %v", tt.role, tt.permission, got, tt.want)
			}
		})
	}
}

func TestAuthorizerTidakTerpengaruhPerubahanDataAsal(t *testing.T) {
	roles := map[string][]string{"user": {}}
	a := NewAuthorizer(roles)
	roles["user"] = append(roles["user"], PermMovieManage)
	roles["admin"] = []string{PermMovieManage}

	if a.Can("user", PermMovieManage) || a.Can("admin", PermMovieManage) {
		t.Error("perubahan peta asli tidak boleh memengaruhi Authorizer")
	}
}
