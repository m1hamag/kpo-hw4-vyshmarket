package api

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func Env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
func Serve(addr string, h http.Handler) {
	s := http.Server{Addr: Env("LISTEN_ADDR", addr), Handler: h, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	log.Fatal(s.ListenAndServe())
}
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{"error": message})
}

var ErrMissing = errors.New("запись не найдена")
var ErrConflict = errors.New("конфликт")

func Reply(w http.ResponseWriter, status int, data any, err error) {
	switch err {
	case nil:
		JSON(w, status, data)
	case ErrMissing:
		Error(w, 404, err.Error())
	case ErrConflict:
		Error(w, 409, "счёт уже существует или превышен лимит баланса")
	default:
		log.Println(err)
		Error(w, 500, "ошибка базы данных")
	}
}
func WithUser(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := strings.TrimSpace(r.URL.Query().Get("user_id"))
		if user == "" || len(user) > 128 {
			Error(w, 400, "укажите user_id длиной до 128 байт")
			return
		}
		next(w, r, user)
	}
}
func Decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		Error(w, 400, "некорректный JSON")
		return false
	}
	return true
}
