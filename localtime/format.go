package localtime

import (
	"fmt"
	"strings"
	"time"
)

// Parse parses HH:MM:SS with an optional fractional second of up to nine digits.
func Parse(text string) (LocalTime, error) {
	if len(text) != len("15:04:05") &&
		(len(text) < len("15:04:05.0") || len(text) > len("15:04:05.000000000") || text[8] != '.') {
		return nil, fmt.Errorf("parse local time: invalid format %q", text)
	}

	value, err := time.Parse(time.TimeOnly, text)
	if err != nil {
		return nil, fmt.Errorf("parse local time: %w", err)
	}

	return New(value.Hour(), value.Minute(), value.Second(), value.Nanosecond()), nil
}

// String formats the stored time fields without normalizing them.
func (lt localTime) String() string {
	text := fmt.Sprintf("%02d:%02d:%02d", lt.hour, lt.min, lt.sec)
	if lt.nsec == 0 {
		return text
	}

	if lt.nsec < 0 || lt.nsec >= 1_000_000_000 {
		return fmt.Sprintf("%s.%d", text, lt.nsec)
	}

	return text + "." + strings.TrimRight(fmt.Sprintf("%09d", lt.nsec), "0")
}
