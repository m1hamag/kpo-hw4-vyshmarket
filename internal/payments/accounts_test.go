package payments

import (
	"encoding/json"
	"fmt"
	"math"
	"sync"
	"testing"

	bolt "go.etcd.io/bbolt"
	"vyshmarket/internal/api"
	"vyshmarket/internal/bus"
)

func setup(t *testing.T) Service {
	t.Helper()
	db, err := bus.Open(t.TempDir()+"/payments.db", "accounts", "inbox")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s := Service{db}
	if err = s.create("student"); err != nil {
		t.Fatal(err)
	}
	return s
}
func check(t *testing.T, s Service, want int64, count int) {
	t.Helper()
	err := s.DB.View(func(tx *bolt.Tx) error {
		n, err := balance(tx.Bucket(accounts), "student")
		if n != want {
			t.Errorf("balance = %d, want %d", n, want)
		}
		for _, name := range []string{"outbox", "inbox"} {
			if got := tx.Bucket([]byte(name)).Stats().KeyN; got != count {
				t.Errorf("%s: %d, want %d", name, got, count)
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
func TestParallelPayments(t *testing.T) {
	s := setup(t)
	if _, err := s.deposit("student", 100); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, err := s.deposit("student", 1); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			data, _ := json.Marshal(bus.Request{ID: fmt.Sprint(i % 10), User: "student", Amount: 10})
			if err := s.Pay(data); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	check(t, s, 40, 10)
}
func TestDeclineIsFinal(t *testing.T) {
	s := setup(t)
	data := []byte(`{"order_id":"1","user_id":"student","amount":10}`)
	if err := s.Pay(data); err != nil {
		t.Fatal(err)
	}
	if _, err := s.deposit("student", 10); err != nil {
		t.Fatal(err)
	}
	if err := s.Pay(data); err != nil {
		t.Fatal(err)
	}
	check(t, s, 10, 1)
}
func TestOverflowAndDuplicateAccount(t *testing.T) {
	s := setup(t)
	if _, err := s.deposit("student", math.MaxInt64); err != nil {
		t.Fatal(err)
	}
	if err := s.create("student"); err != api.ErrConflict {
		t.Fatal(err)
	}
	if _, err := s.deposit("student", 1); err != api.ErrConflict {
		t.Fatal(err)
	}
	check(t, s, math.MaxInt64, 0)
}
