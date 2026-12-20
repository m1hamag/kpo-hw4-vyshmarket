package orders

import (
	"crypto/rand"
	"encoding/json"
	bolt "go.etcd.io/bbolt"
	"vyshmarket/internal/api"
	"vyshmarket/internal/bus"
)

type Service struct{ DB *bolt.DB }
type Order struct {
	ID          string `json:"id"`
	User        string `json:"user_id"`
	Amount      int64  `json:"amount"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

var orders = []byte("orders")

func save(tx *bolt.Tx, o Order) error {
	raw, err := json.Marshal(o)
	if err != nil {
		return err
	}
	return tx.Bucket(orders).Put([]byte(o.ID), raw)
}
func get(tx *bolt.Tx, id string) (Order, error) {
	var o Order
	raw := tx.Bucket(orders).Get([]byte(id))
	if raw == nil {
		return o, api.ErrMissing
	}
	err := json.Unmarshal(raw, &o)
	return o, err
}
func (s Service) create(user string, amount int64, desc string) (Order, error) {
	o := Order{rand.Text(), user, amount, desc, "NEW"}
	err := s.DB.Update(func(tx *bolt.Tx) error {
		if err := save(tx, o); err != nil {
			return err
		}
		return bus.Enqueue(tx, o.ID, bus.Request{ID: o.ID, User: user, Amount: amount})
	})
	return o, err
}
func (s Service) Complete(data []byte) error {
	var result bus.Result
	if err := json.Unmarshal(data, &result); err != nil {
		return err
	}
	return s.DB.Update(func(tx *bolt.Tx) error {
		o, err := get(tx, result.ID)
		if err != nil {
			return err
		}
		if o.Status != "NEW" {
			return nil
		}
		o.Status = "CANCELLED"
		if result.Paid {
			o.Status = "FINISHED"
		}
		return save(tx, o)
	})
}
