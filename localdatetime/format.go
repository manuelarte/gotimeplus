package localdatetime

import (
	"errors"
	"fmt"
	"strings"

	"github.com/manuelarte/gotimeplus/localdate"
	"github.com/manuelarte/gotimeplus/localtime"
)

// Parse parses YYYY-MM-DDTHH:MM:SS with an optional fractional second.
func Parse(text string) (LocalDateTime, error) {
	dateText, timeText, ok := strings.Cut(text, "T")
	if !ok {
		return nil, errors.New("parse local date-time: missing T separator")
	}

	date, err := localdate.Parse(dateText)
	if err != nil {
		return nil, fmt.Errorf("parse local date-time: %w", err)
	}

	clock, err := localtime.Parse(timeText)
	if err != nil {
		return nil, fmt.Errorf("parse local date-time: %w", err)
	}

	return NewFrom(date, clock), nil
}

// String formats the stored date and time fields without normalizing them.
func (ldt localDateTime) String() string {
	date := localdate.New(ldt.ld.Year(), ldt.ld.Month(), ldt.ld.Day())
	clock := localtime.New(ldt.lt.Hour(), ldt.lt.Min(), ldt.lt.Sec(), ldt.lt.Nanosecond())

	return date.String() + "T" + clock.String()
}
