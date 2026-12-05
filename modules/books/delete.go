package books

import (
	"context"

	"gorm.io/gorm"
)

type deleteBook struct {
	repository *gorm.DB
	get
}

func (d deleteBook) Delete(ctx context.Context, id uint) error {
	book, err := d.get.GetByID(ctx, id)

	if err != nil {
		return err
	}

	// soft delete
	if err := d.repository.WithContext(ctx).
		Delete(&book).Error; err != nil {
		return err
	}

	return nil

}
