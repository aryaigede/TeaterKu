package helper

// Daftar permission (RANCANGAN bagian 3). Route memeriksa permission,
// bukan nama role, supaya role baru cukup ditambah sebagai data.
const (
	PermGenreManage        = "genre:manage"
	PermMovieManage        = "movie:manage"
	PermStudioManage       = "studio:manage"
	PermShowtimeManage     = "showtime:manage"
	PermReservationReadAny = "reservation:read:any"
	PermReportRead         = "report:read"
	PermUserList           = "user:list"
	PermRoleAssign         = "role:assign"
)

// Authorizer menjawab pertanyaan "apakah role ini punya permission itu?".
// Isinya dibaca dari koleksi roles saat aplikasi menyala, lalu hanya dibaca
// (tidak diubah), sehingga aman dipakai banyak request sekaligus.
type Authorizer struct {
	permissions map[string]map[string]struct{}
}

// NewAuthorizer membuat Authorizer dari peta role ke daftar permission-nya.
// Datanya disalin supaya perubahan peta asli tidak memengaruhi Authorizer.
func NewAuthorizer(rolePermissions map[string][]string) *Authorizer {
	permissions := make(map[string]map[string]struct{}, len(rolePermissions))
	for role, list := range rolePermissions {
		set := make(map[string]struct{}, len(list))
		for _, permission := range list {
			set[permission] = struct{}{}
		}
		permissions[role] = set
	}
	return &Authorizer{permissions: permissions}
}

// Can mengembalikan true hanya jika role dikenal dan memang punya permission
// itu. Role atau permission yang tidak dikenal selalu ditolak.
func (a *Authorizer) Can(role, permission string) bool {
	_, ok := a.permissions[role][permission]
	return ok
}
