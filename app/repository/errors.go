// Package repository berisi akses data ke MongoDB.
package repository

import "errors"

// Sentinel error menyembunyikan error milik driver dari lapisan di atasnya.
// Implementasi repository boleh membungkusnya dengan %w untuk menambah konteks.
var (
	ErrNotFound  = errors.New("data tidak ditemukan")
	ErrDuplicate = errors.New("data sudah ada")
	ErrInvalidID = errors.New("format id tidak valid")
)
