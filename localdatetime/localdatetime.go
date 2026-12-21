// Package localdatetime provides LocalDateTime, storing a date + time, timezone independent.
// Same concept as https://docs.oracle.com/javase/8/docs/api/java/time/LocalDateTime.html.
package localdatetime

import (
	"time"

	"github.com/manuelarte/gotimeplus/localdate"
	"github.com/manuelarte/gotimeplus/localtime"
)

var _ LocalDateTime = new(localDateTime)

type (
	// LocalDateTime represents a date + time, without a timezone.
	LocalDateTime interface {
		// After reports whether the LocalDateTime is after the given other LocalDateTime.
		After(other LocalDateTime) bool
		// Before reports whether the LocalDateTime is before the given other LocalDateTime.
		Before(other LocalDateTime) bool
		// Equal reports whether the LocalDateTime is equal to the given other LocalDateTime.
		Equal(other LocalDateTime) bool
		// String formats the local date and time.
		String() string
		// ToTime converts the LocalDateTime to a time.Time in the provided location.
		ToTime(loc *time.Location) time.Time
	}

	//go:structinit
	localDateTime struct {
		ld localdate.LocalDate
		lt localtime.LocalTime
	}
)

// New constructs a LocalDateTime from date and time fields.
// Out-of-range fields are retained and normalized by ToTime and comparisons,
// like [time.Date].
func New(year int, month time.Month, day, hour, minutes, sec, nsec int) LocalDateTime {
	return NewFrom(localdate.New(year, month, day), localtime.New(hour, minutes, sec, nsec))
}

// NewFrom LocalDateTime from localDate and localTime.
func NewFrom(ld localdate.LocalDate, lt localtime.LocalTime) LocalDateTime {
	return &localDateTime{
		ld: ld,
		lt: lt,
	}
}

// FromTime converts [time.Time] to LocalDate.
func FromTime(t time.Time) LocalDateTime {
	return NewFrom(
		localdate.FromTime(t),
		localtime.New(t.Hour(), t.Minute(), t.Second(), t.Nanosecond()),
	)
}

func (ldt localDateTime) After(other LocalDateTime) bool {
	return ldt.ToTime(time.UTC).After(other.ToTime(time.UTC))
}

func (ldt localDateTime) Before(other LocalDateTime) bool {
	return ldt.ToTime(time.UTC).Before(other.ToTime(time.UTC))
}

func (ldt localDateTime) Equal(other LocalDateTime) bool {
	return ldt.ToTime(time.UTC).Equal(other.ToTime(time.UTC))
}

func (ldt localDateTime) ToTime(loc *time.Location) time.Time {
	return time.Date(ldt.ld.Year(), ldt.ld.Month(), ldt.ld.Day(),
		ldt.lt.Hour(), ldt.lt.Min(), ldt.lt.Sec(), ldt.lt.Nanosecond(), loc)
}
