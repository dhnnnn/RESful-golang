package repository

import (
	"context"
	"database/sql"
	"resfull-api/helper"
	"resfull-api/model"
)

type BookRepositoryImpl struct {
    Db *sql.DB
}

func NewBookRepositoryImpl(Db *sql.DB) BookRepository {
    return &BookRepositoryImpl{Db: Db}
}

//delate implements BookRepository
func (b *BookRepositoryImpl) Delete(ctx context.Context, bookId int) {
    tx, err := b.Db.Begin()
    helper.PanicIfErr(err)

    defer helper.CommitOrRollback(tx)

    SQL := "DELETE FROM books WHERE id=$1"
    _, err = tx.ExecContext(ctx, SQL, bookId)
    helper.PanicIfErr(err)
}

//findbyall implements BookRepository
func (b *BookRepositoryImpl) findbyall(ctx context.Context) []model.Book {
    tx, err := b.Db.Begin()
    helper.PanicIfErr(err)

    defer helper.CommitOrRollback(tx)
    SQL := "SELECT id, title, author FROM books"
    result, erryQuery := tx.QueryContext(ctx, SQL)
    helper.PanicIfErr(erryQuery)
    defer result.Close()

    var books []model.Book

    for result.Next() {
        book := model.Book{}
        err := result.Scan(&book.ID, &book.Title, &book.Author)
        helper.PanicIfErr(err)

        books = append(books, book)
    }

    return books
}
//FindById implements BookRepository
func (b *BookRepositoryImpl) FindById(ctx context.Context, bookId int) model.Book {
    tx, err := b.Db.Begin()
	helper.PanicIfErr(err)
	defer helper.CommitOrRollback(tx)

	SQL := "select id,name from book where id=$1"
	result, errQuery := tx.QueryContext(ctx, SQL, bookId)
	helper.PanicIfErr(errQuery)
	defer result.Close()

	book := model.Book{}

	if result.Next() {
		err := result.Scan(&book.ID, &book.Title, &book.Author)
		helper.PanicIfErr(err)
		return book
	}
	return book
}

//Save implements BookRepository
func (b *BookRepositoryImpl) Save(ctx context.Context, book model.Book) {
    tx, err := b.Db.Begin()
	helper.PanicIfErr(err)
	defer helper.CommitOrRollback(tx)

	SQL := "insert into book(title, author) values ($1, $2)"
	_, err = tx.ExecContext(ctx, SQL, book.Title, book.Author)
	helper.PanicIfErr(err)
}

//Update implements BookRepository
func (b *BookRepositoryImpl) Update(ctx context.Context, book model.Book) {
    tx, err := b.Db.Begin()
	helper.PanicIfErr(err)
	defer helper.CommitOrRollback(tx)

	SQL := "update book set title=$1, author=$2 where id=$3"
	_, err = tx.ExecContext(ctx, SQL, book.Title, book.Author, book.ID)
	helper.PanicIfErr(err)
}