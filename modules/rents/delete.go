package rents

import (
	"context"
	"errors"
	"mini-library-api/db/models"

	"gorm.io/gorm"
)

type deleteRent struct {
	repository *gorm.DB
	get
}

func (d deleteRent) Delete(ctx context.Context, id uint) error {
	rent, err := d.get.GetByID(ctx, id)

	if err != nil {
		return err
	}

	isValidStatus := rent.Status == string(models.Returned) || rent.Status == string(models.Cancelled)

	if !isValidStatus {
		return errors.New("rent status must be returned or cancelled")
	}

	if err := d.repository.WithContext(ctx).Delete(&rent).Error; err != nil {
		return err
	}

	return nil
}
