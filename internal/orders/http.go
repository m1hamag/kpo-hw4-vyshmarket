package orders

import (
	"encoding/json"
	bolt "go.etcd.io/bbolt"
	"net/http"
	"vyshmarket/internal/api"
)

func (s Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", api.WithUser(s.post))
	mux.HandleFunc("GET /orders", api.WithUser(s.list))
	mux.HandleFunc("GET /orders/{id}", api.WithUser(s.one))
	return mux
}
func (s Service) post(w http.ResponseWriter, r *http.Request, user string) {
	var input struct {
		Amount      int64  `json:"amount"`
		Description string `json:"description"`
	}
	if !api.Decode(w, r, &input) {
		return
	}
	if input.Amount <= 0 {
		api.Error(w, 400, "сумма должна быть положительной")
		return
	}
	o, err := s.create(user, input.Amount, input.Description)
	api.Reply(w, 201, o, err)
}
func (s Service) list(w http.ResponseWriter, r *http.Request, user string) {
	list := []Order{}
	err := s.DB.View(func(tx *bolt.Tx) error {
		return tx.Bucket(orders).ForEach(func(_, v []byte) error {
			var o Order
			if err := json.Unmarshal(v, &o); err != nil {
				return err
			}
			if o.User == user {
				list = append(list, o)
			}
			return nil
		})
	})
	api.Reply(w, 200, list, err)
}
func (s Service) one(w http.ResponseWriter, r *http.Request, user string) {
	var o Order
	err := s.DB.View(func(tx *bolt.Tx) error {
		var err error
		o, err = get(tx, r.PathValue("id"))
		if err == nil && o.User != user {
			return api.ErrMissing
		}
		return err
	})
	api.Reply(w, 200, o, err)
}
