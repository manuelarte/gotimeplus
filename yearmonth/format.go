package yearmonth

import (
	"fmt"
	"time"
)

// Parse parses a year and month in YYYY-MM format.
func Parse(text string) (YearMonth, error) {
	value, err := time.Parse("2006-01", text)
	if err != nil {
		return nil, fmt.Errorf("parse year-month: %w", err)
	}

	return New(value.Year(), value.Month()), nil
}

// String formats the stored year and month without normalizing them.
func (ym yearMonth) String() string {
	return fmt.Sprintf("%04d-%02d", ym.year, ym.month)
}
