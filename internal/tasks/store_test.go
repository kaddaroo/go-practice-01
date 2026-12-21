package tasks

import "testing"

func TestListReturnsCopy(t *testing.T) {
	store := NewMemoryStore()

	_, err := store.Add("Изучить Go", 2)
	if err != nil {
		t.Fatal(err)
	}

	result := store.List()
	result[0].Title = "Изменённое название"

	if store.List()[0].Title != "Изучить Go" {
		t.Fatal("List изменяет внутреннее хранилище")
	}
}
