package storage

import (
	"testing"
	"time"

	"tire-storage/internal/model"
)

func TestOrderStore_CreateAndGetByID(t *testing.T) {
	db := testDB(t)
	key := testEncryptionKey()
	userID := createTestUser(t, db)

	search := NewSearchStore(db)
	store := NewOrderStore(db, key, search)

	now := time.Now().Truncate(time.Second)
	price := 150000 // 1500.00 rubles

	order := &model.Order{
		ClientName:    "Иванов Иван",
		ClientPhone:   "+79001234567",
		ClientAddress: "г. Москва, ул. Пушкина, д. 1",
		CarPlate:      "А123БВ777",
		TireName:      "Michelin X-Ice",
		TireCondition: "хорошее",
		Quantity:      4,
		WithRims:      true,
		Seasonality:   "winter",
		ReceivedDate:  now,
		Price:         &price,
		Status:        "stored",
		ConsentGiven:  true,
		Notes:         "Хранить бережно",
		CreatedBy:     userID,
	}

	// Create
	if err := store.Create(order); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if order.ID == 0 {
		t.Fatal("expected order ID to be set after Create")
	}

	// Verify encrypted data in DB (raw bytes, not plaintext)
	var rawName []byte
	if err := db.QueryRow("SELECT client_name FROM orders WHERE id = ?", order.ID).Scan(&rawName); err != nil {
		t.Fatalf("query raw: %v", err)
	}
	if string(rawName) == "Иванов Иван" {
		t.Error("client_name should be encrypted in DB, but found plaintext")
	}

	// GetByID — should return decrypted data
	got, err := store.GetByID(order.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}

	if got.ClientName != "Иванов Иван" {
		t.Errorf("ClientName = %q, want %q", got.ClientName, "Иванов Иван")
	}
	if got.ClientPhone != "+79001234567" {
		t.Errorf("ClientPhone = %q, want %q", got.ClientPhone, "+79001234567")
	}
	if got.ClientAddress != "г. Москва, ул. Пушкина, д. 1" {
		t.Errorf("ClientAddress = %q, want %q", got.ClientAddress, "г. Москва, ул. Пушкина, д. 1")
	}
	if got.CarPlate != "А123БВ777" {
		t.Errorf("CarPlate = %q, want %q", got.CarPlate, "А123БВ777")
	}
	if got.TireName != "Michelin X-Ice" {
		t.Errorf("TireName = %q, want %q", got.TireName, "Michelin X-Ice")
	}
	if got.Quantity != 4 {
		t.Errorf("Quantity = %d, want 4", got.Quantity)
	}
	if !got.WithRims {
		t.Error("WithRims should be true")
	}
	if got.Seasonality != "winter" {
		t.Errorf("Seasonality = %q, want %q", got.Seasonality, "winter")
	}
	if got.Status != "stored" {
		t.Errorf("Status = %q, want %q", got.Status, "stored")
	}
	if got.Price == nil || *got.Price != 150000 {
		t.Errorf("Price = %v, want 150000", got.Price)
	}
	if !got.ConsentGiven {
		t.Error("ConsentGiven should be true")
	}
}

func TestOrderStore_ListWithPagination(t *testing.T) {
	db := testDB(t)
	key := testEncryptionKey()
	userID := createTestUser(t, db)

	search := NewSearchStore(db)
	store := NewOrderStore(db, key, search)

	now := time.Now().Truncate(time.Second)

	// Create 5 orders
	for i := 0; i < 5; i++ {
		order := &model.Order{
			ClientName:   "Клиент",
			ClientPhone:  "+7900000000" + string(rune('0'+i)),
			CarPlate:     "А000БВ00" + string(rune('0'+i)),
			TireName:     "Tire",
			Quantity:     4,
			Seasonality:  "winter",
			ReceivedDate: now,
			Status:       "stored",
			CreatedBy:    userID,
		}
		if err := store.Create(order); err != nil {
			t.Fatalf("Create order %d: %v", i, err)
		}
	}

	// Page 1, size 2
	orders, total, err := store.List(OrderFilter{Page: 1, PageSize: 2})
	if err != nil {
		t.Fatalf("List page 1: %v", err)
	}
	if total != 5 {
		t.Errorf("total = %d, want 5", total)
	}
	if len(orders) != 2 {
		t.Errorf("page 1 len = %d, want 2", len(orders))
	}

	// Page 3, size 2 — should have 1 order
	orders, total, err = store.List(OrderFilter{Page: 3, PageSize: 2})
	if err != nil {
		t.Fatalf("List page 3: %v", err)
	}
	if total != 5 {
		t.Errorf("total = %d, want 5", total)
	}
	if len(orders) != 1 {
		t.Errorf("page 3 len = %d, want 1", len(orders))
	}
}

func TestOrderStore_ListWithStatusFilter(t *testing.T) {
	db := testDB(t)
	key := testEncryptionKey()
	userID := createTestUser(t, db)

	search := NewSearchStore(db)
	store := NewOrderStore(db, key, search)

	now := time.Now().Truncate(time.Second)

	// Create 3 stored orders
	for i := 0; i < 3; i++ {
		order := &model.Order{
			ClientName:   "Клиент",
			ClientPhone:  "+79001111111",
			CarPlate:     "А111БВ111",
			TireName:     "Tire",
			Quantity:     4,
			ReceivedDate: now,
			Status:       "stored",
			CreatedBy:    userID,
		}
		if err := store.Create(order); err != nil {
			t.Fatalf("Create stored %d: %v", i, err)
		}
	}

	// Create 2 returned orders
	for i := 0; i < 2; i++ {
		retDate := now
		order := &model.Order{
			ClientName:   "Клиент",
			ClientPhone:  "+79002222222",
			CarPlate:     "Б222ВГ222",
			TireName:     "Tire",
			Quantity:     4,
			ReceivedDate: now,
			Status:       "returned",
			ReturnedDate: &retDate,
			CreatedBy:    userID,
		}
		if err := store.Create(order); err != nil {
			t.Fatalf("Create returned %d: %v", i, err)
		}
	}

	// Filter by stored
	orders, total, err := store.List(OrderFilter{Status: "stored"})
	if err != nil {
		t.Fatalf("List stored: %v", err)
	}
	if total != 3 {
		t.Errorf("stored total = %d, want 3", total)
	}
	if len(orders) != 3 {
		t.Errorf("stored len = %d, want 3", len(orders))
	}

	// Filter by returned
	orders, total, err = store.List(OrderFilter{Status: "returned"})
	if err != nil {
		t.Fatalf("List returned: %v", err)
	}
	if total != 2 {
		t.Errorf("returned total = %d, want 2", total)
	}
	if len(orders) != 2 {
		t.Errorf("returned len = %d, want 2", len(orders))
	}
}

func TestOrderStore_UpdateStatus(t *testing.T) {
	db := testDB(t)
	key := testEncryptionKey()
	userID := createTestUser(t, db)

	search := NewSearchStore(db)
	store := NewOrderStore(db, key, search)

	now := time.Now().Truncate(time.Second)
	order := &model.Order{
		ClientName:   "Клиент",
		ClientPhone:  "+79001234567",
		CarPlate:     "А123БВ777",
		TireName:     "Tire",
		Quantity:     4,
		ReceivedDate: now,
		Status:       "stored",
		CreatedBy:    userID,
	}
	if err := store.Create(order); err != nil {
		t.Fatalf("Create: %v", err)
	}

	retDate := now.Add(24 * time.Hour)
	if err := store.UpdateStatus(order.ID, "returned", &retDate); err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}

	got, err := store.GetByID(order.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Status != "returned" {
		t.Errorf("Status = %q, want %q", got.Status, "returned")
	}
	if got.ReturnedDate == nil {
		t.Fatal("ReturnedDate should not be nil")
	}
}

func TestOrderStore_SearchViaFTS(t *testing.T) {
	db := testDB(t)
	key := testEncryptionKey()
	userID := createTestUser(t, db)

	search := NewSearchStore(db)
	store := NewOrderStore(db, key, search)

	now := time.Now().Truncate(time.Second)

	order1 := &model.Order{
		ClientName:   "Петров Петр",
		ClientPhone:  "+79001111111",
		CarPlate:     "А111БВ111",
		TireName:     "Bridgestone Blizzak",
		Quantity:     4,
		ReceivedDate: now,
		Status:       "stored",
		CreatedBy:    userID,
	}
	order2 := &model.Order{
		ClientName:   "Сидоров Сидор",
		ClientPhone:  "+79002222222",
		CarPlate:     "Б222ВГ222",
		TireName:     "Continental Viking",
		Quantity:     4,
		ReceivedDate: now,
		Status:       "stored",
		CreatedBy:    userID,
	}

	if err := store.Create(order1); err != nil {
		t.Fatalf("Create order1: %v", err)
	}
	if err := store.Create(order2); err != nil {
		t.Fatalf("Create order2: %v", err)
	}

	// Search by tire name
	orders, total, err := store.List(OrderFilter{Search: "Bridgestone"})
	if err != nil {
		t.Fatalf("List search Bridgestone: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(orders) != 1 {
		t.Fatalf("len = %d, want 1", len(orders))
	}
	if orders[0].TireName != "Bridgestone Blizzak" {
		t.Errorf("TireName = %q, want %q", orders[0].TireName, "Bridgestone Blizzak")
	}

	// Search by client name
	orders, total, err = store.List(OrderFilter{Search: "Сидоров"})
	if err != nil {
		t.Fatalf("List search Сидоров: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(orders) != 1 {
		t.Fatalf("len = %d, want 1", len(orders))
	}
	if orders[0].ClientName != "Сидоров Сидор" {
		t.Errorf("ClientName = %q, want %q", orders[0].ClientName, "Сидоров Сидор")
	}
}

func TestOrderStore_SubstringSearch(t *testing.T) {
	db := testDB(t)
	key := testEncryptionKey()
	userID := createTestUser(t, db)

	search := NewSearchStore(db)
	store := NewOrderStore(db, key, search)

	now := time.Now().Truncate(time.Second)

	order := &model.Order{
		ClientName:   "Иванов Иван Иванович",
		ClientPhone:  "+79001234567",
		CarPlate:     "А123БВ777",
		TireName:     "Michelin X-Ice North",
		Quantity:     4,
		ReceivedDate: now,
		Status:       "stored",
		CreatedBy:    userID,
	}

	if err := store.Create(order); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Substring "123" should find "А123БВ777"
	orders, total, err := store.List(OrderFilter{Search: "123"})
	if err != nil {
		t.Fatalf("List search 123: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(orders) != 1 {
		t.Errorf("len = %d, want 1", len(orders))
	}

	// Substring "Иван" should find the client
	orders, total, err = store.List(OrderFilter{Search: "Иван"})
	if err != nil {
		t.Fatalf("List search Иван: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
}

func TestOrderStore_FieldFilters(t *testing.T) {
	db := testDB(t)
	key := testEncryptionKey()
	userID := createTestUser(t, db)

	search := NewSearchStore(db)
	store := NewOrderStore(db, key, search)

	now := time.Now().Truncate(time.Second)

	order1 := &model.Order{
		ClientName:   "Иванов Иван",
		ClientPhone:  "+79001111111",
		CarPlate:     "А123БВ777",
		TireName:     "Michelin",
		Quantity:     4,
		ReceivedDate: now,
		Status:       "stored",
		CreatedBy:    userID,
	}
	order2 := &model.Order{
		ClientName:   "Петров Петр",
		ClientPhone:  "+79002222222",
		CarPlate:     "Б456ВГ999",
		TireName:     "Continental",
		Quantity:     4,
		ReceivedDate: now,
		Status:       "stored",
		CreatedBy:    userID,
	}

	if err := store.Create(order1); err != nil {
		t.Fatalf("Create order1: %v", err)
	}
	if err := store.Create(order2); err != nil {
		t.Fatalf("Create order2: %v", err)
	}

	// Filter by client name field
	orders, total, err := store.List(OrderFilter{ClientName: "Иванов"})
	if err != nil {
		t.Fatalf("List ClientName filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(orders) != 1 || orders[0].ClientName != "Иванов Иван" {
		t.Errorf("unexpected result for ClientName filter")
	}

	// Filter by car plate field
	orders, total, err = store.List(OrderFilter{CarPlate: "456"})
	if err != nil {
		t.Fatalf("List CarPlate filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(orders) != 1 || orders[0].CarPlate != "Б456ВГ999" {
		t.Errorf("unexpected result for CarPlate filter")
	}

	// Filter by order ID
	id := order1.ID
	orders, total, err = store.List(OrderFilter{OrderID: &id})
	if err != nil {
		t.Fatalf("List OrderID filter: %v", err)
	}
	if total != 1 {
		t.Errorf("total = %d, want 1", total)
	}
	if len(orders) != 1 || orders[0].ID != order1.ID {
		t.Errorf("unexpected result for OrderID filter")
	}
}

func TestOrderStore_CountByStatus(t *testing.T) {
	db := testDB(t)
	key := testEncryptionKey()
	userID := createTestUser(t, db)

	search := NewSearchStore(db)
	store := NewOrderStore(db, key, search)

	now := time.Now().Truncate(time.Second)

	for i := 0; i < 3; i++ {
		order := &model.Order{
			ClientName:   "Клиент",
			ClientPhone:  "+79001111111",
			CarPlate:     "А111БВ111",
			TireName:     "Tire",
			Quantity:     4,
			ReceivedDate: now,
			Status:       "stored",
			CreatedBy:    userID,
		}
		if err := store.Create(order); err != nil {
			t.Fatalf("Create stored %d: %v", i, err)
		}
	}

	retDate := now
	for i := 0; i < 2; i++ {
		order := &model.Order{
			ClientName:   "Клиент",
			ClientPhone:  "+79002222222",
			CarPlate:     "Б222ВГ222",
			TireName:     "Tire",
			Quantity:     4,
			ReceivedDate: now,
			Status:       "returned",
			ReturnedDate: &retDate,
			CreatedBy:    userID,
		}
		if err := store.Create(order); err != nil {
			t.Fatalf("Create returned %d: %v", i, err)
		}
	}

	total, stored, returned, err := store.CountByStatus()
	if err != nil {
		t.Fatalf("CountByStatus: %v", err)
	}
	if total != 5 {
		t.Errorf("total = %d, want 5", total)
	}
	if stored != 3 {
		t.Errorf("stored = %d, want 3", stored)
	}
	if returned != 2 {
		t.Errorf("returned = %d, want 2", returned)
	}
}
