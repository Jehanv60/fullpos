package app

import (
	"net/http"

	"github.com/Jehanv60/controller"
	"github.com/Jehanv60/exception"
	"github.com/julienschmidt/httprouter"
)

func NewRouter(productController controller.ProductController, penggunaController controller.PenggunaController, transaksiController controller.TransaksiController) *httprouter.Router {
	//product
	router := httprouter.New()
	router.GET("/api/product", productController.FindAll)
	router.GET("/api/product/:productId", productController.FindById)
	router.PUT("/api/product/:productId", productController.Update)
	router.DELETE("/api/product/:productId", productController.Delete)
	router.POST("/api/product", productController.Create)
	//pengguna
	router.GET("/api/pengguna", penggunaController.FindAll)
	router.GET("/api/pengguna/:penggunaId", penggunaController.FindById)
	router.PUT("/api/pengguna/:penggunaId", penggunaController.Update)
	router.POST("/api/pengguna", penggunaController.Create)
	router.POST("/api/login", penggunaController.LoginAuth)
	router.POST("/api/logout", controller.Logout)
	//transaksi
	router.POST("/api/transaksi", transaksiController.Create)
	router.GET("/api/transaksi", transaksiController.ReportAll)
	router.NotFound = http.HandlerFunc(exception.NotFoundRouter())
	router.MethodNotAllowed = http.HandlerFunc(exception.MethodNotAllowed())
	router.PanicHandler = exception.ErrorHandler
	return router
}
