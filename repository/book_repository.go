package repository

import (
	"context"
	"resfull-api/model"
)

type BookRepository interface {
	Save(ctx context.Context, book model.Book)
	Update(ctx context.Context, book model.Book)
	Delete(ctx context.Context, bookId int)
	FindById(ctx context.Context, bookId int)
	findbyall(ctx context.Context) []model.Book
}