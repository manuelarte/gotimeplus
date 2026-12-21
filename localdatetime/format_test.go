package localdatetime

import (
	"fmt"
	"testing"
	"time"

	"github.com/manuelarte/gotimeplus/localdate"
	"github.com/manuelarte/gotimeplus/localtime"
)

func TestParseAndString(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"0000-01-01T00:00:00", "2024-02-29T23:59:59.123456789"} {
		value, err := Parse(text)
		if err != nil || value.String() != text {
			t.Errorf("Parse(%q) = %v, %v", text, value, err)
		}
	}

	for _, text := range []string{
		"2023-02-29T00:00:00", "2024-02-29 12:00:00", "2024-02-29T25:00:00", "2024-02-29T12:00:00Z",
	} {
		value, err := Parse(text)
		if err == nil || value != nil {
			t.Errorf("Parse(%q) = %v, %v; want error", text, value, err)
		}
	}

	if got := New(2024, time.February, 30, 25, 0, 0, 0).String(); got != "2024-02-30T25:00:00" {
		t.Errorf("String() = %q, want raw fields", got)
	}
}

func TestStringWithCustomComponents(t *testing.T) {
	t.Parallel()

	date := misleadingDate{localdate.New(2024, time.February, 30)}

	value := NewFrom(date, localtime.New(0, 0, 0, 0))
	if got, want := value.String(), "2024-02-30T00:00:00"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

type misleadingDate struct{ localdate.LocalDate }

func (misleadingDate) String() string { return "2024-02-29" }

func ExampleParse() {
	datetime, err := Parse("2024-02-29T12:34:56")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(datetime)
	// Output: 2024-02-29T12:34:56
}
