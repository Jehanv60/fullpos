package main

import (
	_ "database/sql"
	"fmt"
	"net/http"

	"github.com/Jehanv60/app"
	"github.com/Jehanv60/controller"
	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/middleware"
	"github.com/Jehanv60/repository"
	"github.com/Jehanv60/service"
	"github.com/Jehanv60/util"
	"github.com/go-playground/validator/v10"
	_ "github.com/lib/pq"
	"github.com/rs/cors"
)

func main() {
	helper.GoDoEnv()
	DB := app.NewDb()
	validate := validator.New()
	logger := util.NewLogger()
	productRepository := repository.NewRepositoryProduct()
	productService := service.NewProductService(productRepository, DB, validate, logger)
	penggunaRepository := repository.NewRepositoryPengguna()
	penggunaService := service.NewUserService(penggunaRepository, DB, validate)
	transaksiRepository := repository.NewRepositoryTransaksi()
	transaksiService := service.NewTransaksiService(transaksiRepository, productRepository, DB, validate)
	productController := controller.NewProductController(productService, penggunaService)
	penggunaController := controller.NewPenggunaController(penggunaService, validate)
	transaksiController := controller.NewTransaksiController(transaksiService, penggunaService, productService)
	router := app.NewRouter(productController, penggunaController, transaksiController)
	var rHandler http.Handler = router
	rHandler = middleware.LoggingMiddleware(rHandler)
	rHandler = middleware.NewAuthMiddleware(rHandler) //urutan terahir untuk auth
	Handler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true, //cookie
	}).Handler(rHandler)
	server := http.Server{
		Addr:    ":8080",
		Handler: Handler,
	}
	fmt.Println("Aplikasi Mulai")
	err := server.ListenAndServe()
	helper.PanicError(err)
}
