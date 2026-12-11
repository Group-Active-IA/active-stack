package drivers

import "testing"

func TestMediaStoreEvictsOldest(t *testing.T) {
	var m ImageStore
	first, _ := m.Add("image/png", []byte("a"))
	for i := 0; i < maxMediaEntries; i++ {
		m.Add("image/png", []byte("b"))
	}
	if len(m.items) != maxMediaEntries {
		t.Fatalf("items = %d", len(m.items))
	}
	for _, it := range m.items {
		if it.id == first {
			t.Fatal("oldest kept")
		}
	}
}
