package helpers

import (
	"errors"
	"mini-library-api/pkg/dtos"
	"mini-library-api/pkg/utils"
	"net/http"

	"github.com/gofiber/fiber/v3"
)

// ParsePagination membaca dan memvalidasi query pagination dari request.
// keyword adalah nama kolom yang dipakai untuk pencarian.
func ParsePagination(ctx fiber.Ctx, keyword string) (utils.Pagination, error) {
	return utils.ParsePagination(
		ctx.Query("page"),
		ctx.Query("limit"),
		ctx.Query("sort"),
		ctx.Query("search"),
		keyword,
	)
}

// IsPaginationError melaporkan apakah err berasal dari validasi pagination.
func IsPaginationError(err error) bool {
	return errors.Is(err, utils.ErrInvalidPage) ||
		errors.Is(err, utils.ErrInvalidLimit) ||
		errors.Is(err, utils.ErrInvalidSort) ||
		errors.Is(err, utils.ErrInvalidSearchColumn)
}

// WritePaginationError mengirim respons 400 untuk error validasi pagination.
func WritePaginationError(ctx fiber.Ctx, err error) error {
	return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
		Status:  "failed",
		Message: err.Error(),
	})
}
