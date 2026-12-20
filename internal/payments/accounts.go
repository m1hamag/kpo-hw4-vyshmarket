package payments

import (
	"encoding/binary"
	"math"

	bolt "go.etcd.io/bbolt"
	"vyshmarket/internal/api"
)

var accounts = []byte("accounts")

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
