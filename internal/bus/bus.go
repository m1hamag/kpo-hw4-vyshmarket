package bus

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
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

// Ожидание ответа брокера не блокирует запись в базу.
func publishOne(db *bolt.DB, js jetstream.JetStream, subject string) (bool, error) {
	var id, data []byte
	err := db.View(func(tx *bolt.Tx) error {
		k, v := tx.Bucket(outbox).Cursor().First()
		id, data = bytes.Clone(k), bytes.Clone(v)
		return nil
	})
	if err != nil || id == nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err = js.Publish(ctx, subject, data, jetstream.WithMsgID(subject+"."+string(id))); err != nil {
		return false, err
	}
	return true, db.Update(func(tx *bolt.Tx) error { return tx.Bucket(outbox).Delete(id) })
}

func Run(db *bolt.DB, send, receive, name string, handle func([]byte) error) {
	for {
		err := connect(db, send, receive, name, handle)
		log.Println("JetStream:", err)
		time.Sleep(time.Second)
	}
}
func connect(db *bolt.DB, send, receive, name string, handle func([]byte) error) error {
	addr := os.Getenv("NATS_URL")
	if addr == "" {
		addr = nats.DefaultURL
	}
	nc, err := nats.Connect(addr, nats.MaxReconnects(0))
	if err != nil {
		return err
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	stream, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{Name: "PAYMENTS", Subjects: []string{Requests, Results}, Storage: jetstream.FileStorage, Retention: jetstream.WorkQueuePolicy})
	if err != nil {
		return err
	}
	consumer, err := stream.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{Durable: name, FilterSubject: receive, AckPolicy: jetstream.AckExplicitPolicy, AckWait: 10 * time.Second})
	if err != nil {
		return err
	}
	sub, err := consumer.Consume(func(msg jetstream.Msg) {
		if err := handle(msg.Data()); err != nil {
			log.Println("обработка:", err)
			msg.NakWithDelay(time.Second)
			return
		}
		if err := msg.Ack(); err != nil {
			log.Println("ack:", err)
		}
	})
	if err != nil {
		return err
	}
	defer sub.Stop()
	for !nc.IsClosed() {
		sent, err := publishOne(db, js, send)
		if err != nil {
			return err
		}
		if !sent {
			time.Sleep(100 * time.Millisecond)
		}
	}
	return nats.ErrConnectionClosed
}
