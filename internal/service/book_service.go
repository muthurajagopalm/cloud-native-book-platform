package service

import (
	"errors"

	"github.com/muthu/cloud-native-book-platform/internal/model"
)

type BookRepository interface {
	Create(book *model.Book) error
	GetAll() ([]model.Book, error)
	GetByID(id uint) (*model.Book, error)
	Update(book *model.Book) error
	Delete(id uint) error
}

type BookService struct {
	repo BookRepository
}

func NewBookRepository(repo BookRepository) *BookService {
	return &BookService{
		repo: repo,
	}
}

func (s *BookService) CreateBook(book *model.Book) error {
	if book.Title == "" {
		return errors.New("title is required")
	}

	if book.Author == "" {
		return errors.New("author is required")
	}

	return s.repo.Create(book)
}

func (s *BookService) GetAllBooks() ([]model.Book, error) {
	return s.repo.GetAll()
}

func (s *BookService) GetBookByID(id uint) (*model.Book, error) {
	return s.repo.GetByID(id)
}

func (s *BookService) UpdateBook(id uint, book *model.Book) error {
	if book.Title == "" {
		return errors.New("Title is required")
	}

	if book.Author == "" {
		return errors.New("Author is required")
	}

	existingBook, err := s.repo.GetByID(id)

	if err != nil {
		return err
	}

	existingBook.Title = book.Title
	existingBook.Author = book.Author

	return s.repo.Update(existingBook)
}

func (s *BookService) DeleteBook(id uint) error {
	_, err := s.repo.GetByID(id)

	if err != nil {
		return err
	}

	return s.repo.Delete(id)
}
