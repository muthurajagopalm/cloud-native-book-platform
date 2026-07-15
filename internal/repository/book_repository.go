package repository

import (
	"github.com/muthu/cloud-native-book-platform/internal/model"
	"gorm.io/gorm"
)

type BookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) *BookRepository {
	return &BookRepository{
		db: db,
	}
}

func (r *BookRepository) Create(book *model.Book) error {
	return r.db.Create(book).Error
}

func (r *BookRepository) GetAll() ([]model.Book, error) {
	var books []model.Book

	err := r.db.Find(&books).Error

	return books, err
}

func (r *BookRepository) GetByID(id uint) (*model.Book, error) {
	var book model.Book

	err := r.db.First(&book, id).Error

	if err != nil {
		return nil, err
	}

	return &book, nil
}

func (r *BookRepository) Update(book *model.Book) error {
	return r.db.Save(book).Error
}

func (r *BookRepository) Delete(id uint) error {
	return r.db.Delete(&model.Book{}, id).Error
}
