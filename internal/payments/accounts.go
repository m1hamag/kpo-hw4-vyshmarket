package payments

import (
	"encoding/binary"
	"encoding/json"
	"math"

	bolt "go.etcd.io/bbolt"
	"vyshmarket/internal/api"
	"vyshmarket/internal/bus"
)

var accounts = []byte("accounts")
var inbox = []byte("inbox")

type Service struct{ DB *bolt.DB }

type Account struct {
	User    string `json:"user_id"`
	Balance int64  `json:"balance"`
}

func (s Service) create(user string) error {
	return s.DB.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(accounts)
		if b.Get([]byte(user)) != nil {
			return api.ErrConflict
		}
		return b.Put([]byte(user), make([]byte, 8))
	})
}
func balance(b *bolt.Bucket, user string) (int64, error) {
	raw := b.Get([]byte(user))
	if raw == nil {
		return 0, api.ErrMissing
	}
	return int64(binary.BigEndian.Uint64(raw)), nil
}
func save(b *bolt.Bucket, user string, n int64) error {
	return b.Put([]byte(user), binary.BigEndian.AppendUint64(nil, uint64(n)))
}
func (s Service) deposit(user string, amount int64) (int64, error) {
	var total int64
	err := s.DB.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(accounts)
		n, err := balance(b, user)
		if err != nil {
			return err
		}
		if amount <= 0 || n > math.MaxInt64-amount {
			return api.ErrConflict
		}
		total = n + amount
		return save(b, user, total)
	})
	return total, err
}
func (s Service) Pay(data []byte) error {
	var req bus.Request
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}
	return s.DB.Update(func(tx *bolt.Tx) error {
		seen := tx.Bucket(inbox)
		if seen.Get([]byte(req.ID)) != nil {
			return nil
		}
		if err := seen.Put([]byte(req.ID), data); err != nil {
			return err
		}
		b := tx.Bucket(accounts)
		n, err := balance(b, req.User)
		paid := err == nil && req.Amount > 0 && n >= req.Amount
		if paid {
			if err := save(b, req.User, n-req.Amount); err != nil {
				return err
			}
		}
		return bus.Enqueue(tx, req.ID, bus.Result{ID: req.ID, Paid: paid})
	})
}
