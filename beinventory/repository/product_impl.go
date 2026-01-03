package repository

import (
	"context"
	"database/sql"
	"log"

	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/model/domain"
)

type ProductRepoImpl struct {
}

func NewRepositoryProduct() ProductRepository {
	return &ProductRepoImpl{}
}

func (repository *ProductRepoImpl) Save(ctx context.Context, tx *sql.Tx, product domain.Product, idUser int) domain.Product {
	SQL := "insert into product(iduser,name_prod,price,note,stock,code_prod,selling_price,profit)values ($1,$2,$3,$4,$5,$6,$7,$8) returning id"
	var id int
	err := tx.QueryRowContext(ctx, SQL, idUser, product.NameProd, product.Price, product.Note, product.Stock, product.CodeProd, product.SellingPrice, product.Profit).Scan(&id)
	helper.PanicError(err)
	product.Id = id
	product.IdUser = idUser
	return product
}

func (repository *ProductRepoImpl) Update(ctx context.Context, tx *sql.Tx, product domain.Product, idUser int) domain.Product {
	SQL := "update product set name_prod = $2, price = $3, note = $4, stock = $5, code_prod = $6, selling_price = $7, profit = $8 where id = $1 and iduser = $9 returning id"
	_, err := tx.ExecContext(ctx, SQL, product.Id, product.NameProd, product.Price, product.Note, product.Stock, product.CodeProd, product.SellingPrice, product.Profit, idUser)
	helper.PanicError(err)
	return product
}

func (repository *ProductRepoImpl) Updates(ctx context.Context, tx *sql.Tx, product []domain.Product, idUser int) error {
	SQL := "update product set name_prod = $2, price = $3, note = $4, stock = $5, code_prod = $6, selling_price = $7, profit = $8 where id = $1 and iduser = $9 returning id"
	hasil, err := tx.PrepareContext(ctx, SQL)
	helper.PanicError(err)
	defer hasil.Close()
	for _, v := range product {
		_, err := hasil.ExecContext(ctx, v.Id, v.NameProd, v.Price, v.Note, v.Stock, v.CodeProd, v.SellingPrice, v.Profit, idUser)
		helper.PanicError(err)
	}
	return nil
}

func (repository *ProductRepoImpl) Delete(ctx context.Context, tx *sql.Tx, product domain.Product, idUser int) {
	SQL := "delete from product where id = $1 and iduser=$2"
	_, err := tx.ExecContext(ctx, SQL, product.Id, idUser)
	helper.PanicError(err)
}

func (repository *ProductRepoImpl) FindById(ctx context.Context, tx *sql.Tx, productId int, idUser int) domain.Product {
	SQL := "select id, iduser, name_prod, price, note, stock, code_prod, selling_price, profit from product where id = $1 and iduser=$3"
	rows, err := tx.QueryContext(ctx, SQL, productId, idUser)
	helper.PanicError(err)
	product := domain.Product{}
	defer rows.Close()
	if rows.Next() {
		rows.Scan(&product.Id, &product.IdUser, &product.NameProd, &product.Price, &product.Note, &product.Stock, &product.CodeProd, &product.SellingPrice, &product.Profit)
	}
	return product
}

func (repository *ProductRepoImpl) FindByNameRegister(ctx context.Context, tx *sql.Tx, codeProduct string, idUser int) domain.Product {
	SQL := "select code_prod from product where code_prod = $1 and iduser = $2"
	rows, err := tx.QueryContext(ctx, SQL, codeProduct, idUser)
	helper.PanicError(err)
	product := domain.Product{}
	defer rows.Close()
	if rows.Next() {
		rows.Scan(&product.CodeProd)
	}
	return product
}

func (repository *ProductRepoImpl) FindByIdCode(ctx context.Context, tx *sql.Tx, codeProduct string, productId int, idUser int) domain.Product {
	SQL := "select id, iduser, name_prod, price, note, stock, code_prod, selling_price, profit from product where id = $1 and iduser = $3 or code_prod = $2 and iduser = $3"
	rows, err := tx.QueryContext(ctx, SQL, productId, codeProduct, idUser)
	helper.PanicError(err)
	product := domain.Product{}
	defer rows.Close()
	if rows.Next() {
		rows.Scan(&product.Id, &product.IdUser, &product.NameProd, &product.Price, &product.Note, &product.Stock, &product.CodeProd, &product.SellingPrice, &product.Profit)
	}
	return product
}

func (repository *ProductRepoImpl) FindAll(ctx context.Context, tx *sql.Tx, idUser int) []domain.Product {
	SQL := "select id, iduser, name_prod, price, note, stock, code_prod, selling_price, profit from product where iduser=$1"
	rows, err := tx.QueryContext(ctx, SQL, idUser)
	log.Println(err)
	helper.PanicError(err)
	defer rows.Close()
	var products []domain.Product
	for rows.Next() {
		product := domain.Product{}
		err := rows.Scan(&product.Id, &product.IdUser, &product.NameProd, &product.Price, &product.Note, &product.Stock, &product.CodeProd, &product.SellingPrice, &product.Profit)
		helper.PanicError(err)
		products = append(products, product)
	}
	return products
}
