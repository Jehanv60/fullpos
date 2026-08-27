package middleware

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Jehanv60/helper"
	"github.com/Jehanv60/model/domain"
	"github.com/Jehanv60/model/web"
	"github.com/Jehanv60/util"
)

type ctxKey string

const ContextAuthUserKey ctxKey = "auth_user"

type AuthMiddleware struct {
	Handler http.Handler
}

func NewAuthMiddleware(handler http.Handler) *AuthMiddleware {
	return &AuthMiddleware{
		Handler: handler,
	}
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Println("LOG", "method", r.Method, "path", r.URL.Path, "host", r.Host, "header", r.Header)
		log.Println("LOG", "body", r.Body, "form", r.Form, "from", r.Response, "url", r.URL)
		next.ServeHTTP(w, r)
		log.Println("Time", time.Since(start))
	})
}

func WithAuthContext(ctx context.Context, jwt *util.AuthJwt) context.Context {
	return context.WithValue(ctx, ContextAuthUserKey, &domain.Login{
		Id:       jwt.Id,
		Username: jwt.Username,
	})
}

func (middleware *AuthMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var Token = os.Getenv("Token")
	url := strings.TrimPrefix(r.URL.Path, "/api/")
	tokenn, err := r.Cookie(Token)
	if r.Method == "POST" {
		switch url {
		case "login", "pengguna":
			middleware.Handler.ServeHTTP(w, r)
			return
			// default:
			// 	w.Header().Set("Content-Type", "application/json")
			// 	w.WriteHeader(http.StatusUnauthorized)
			// 	webResponse := web.WebResponse{
			// 		Code:   http.StatusUnauthorized,
			// 		Status: "Mohon Untuk Login",
			// 	}
			// 	helper.WriteToResponse(w, webResponse)
			// return
		}
	}
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		webResponse := web.WebResponse{
			Code:   http.StatusNotFound,
			Status: "Cookie Tidak Ditemukan",
		}
		helper.WriteToResponse(w, webResponse)
		return
	}
	rTokenJwt, err := util.DecodeToken(tokenn.Value)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		helper.WriteToResponse(w, map[string]interface{}{
			"Code":    http.StatusBadRequest,
			"Status":  "Bad Request",
			"Message": err.Error(),
		})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	rCtx := WithAuthContext(ctx, rTokenJwt)
	// ctx := context.WithValue(r.Context(), ContextAuthUserKey, &domain.Login{
	// 	Id:       rTokenJwt.Id,
	// 	Username: rTokenJwt.Username,
	// })
	middleware.Handler.ServeHTTP(w, r.WithContext(rCtx))
	// middleware.Handler.ServeHTTP(w, r)
}
