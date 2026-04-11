package storage

import (
	"testing"
)

func TestSearchStore_UpdateIndexAndSearch(t *testing.T) {
	db := testDB(t)
	store := NewSearchStore(db)

	// Insert two entries
	if err := store.UpdateIndex(1, "Иванов Иван", "+79001234567", "А123БВ777", "Michelin X-Ice"); err != nil {
		t.Fatalf("UpdateIndex 1: %v", err)
	}
	if err := store.UpdateIndex(2, "Петров Петр", "+79009876543", "Б456ВГ999", "Continental Winter"); err != nil {
		t.Fatalf("UpdateIndex 2: %v", err)
	}

	// Search by name — trigram supports substring
	ids, err := store.Search(`"Иванов"`)
	if err != nil {
		t.Fatalf("Search Иванов: %v", err)
	}
	if len(ids) != 1 || ids[0] != 1 {
		t.Errorf("Search Иванов = %v, want [1]", ids)
	}

	// Search by phone substring
	ids, err = store.Search(`"79009876543"`)
	if err != nil {
		t.Fatalf("Search phone: %v", err)
	}
	if len(ids) != 1 || ids[0] != 2 {
		t.Errorf("Search phone = %v, want [2]", ids)
	}

	// Search by tire name
	ids, err = store.Search(`"Michelin"`)
	if err != nil {
		t.Fatalf("Search Michelin: %v", err)
	}
	if len(ids) != 1 || ids[0] != 1 {
		t.Errorf("Search Michelin = %v, want [1]", ids)
	}

	// Search by plate
	ids, err = store.Search(`"Б456ВГ999"`)
	if err != nil {
		t.Fatalf("Search plate: %v", err)
	}
	if len(ids) != 1 || ids[0] != 2 {
		t.Errorf("Search plate = %v, want [2]", ids)
	}
}

func TestSearchStore_SubstringSearch(t *testing.T) {
	db := testDB(t)
	store := NewSearchStore(db)

	if err := store.UpdateIndex(1, "Иванов Иван", "+79001234567", "А123БВ777", "Michelin X-Ice"); err != nil {
		t.Fatalf("UpdateIndex: %v", err)
	}

	// Trigram substring: "123" should find "А123БВ777"
	ids, err := store.Search(`"123"`)
	if err != nil {
		t.Fatalf("Search 123: %v", err)
	}
	if len(ids) != 1 || ids[0] != 1 {
		t.Errorf("Search 123 = %v, want [1]", ids)
	}

	// Trigram substring: "Иван" should find "Иванов Иван"
	ids, err = store.Search(`"Иван"`)
	if err != nil {
		t.Fatalf("Search Иван: %v", err)
	}
	if len(ids) != 1 || ids[0] != 1 {
		t.Errorf("Search Иван = %v, want [1]", ids)
	}
}

func TestSearchStore_UpdateIndexReplaces(t *testing.T) {
	db := testDB(t)
	store := NewSearchStore(db)

	// Insert and then update
	if err := store.UpdateIndex(1, "Старое Имя", "+79001111111", "А111БВ111", "OldTire"); err != nil {
		t.Fatalf("UpdateIndex initial: %v", err)
	}
	if err := store.UpdateIndex(1, "Новое Имя", "+79002222222", "Б222ВГ222", "NewTire"); err != nil {
		t.Fatalf("UpdateIndex replace: %v", err)
	}

	// Old name should not match
	ids, err := store.Search(`"Старое"`)
	if err != nil {
		t.Fatalf("Search old: %v", err)
	}
	if len(ids) != 0 {
		t.Errorf("Search old = %v, want empty", ids)
	}

	// New name should match
	ids, err = store.Search(`"Новое"`)
	if err != nil {
		t.Fatalf("Search new: %v", err)
	}
	if len(ids) != 1 || ids[0] != 1 {
		t.Errorf("Search new = %v, want [1]", ids)
	}
}

func TestSearchStore_DeleteIndex(t *testing.T) {
	db := testDB(t)
	store := NewSearchStore(db)

	if err := store.UpdateIndex(1, "Тестовый Клиент", "+79001234567", "А123БВ777", "Tire"); err != nil {
		t.Fatalf("UpdateIndex: %v", err)
	}

	if err := store.DeleteIndex(1); err != nil {
		t.Fatalf("DeleteIndex: %v", err)
	}

	ids, err := store.Search(`"Тестовый"`)
	if err != nil {
		t.Fatalf("Search after delete: %v", err)
	}
	if len(ids) != 0 {
		t.Errorf("Search after delete = %v, want empty", ids)
	}
}
