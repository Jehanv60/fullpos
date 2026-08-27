package repository

import (
	"context"
	"database/sql"

	"github.com/Jehanv60/model/domain"
)

type ProductRepository interface {
	Save(ctx context.Context, tx *sql.Tx, product domain.Product) (domain.Product, error)
	Update(ctx context.Context, tx *sql.Tx, product domain.Product, idUser int) domain.Product
	Updates(ctx context.Context, tx *sql.Tx, product []domain.Product, idUser int) error
	Delete(ctx context.Context, tx *sql.Tx, product domain.Product, idUser int)
	FindById(ctx context.Context, tx *sql.Tx, productId int, idUser int) domain.Product
	FindByNameRegister(ctx context.Context, tx *sql.Tx, codeproduct string, authContext *domain.Login) domain.Product
	FindByIdCode(ctx context.Context, tx *sql.Tx, codeproduct string, productId int, idUser int) domain.Product
	FindAll(ctx context.Context, tx *sql.Tx, idUser int) []domain.Product
	FindByCodes(ctx context.Context, tx *sql.Tx, codes []string, idUser int) ([]domain.Product, error)
}

type PenggunaRepository interface {
	Save(ctx context.Context, tx *sql.Tx, pengguna domain.Pengguna) domain.Pengguna
	Update(ctx context.Context, tx *sql.Tx, pengguna domain.Pengguna) domain.Pengguna
	FindById(ctx context.Context, tx *sql.Tx, penggunaId int) domain.Pengguna
	FindByPenggunaRegister(ctx context.Context, tx *sql.Tx, NamaPengguna, Email string) domain.Pengguna
	FindByPenggunaLogin(ctx context.Context, tx *sql.Tx, NamaPengguna string) domain.Pengguna
	LoginAuth(ctx context.Context, tx *sql.Tx, userOrEmail string) domain.Login
	FindAll(ctx context.Context, tx *sql.Tx) []domain.Pengguna
}

type TransaksiRepository interface {
	Save(ctx context.Context, tx *sql.Tx, transaksi domain.Transaction, iduser int) domain.Transaction
	CodeSell(ctx context.Context, tx *sql.Tx, idUser int) []domain.Transaction
	ReportAll(ctx context.Context, tx *sql.Tx, idUser int) []domain.Transaction
}
