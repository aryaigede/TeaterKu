package service

import (
	"strings"

	"github.com/aryaigede/TeaterKu/helper"
)

// validateRoleChange menolak pengguna yang mengubah role-nya sendiri
// (RANCANGAN bagian 8). Tanpa aturan ini, admin terakhir bisa menurunkan
// dirinya menjadi user dan tidak ada lagi yang bisa mengelola aplikasi.
//
// Huruf besar dan kecil diabaikan karena id heksadesimal "6AD5" dan "6ad5"
// menunjuk user yang sama di MongoDB.
func validateRoleChange(actorID, targetID string) error {
	if strings.EqualFold(actorID, targetID) {
		return helper.Forbidden("tidak boleh mengubah role sendiri")
	}
	return nil
}
