package localdate

import (
	"fmt"
	"testing"
	"time"
)

func TestParseAndString(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"0000-01-01", "2024-02-29", "9999-12-31"} {
		value, err := Parse(text)
		if err != nil || value.String() != text {
			t.Errorf("Parse(%q) = %v, %v", text, value, err)
		}
	}

	for _, text := range []string{"2023-02-29", "2024-02-30", "2024-13-01", "2024-1-01", "2024-01-01Z"} {
		value, err := Parse(text)
		if err == nil || value != nil {
			t.Errorf("Parse(%q) = %v, %v; want error", text, value, err)
		}
	}

	if got := New(2024, time.February, 30).String(); got != "2024-02-30" {
		t.Errorf("String() = %q, want raw fields", got)
	}
}

func ExampleParse() {
	date, err := Parse("2024-02-29")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(date)
	// Output: 2024-02-29
}
