package orders

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"vyshmarket/internal/bus"
)

func TestOrderStatus(t *testing.T) {
	db, err := bus.Open(t.TempDir()+"/orders.db", "orders")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := Service{db}
	o, err := s.create("student", 350, "Кружка")
	if err != nil || o.Status != "NEW" {
		t.Fatal(o, err)
	}
	for _, paid := range []bool{true, true, false} {
		data, _ := json.Marshal(bus.Result{ID: o.ID, Paid: paid})
		if err := s.Complete(data); err != nil {
			t.Fatal(err)
		}
	}
	for user, want := range map[string]int{"student": 200, "another": 404, "": 400} {
		r := httptest.NewRequest("GET", "/orders/"+o.ID+"?user_id="+user, nil)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != want {
			t.Fatal(w.Code, w.Body)
		}
		if want == 200 {
			var got Order
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Status != "FINISHED" {
				t.Fatal(got, err)
			}
		}
	}
}
