package handlers

import (
	"fmt"
	"mini-library-api/api/helpers"
	"mini-library-api/api/middlewares"
	"mini-library-api/db/models"
	"mini-library-api/modules/rents"
	"mini-library-api/modules/users"
	"mini-library-api/pkg/constant"
	"mini-library-api/pkg/dtos"
	"mini-library-api/pkg/rajaongkir"
	"mini-library-api/pkg/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
)

type Rents struct {
	rents     rents.Service
	users     users.Service
	roService rajaongkir.Service
}

func parseRentID(ctx fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(ctx.Params("id"), 10, 64)
	return uint(id), err
}

func invalidRentID(ctx fiber.Ctx) error {
	return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
		Status:  "failed",
		Message: constant.ERR_INVALID_ID,
	})
}

func (r Rents) GetAll(ctx fiber.Ctx) error {
	pagination, err := helpers.ParsePagination(ctx, "courier")
	if err != nil {
		return helpers.WritePaginationError(ctx, err)
	}

	rentsData, err := r.rents.GetAll(ctx.Context(), pagination)
	if err != nil {
		if helpers.IsPaginationError(err) {
			return helpers.WritePaginationError(ctx, err)
		}
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "fetch rents failed",
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[[]rents.Rent]{
		Status:  "success",
		Message: "all rents",
		Data:    rentsData,
	})
}

func (r Rents) GetById(ctx fiber.Ctx) error {
	id, err := parseRentID(ctx)
	if err != nil {
		return invalidRentID(ctx)
	}

	rent, err := r.rents.GetByID(ctx.Context(), id)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	user, err := middlewares.GetUser(ctx)
	if err != nil {
		return ctx.Status(http.StatusUnauthorized).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: constant.ERR_INVALID_TOKEN,
		})
	}

	if user.Role != models.Admin && rent.UserID != uint(user.ID) {
		return ctx.Status(http.StatusForbidden).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "access denied",
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[rents.Rent]{
		Status:  "success",
		Message: "rent found",
		Data:    rent,
	})
}

func (r Rents) GetByUser(ctx fiber.Ctx) error {
	userID, err := middlewares.GetUserID(ctx)
	if err != nil {
		return ctx.Status(http.StatusUnauthorized).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: constant.ERR_INVALID_TOKEN,
		})
	}

	pagination, err := helpers.ParsePagination(ctx, "courier")
	if err != nil {
		return helpers.WritePaginationError(ctx, err)
	}

	rentsData, err := r.rents.GetByUser(ctx.Context(), uint(userID), pagination)
	if err != nil {
		if helpers.IsPaginationError(err) {
			return helpers.WritePaginationError(ctx, err)
		}
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[[]rents.Rent]{
		Status:  "success",
		Message: "user rents",
		Data:    rentsData,
	})
}

func (r Rents) Create(ctx fiber.Ctx) error {
	rentReq, ok := ctx.Locals("validatedBody").(*rents.RentRequest)
	if !ok {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "validation body is missing",
		})
	}

	userID, err := middlewares.GetUserID(ctx)
	if err != nil {
		return ctx.Status(http.StatusUnauthorized).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: constant.ERR_INVALID_TOKEN,
		})
	}

	user, err := r.users.GetProfile(ctx.Context(), uint(userID))
	fmt.Println(user.DistrictID)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	rentReq.UserId = uint(userID)
	rentReq.ReturnTime = time.Now().AddDate(0, 0, int(rentReq.Duration))

	fee, err := r.roService.GetDeliveryFee(rajaongkir.GetFeeRequest{
		Origin:      "3493",
		Destination: strconv.Itoa(int(user.DistrictID)),
		Courier:     rentReq.Courier,
	})
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	rentReq.Fee = fee

	if err := r.rents.Create(ctx.Context(), rentReq); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}
	return ctx.Status(http.StatusCreated).JSON(dtos.Response[any]{
		Status:  "success",
		Message: "rent created",
	})
}

func (r Rents) Update(ctx fiber.Ctx) error {
	id, err := parseRentID(ctx)
	if err != nil {
		return invalidRentID(ctx)
	}

	rentReq, ok := ctx.Locals("validatedBody").(*rents.UpdateRentRequest)
	if !ok {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "validation failed",
		})
	}

	rent, err := r.rents.Update(ctx.Context(), id, rentReq)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[rents.Rent]{
		Status:  "success",
		Message: "rent updated",
		Data:    rent,
	})
}

func (r Rents) Delete(ctx fiber.Ctx) error {
	id, err := parseRentID(ctx)
	if err != nil {
		return invalidRentID(ctx)
	}

	if err := r.rents.Delete(ctx.Context(), id); err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[any]{
		Status:  "success",
		Message: "rent deleted",
	})
}

func NewRents(rentService rents.Service, userService users.Service, roService rajaongkir.Service) Rents {
	return Rents{
		rents:     rentService,
		users:     userService,
		roService: roService,
	}
}
