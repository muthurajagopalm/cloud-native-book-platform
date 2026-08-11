package service

import (
	"errors"
	"testing"

	"github.com/muthu/cloud-native-book-platform/internal/model"
)

type mockBookRepository struct {
	createFunc  func(book *model.Book) error
	getAllFunc  func() ([]model.Book, error)
	getByIDFunc func(id uint) (*model.Book, error)
	updateFunc  func(book *model.Book) error
	deleteFunc  func(id uint) error
}

func (m *mockBookRepository) Create(book *model.Book) error {
	return m.createFunc(book)
}

func (m *mockBookRepository) GetAll() ([]model.Book, error) {
	return m.getAllFunc()
}

func (m *mockBookRepository) GetByID(id uint) (*model.Book, error) {
	return m.getByIDFunc(id)
}

func (m *mockBookRepository) Update(book *model.Book) error {
	return m.updateFunc(book)
}

func (m *mockBookRepository) Delete(id uint) error {
	return m.deleteFunc(id)
}

func TestBookService_CreateBook_Success(t *testing.T) {
	repo := &mockBookRepository{
		createFunc: func(book *model.Book) error {
			return nil
		},
	}

	service := NewBookRepository(repo)

	book := &model.Book{
		Title:  "The Go Programming Language",
		Author: "Alan Donovan",
	}

	err := service.CreateBook(book)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestBookService_CreateBook_EmptyTitle(t *testing.T) {
	repo := &mockBookRepository{
		createFunc: func(book *model.Book) error {
			t.Fatal("repository Create should not be called")
			return nil
		},
	}

	service := NewBookRepository(repo)

	book := &model.Book{
		Title:  "",
		Author: "Alan Donovan",
	}

	err := service.CreateBook(book)

	if err == nil {
		t.Fatal("expected error for empty title")
	}

	if err.Error() != "title is required" {
		t.Fatalf("expected 'title is required', got %v", err)
	}
}

func TestBookService_CreateBook_EmptyAuthor(t *testing.T) {
	repo := &mockBookRepository{
		createFunc: func(book *model.Book) error {
			t.Fatal("repository Create should not be called")
			return nil
		},
	}

	service := NewBookRepository(repo)

	book := &model.Book{
		Title:  "The Go Programming Language",
		Author: "",
	}

	err := service.CreateBook(book)

	if err == nil {
		t.Fatal("expected error for empty author")
	}

	if err.Error() != "author is required" {
		t.Fatalf("expected 'author is required', got %v", err)
	}
}

func TestBookService_GetAllBooks_Success(t *testing.T) {
	expectedBooks := []model.Book{
		{
			ID:     1,
			Title:  "The Go Programming Language",
			Author: "Alan Donovan",
		},
		{
			ID:     2,
			Title:  "Clean Code",
			Author: "Robert C. Martin",
		},
	}

	repo := &mockBookRepository{
		getAllFunc: func() ([]model.Book, error) {
			return expectedBooks, nil
		},
	}

	service := NewBookRepository(repo)

	books, err := service.GetAllBooks()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(books) != 2 {
		t.Fatalf("expected 2 books, got %d", len(books))
	}

	if books[0].Title != "The Go Programming Language" {
		t.Fatalf("unexpected first book title: %s", books[0].Title)
	}

	if books[1].Title != "Clean Code" {
		t.Fatalf("unexpected second book title: %s", books[1].Title)
	}
}

func TestBookService_GetBookByID_Success(t *testing.T) {
	expectedBook := &model.Book{
		ID:     1,
		Title:  "The Go Programming Language",
		Author: "Alan Donovan",
	}

	repo := &mockBookRepository{
		getByIDFunc: func(id uint) (*model.Book, error) {
			if id != 1 {
				t.Fatalf("expected ID 1, got %d", id)
			}

			return expectedBook, nil
		},
	}

	service := NewBookRepository(repo)

	book, err := service.GetBookByID(1)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if book == nil {
		t.Fatal("expected book, got nil")
	}

	if book.ID != 1 {
		t.Fatalf("expected ID 1, got %d", book.ID)
	}

	if book.Title != "The Go Programming Language" {
		t.Fatalf("unexpected title: %s", book.Title)
	}

	if book.Author != "Alan Donovan" {
		t.Fatalf("unexpected author: %s", book.Author)
	}
}

func TestBookService_GetBookByID_Error(t *testing.T) {
	expectedErr := errors.New("book not found")

	repo := &mockBookRepository{
		getByIDFunc: func(id uint) (*model.Book, error) {
			return nil, expectedErr
		},
	}

	service := NewBookRepository(repo)

	book, err := service.GetBookByID(999)

	if book != nil {
		t.Fatal("expected nil book")
	}

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "book not found" {
		t.Fatalf("expected 'book not found', got %v", err)
	}
}

func TestBookService_UpdateBook_Success(t *testing.T) {
	existingBook := &model.Book{
		ID:     1,
		Title:  "Old Title",
		Author: "Old Author",
	}

	repo := &mockBookRepository{
		getByIDFunc: func(id uint) (*model.Book, error) {
			return existingBook, nil
		},
		updateFunc: func(book *model.Book) error {
			if book.ID != 1 {
				t.Fatalf("expected ID 1, got %d", book.ID)
			}

			if book.Title != "New Title" {
				t.Fatalf("expected title 'New Title', got %s", book.Title)
			}

			if book.Author != "New Author" {
				t.Fatalf("expected author 'New Author', got %s", book.Author)
			}

			return nil
		},
	}

	service := NewBookRepository(repo)

	book := &model.Book{
		Title:  "New Title",
		Author: "New Author",
	}

	err := service.UpdateBook(1, book)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestBookService_UpdateBook_EmptyTitle(t *testing.T) {
	repo := &mockBookRepository{
		getByIDFunc: func(id uint) (*model.Book, error) {
			t.Fatal("GetByID should not be called")
			return nil, nil
		},
	}

	service := NewBookRepository(repo)

	book := &model.Book{
		Title:  "",
		Author: "New Author",
	}

	err := service.UpdateBook(1, book)

	if err == nil {
		t.Fatal("expected error for empty title")
	}

	if err.Error() != "Title is required" {
		t.Fatalf("expected 'Title is required', got %v", err)
	}
}

func TestBookService_UpdateBook_EmptyAuthor(t *testing.T) {
	repo := &mockBookRepository{
		getByIDFunc: func(id uint) (*model.Book, error) {
			t.Fatal("GetByID should not be called")
			return nil, nil
		},
	}

	service := NewBookRepository(repo)

	book := &model.Book{
		Title:  "New Title",
		Author: "",
	}

	err := service.UpdateBook(1, book)

	if err == nil {
		t.Fatal("expected error for empty author")
	}

	if err.Error() != "Author is required" {
		t.Fatalf("expected 'Author is required', got %v", err)
	}
}

func TestBookService_UpdateBook_GetByIDError(t *testing.T) {
	expectedErr := errors.New("book not found")

	repo := &mockBookRepository{
		getByIDFunc: func(id uint) (*model.Book, error) {
			return nil, expectedErr
		},
		updateFunc: func(book *model.Book) error {
			t.Fatal("Update should not be called when GetByID fails")
			return nil
		},
	}

	service := NewBookRepository(repo)

	book := &model.Book{
		Title:  "New Title",
		Author: "New Author",
	}

	err := service.UpdateBook(999, book)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "book not found" {
		t.Fatalf("expected 'book not found', got %v", err)
	}
}

func TestBookService_UpdateBook_UpdateError(t *testing.T) {
	expectedErr := errors.New("database update failed")

	existingBook := &model.Book{
		ID:     1,
		Title:  "Old Title",
		Author: "Old Author",
	}

	repo := &mockBookRepository{
		getByIDFunc: func(id uint) (*model.Book, error) {
			return existingBook, nil
		},
		updateFunc: func(book *model.Book) error {
			return expectedErr
		},
	}

	service := NewBookRepository(repo)

	book := &model.Book{
		Title:  "New Title",
		Author: "New Author",
	}

	err := service.UpdateBook(1, book)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "database update failed" {
		t.Fatalf("expected 'database update failed', got %v", err)
	}
}

func TestBookService_DeleteBook_Success(t *testing.T) {
	existingBook := &model.Book{
		ID:     1,
		Title:  "The Go Programming Language",
		Author: "Alan Donovan",
	}

	repo := &mockBookRepository{
		getByIDFunc: func(id uint) (*model.Book, error) {
			return existingBook, nil
		},
		deleteFunc: func(id uint) error {
			if id != 1 {
				t.Fatalf("expected ID 1, got %d", id)
			}

			return nil
		},
	}

	service := NewBookRepository(repo)

	err := service.DeleteBook(1)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestBookService_DeleteBook_GetByIDError(t *testing.T) {
	expectedErr := errors.New("book not found")

	repo := &mockBookRepository{
		getByIDFunc: func(id uint) (*model.Book, error) {
			return nil, expectedErr
		},
		deleteFunc: func(id uint) error {
			t.Fatal("Delete should not be called when GetByID fails")
			return nil
		},
	}

	service := NewBookRepository(repo)

	err := service.DeleteBook(999)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "book not found" {
		t.Fatalf("expected 'book not found', got %v", err)
	}
}

func TestBookService_DeleteBook_DeleteError(t *testing.T) {
	expectedErr := errors.New("database delete failed")

	existingBook := &model.Book{
		ID:     1,
		Title:  "The Go Programming Language",
		Author: "Alan Donovan",
	}

	repo := &mockBookRepository{
		getByIDFunc: func(id uint) (*model.Book, error) {
			return existingBook, nil
		},
		deleteFunc: func(id uint) error {
			return expectedErr
		},
	}

	service := NewBookRepository(repo)

	err := service.DeleteBook(1)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if err.Error() != "database delete failed" {
		t.Fatalf("expected 'database delete failed', got %v", err)
	}
}
