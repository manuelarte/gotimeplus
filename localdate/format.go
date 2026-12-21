package localdate

import (
	"fmt"
	"time"
)

// Parse parses a date in YYYY-MM-DD format.
func Parse(text string) (LocalDate, error) {
	value, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return nil, fmt.Errorf("parse local date: %w", err)
	}

	return FromTime(value), nil
}

// String formats the stored date fields without normalizing them.
func (ld localDate) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", ld.year, ld.month, ld.day)
}
