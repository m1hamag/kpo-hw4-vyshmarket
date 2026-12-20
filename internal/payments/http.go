package payments

import (
	bolt "go.etcd.io/bbolt"
	"net/http"
	"vyshmarket/internal/api"
)

func (s Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", api.WithUser(func(w http.ResponseWriter, r *http.Request, user string) {
		api.Reply(w, 201, Account{User: user}, s.create(user))
	}))
	mux.HandleFunc("GET /accounts/balance", api.WithUser(func(w http.ResponseWriter, r *http.Request, user string) {
		a := Account{User: user}
		err := s.DB.View(func(tx *bolt.Tx) error {
			var err error
			a.Balance, err = balance(tx.Bucket(accounts), user)
			return err
		})
		api.Reply(w, 200, a, err)
	}))
	mux.HandleFunc("POST /accounts/deposit", api.WithUser(func(w http.ResponseWriter, r *http.Request, user string) {
		var input struct {
			Amount int64 `json:"amount"`
		}
		if !api.Decode(w, r, &input) {
			return
		}
		if input.Amount <= 0 {
			api.Error(w, 400, "сумма должна быть положительной")
			return
		}
		total, err := s.deposit(user, input.Amount)
		api.Reply(w, 200, Account{user, total}, err)
	}))
	return mux
}
