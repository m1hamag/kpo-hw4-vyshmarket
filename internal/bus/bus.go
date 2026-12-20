package bus

import (
	"encoding/json"

	bolt "go.etcd.io/bbolt"
)

const (
	Requests = "payment.request"
	Results  = "payment.result"
)

var outbox = []byte("outbox")

type Request struct {
	ID     string `json:"order_id"`
	User   string `json:"user_id"`
	Amount int64  `json:"amount"`
}
type Result struct {
	ID   string `json:"order_id"`
	Paid bool   `json:"paid"`
}

func Open(path string, buckets ...string) (*bolt.DB, error) {
	db, err := bolt.Open(path, 0600, nil)
	if err != nil {
		return nil, err
	}
	err = db.Update(func(tx *bolt.Tx) error {
		for _, name := range append(buckets, string(outbox)) {
			if _, err := tx.CreateBucketIfNotExists([]byte(name)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Enqueue(tx *bolt.Tx, id string, event any) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return tx.Bucket(outbox).Put([]byte(id), data)
}
