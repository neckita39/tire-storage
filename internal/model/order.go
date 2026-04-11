package model

import (
	"fmt"
	"time"
)

// Order represents a tire storage order with decrypted client data.
type Order struct {
	ID            int
	ClientName    string     // decrypted
	ClientPhone   string     // decrypted
	ClientAddress string     // decrypted
	CarPlate      string     // decrypted
	TireName      string
	TireCondition string
	Quantity      int
	WithRims      bool
	Seasonality   string     // "winter", "summer", "allseason", ""
	ReceivedDate  time.Time
	StorageUntil  *time.Time
	Price         *int       // in kopecks, nil if not set
	Status        string     // "stored" or "returned"
	ReturnedDate  *time.Time
	ConsentGiven  bool
	Notes         string
	CreatedBy     int
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// SeasonalityDisplay returns the Russian text for the seasonality.
func (o *Order) SeasonalityDisplay() string {
	switch o.Seasonality {
	case "winter":
		return "Зимняя"
	case "summer":
		return "Летняя"
	case "allseason":
		return "Всесезонная"
	default:
		return ""
	}
}

// StatusDisplay returns the Russian text for the order status.
func (o *Order) StatusDisplay() string {
	switch o.Status {
	case "stored":
		return "На хранении"
	case "returned":
		return "Выдано"
	default:
		return o.Status
	}
}

// PriceDisplay formats the price in rubles with space separator.
// Returns empty string if price is not set.
func (o *Order) PriceDisplay() string {
	if o.Price == nil {
		return ""
	}

	kopecks := *o.Price
	rubles := kopecks / 100
	remainder := kopecks % 100

	// Format with space as thousands separator
	rublesStr := formatWithSpaces(rubles)

	if remainder > 0 {
		return fmt.Sprintf("%s,%02d ₽", rublesStr, remainder)
	}
	return fmt.Sprintf("%s ₽", rublesStr)
}

// WithRimsDisplay returns "Да" or "Нет".
func (o *Order) WithRimsDisplay() string {
	if o.WithRims {
		return "Да"
	}
	return "Нет"
}

// formatWithSpaces formats an integer with space as thousands separator.
func formatWithSpaces(n int) string {
	if n < 0 {
		return "-" + formatWithSpaces(-n)
	}

	str := fmt.Sprintf("%d", n)
	if len(str) <= 3 {
		return str
	}

	// Insert spaces from right to left
	result := make([]byte, 0, len(str)+len(str)/3)
	for i, c := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			result = append(result, ' ')
		}
		result = append(result, byte(c))
	}
	return string(result)
}
