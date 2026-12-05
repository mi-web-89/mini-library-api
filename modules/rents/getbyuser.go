package rents

import (
	"context"
	"mini-library-api/pkg/utils"

	"gorm.io/gorm"
)

type getbyuser struct {
	repository *gorm.DB
}

func (g getbyuser) GetByUser(ctx context.Context, userId uint, pagination utils.Pagination) ([]Rent, error) {
	rents := []Rent{}

	if err := g.repository.
		WithContext(ctx).
		Scopes(utils.Paginate(&rents, &pagination, g.repository)).
		Preload("User").
		Preload("Book").
		Preload("Book.Category").
		Where("user_id = ?", userId).
		Find(&rents).Error; err != nil {
		return nil, err
	}

	return rents, nil
}
