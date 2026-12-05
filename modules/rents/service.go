package rents

import (
	"context"
	"mini-library-api/pkg/utils"

	"gorm.io/gorm"
)

type Service interface {
	GetAll(ctx context.Context, pagination utils.Pagination) ([]Rent, error)
	GetByID(ctx context.Context, id uint) (Rent, error)
	GetByUser(ctx context.Context, userId uint, pagination utils.Pagination) ([]Rent, error)
	Create(ctx context.Context, rentReq *RentRequest) error
	Update(ctx context.Context, id uint, rentReq *UpdateRentRequest) (Rent, error)
	Delete(ctx context.Context, id uint) error
}

type service struct {
	getall
	get
	getbyuser
	create
	update
	deleteRent
}

var _ Service = (*service)(nil)

func New(repository *gorm.DB) Service {
	return service{
		getall:     getall{repository: repository},
		get:        get{repository: repository},
		getbyuser:  getbyuser{repository: repository},
		create:     create{repository: repository},
		update:     update{repository: repository, get: get{repository: repository}},
		deleteRent: deleteRent{repository: repository, get: get{repository: repository}},
	}
}
