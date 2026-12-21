package localtime

import (
	"fmt"
	"testing"
)

func TestParseAndString(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"00:00:00":           "00:00:00",
		"23:59:59.123456789": "23:59:59.123456789",
		"12:34:56.1200":      "12:34:56.12",
	}
	for text, want := range tests {
		value, err := Parse(text)
		if err != nil || value.String() != want {
			t.Errorf("Parse(%q) = %v, %v; want %q", text, value, err, want)
		}
	}

	for _, text := range []string{"25:00:00", "12:60:00", "12:00", "12:00:00Z", "12:00:00.1234567890", "12:00:00,1"} {
		value, err := Parse(text)
		if err == nil || value != nil {
			t.Errorf("Parse(%q) = %v, %v; want error", text, value, err)
		}
	}

	if got := New(25, 0, 0, 0).String(); got != "25:00:00" {
		t.Errorf("String() = %q, want raw fields", got)
	}

	if got := New(0, 0, 0, -1).String(); got != "00:00:00.-1" {
		t.Errorf("String() = %q, want raw nanoseconds", got)
	}
}

func ExampleParse() {
	clock, err := Parse("12:34:56.123")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(clock)
	// Output: 12:34:56.123
}
