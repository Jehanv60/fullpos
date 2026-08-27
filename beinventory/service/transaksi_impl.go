package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/Jehanv60/exception"
	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/model/domain"
	"github.com/Jehanv60/model/web"
	"github.com/Jehanv60/repository"
	"github.com/Jehanv60/util"
	"github.com/go-playground/validator/v10"
)

type TransaksiServiceImpl struct {
	TransaksiRepository repository.TransaksiRepository
	ProductRepository   repository.ProductRepository
	DB                  *sql.DB
	Validate            *validator.Validate
}

func NewTransaksiService(transaksiRepository repository.TransaksiRepository, productRepository repository.ProductRepository, DB *sql.DB, validate *validator.Validate) TransaksiService {
	return &TransaksiServiceImpl{
		TransaksiRepository: transaksiRepository,
		ProductRepository:   productRepository,
		DB:                  DB,
		Validate:            validate,
	}
}

func (service *TransaksiServiceImpl) getMissingItems(requested map[string]int, found []domain.Product) []string {
	foundMap := make(map[string]bool)
	for _, p := range found {
		foundMap[p.CodeProd] = true
	}
	var missing []string
	for code := range requested {
		if !foundMap[code] {
			missing = append(missing, code)
		}
	}
	return missing
}

func (service *TransaksiServiceImpl) Create(ctx context.Context, request web.TransactionCreateRequest, authContext *domain.Login) (web.TransaksiResponse, error) {
	err := service.Validate.Struct(request)
	err = util.ValidateRequest(err)
	if err != nil {
		return web.TransaksiResponse{}, err
	}

	tx, err := service.DB.Begin()
	if err != nil {
		return web.TransaksiResponse{}, err
	}
	defer helper.CommitOrRollback(tx)

	var (
		zone, _   = time.LoadLocation("Asia/Jakarta")
		produk    []domain.ProductDetail
		barangb   []domain.Product
		allDetail []map[string]interface{}
		codes     []string
		sum       int
		total     int
	)

	err = json.Unmarshal([]byte(request.Barang), &produk)
	if err != nil {
		return web.TransaksiResponse{}, err
	}

	if len(produk) < 1 {
		return web.TransaksiResponse{}, exception.NewNotFound("Daftar barang belanjaan kosong")
	}

	// LOOP 1: Validasi input & Agregasi Qty
	qtyMap := make(map[string]int)
	for _, item := range produk {
		if item.KodeProd == "" {
			return web.TransaksiResponse{}, exception.NewNotFound("Ada kode barang yang kosong")
		}
		if item.Jumlah <= 0 {
			return web.TransaksiResponse{}, exception.NewNotEqual(fmt.Sprintf("Barang [%s]: jumlah harus lebih dari 0", item.KodeProd))
		}
		if _, exists := qtyMap[item.KodeProd]; !exists {
			codes = append(codes, item.KodeProd)
		}
		qtyMap[item.KodeProd] += item.Jumlah
	}

	// HIT DATABASE SEKALI SAJA (Bulk Fetch)
	dbProducts, err := service.ProductRepository.FindByCodes(ctx, tx, codes, authContext.Id)
	if err != nil {
		return web.TransaksiResponse{}, err
	}

	// Cek jika ada barang yang tidak ditemukan
	if len(dbProducts) != len(qtyMap) {
		missing := service.getMissingItems(qtyMap, dbProducts)
		return web.TransaksiResponse{}, exception.NewNotFound(fmt.Sprintf("Barang tidak ditemukan: %s", strings.Join(missing, ", ")))
	}

	// LOOP 2: Kalkulasi & Update Inventory
	for _, dbProduct := range dbProducts {
		jumlahDiminta := qtyMap[dbProduct.CodeProd]
		if dbProduct.Stock < jumlahDiminta {
			return web.TransaksiResponse{}, exception.NewNotEqual(fmt.Sprintf("Stok %s tidak cukup (Sisa: %d)", dbProduct.CodeProd, dbProduct.Stock))
		}

		sum += jumlahDiminta
		total += dbProduct.SellingPrice * jumlahDiminta
		dbProduct.Stock -= jumlahDiminta

		detail := map[string]interface{}{
			"id":       dbProduct.Id,
			"jumlah":   jumlahDiminta,
			"kodeprod": dbProduct.CodeProd,
		}

		barangb = append(barangb, dbProduct)
		allDetail = append(allDetail, detail)
	}

	updated := service.ProductRepository.Updates(ctx, tx, barangb, authContext.Id)
	if updated != nil {
		return web.TransaksiResponse{}, updated
	}

	data, err := json.Marshal(allDetail)
	if err != nil {
		return web.TransaksiResponse{}, err
	}

	currentTime := time.Now().UTC().In(zone)

	transaksi := domain.Transaction{
		IdUser:  authContext.Id,
		Jumlah:  sum,
		Bayar:   request.Bayar,
		Tanggal: currentTime.Format("2006-01-02 15:04:05"),
		Total:   total,
	}

	transaksi.ItemDetailed = data

	if transaksi.Bayar < transaksi.Total {
		return web.TransaksiResponse{}, exception.NewNotEqual(fmt.Sprintf("Uang tidak cukup, kurang Rp %v", transaksi.Total-transaksi.Bayar))
	}

	transaksi.Kembali = transaksi.Bayar - transaksi.Total
	countId := service.TransaksiRepository.CodeSell(ctx, tx, authContext.Id)
	transaksi.KodePenjualan = fmt.Sprintf("PJ/%v/%s", util.ChangeMonth(countId), currentTime.Format("06-01-02"))

	transaksi = service.TransaksiRepository.Save(ctx, tx, transaksi, authContext.Id)
	return helper.ToTransaksiResponse(transaksi), nil
}

func (service *TransaksiServiceImpl) ReportAll(ctx context.Context, idUser int) ([]web.TransaksiResponse, error) {
	tx, err := service.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer helper.CommitOrRollback(tx)

	transaksi := service.TransaksiRepository.ReportAll(ctx, tx, idUser)
	return helper.ToTransaksiResponses(transaksi), nil
}
