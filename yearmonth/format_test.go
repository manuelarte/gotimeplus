package yearmonth

import (
	"fmt"
	"testing"
)

func TestParseAndString(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"0000-01", "2024-02", "9999-12"} {
		value, err := Parse(text)
		if err != nil || value.String() != text {
			t.Errorf("Parse(%q) = %v, %v", text, value, err)
		}
	}

	for _, text := range []string{"2024-00", "2024-13", "2024-1", "2024-01-01"} {
		value, err := Parse(text)
		if err == nil || value != nil {
			t.Errorf("Parse(%q) = %v, %v; want error", text, value, err)
		}
	}

	if got := New(2024, 13).String(); got != "2024-13" {
		t.Errorf("String() = %q, want raw fields", got)
	}
}

func ExampleParse() {
	month, err := Parse("2024-02")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(month)
	// Output: 2024-02
}
