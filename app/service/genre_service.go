package service

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/helper"
)

// GenreService menerima request untuk fitur genre.
type GenreService struct {
	genres repository.GenreRepository
}

// NewGenreService membuat GenreService dengan akses data genre.
func NewGenreService(genres repository.GenreRepository) *GenreService {
	return &GenreService{genres: genres}
}

// List menangani GET /genres.
//
// @Summary Daftar genre
// @Tags genre
// @Produce json
// @Success 200 {object} model.SuccessResponse{data=[]model.Genre}
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /genres [get]
func (s *GenreService) List(c *fiber.Ctx) error {
	genres, err := s.genres.FindAll(c.UserContext())
	if err != nil {
		return err
	}
	if genres == nil {
		genres = []model.Genre{}
	}
	return helper.OK(c, "daftar genre berhasil diambil", genres)
}

// Create menangani POST /genres.
// TODO(T31b): validasi input (nama wajib diisi), simpan genre baru,
// kembalikan 201 + header Location, atau 409 CONFLICT bila nama ganda beda
// huruf besar-kecil (RANCANGAN bagian 5, 6.3, dan 8).
//
// @Summary Tambah genre (belum tersedia)
// @Tags genre
// @Produce json
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /genres [post]
func (s *GenreService) Create(*fiber.Ctx) error {
	return helper.NotImplemented()
}

// Replace menangani PUT /genres/:id.
// TODO(T31b): validasi nama baru, tangani 400 untuk id salah format, 404 bila
// genre tidak ditemukan, 409 CONFLICT bila nama ganda, serta sinkronkan
// movies.genre.name lewat UpdateMany (RANCANGAN bagian 5, 6.1, 6.3, dan 8).
//
// @Summary Ganti nama genre (belum tersedia)
// @Tags genre
// @Produce json
// @Param id path string true "Id genre" example(6ad56544b40373846866ed4a)
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /genres/{id} [put]
func (s *GenreService) Replace(*fiber.Ctx) error {
	return helper.NotImplemented()
}

// Delete menangani DELETE /genres/:id.
// TODO(T31b): tangani 400 untuk id salah format, 404 bila tidak ada, dan tolak
// 409 GENRE_IN_USE jika genre masih dipakai film (RANCANGAN bagian 5, 6.3, 8).
//
// @Summary Hapus genre (belum tersedia)
// @Tags genre
// @Produce json
// @Param id path string true "Id genre" example(6ad56544b40373846866ed4a)
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /genres/{id} [delete]
func (s *GenreService) Delete(*fiber.Ctx) error {
	return helper.NotImplemented()
}
