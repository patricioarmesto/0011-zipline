package realtime

import "testing"

func TestHub(t *testing.T) {
	h := NewHub()
	a, cancelA := h.Subscribe("a")
	slow, _ := h.Subscribe("a")
	b, _ := h.Subscribe("b")
	for i := 0; i < 100; i++ { // nadie lee `slow`: Publish no puede bloquearse
		h.Publish("a", []byte("x"))
		if string(<-a) != "x" {
			t.Fatal("a no recibió")
		}
	}
	if len(b) != 0 || len(slow) == 0 {
		t.Fatalf("b=%d slow=%d", len(b), len(slow))
	}
	cancelA()
	h.Publish("a", []byte("y"))
	if len(a) != 0 {
		t.Fatal("cancelado y sigue recibiendo")
	}
}
