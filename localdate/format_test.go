package localdate

import (
	"fmt"
	"testing"
	"time"
)

func TestParseAndString(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		text    string
		wantErr bool
	}{
		"year zero":        {text: "0000-01-01"},
		"leap day":         {text: "2024-02-29"},
		"last year":        {text: "9999-12-31"},
		"non-leap day":     {text: "2023-02-29", wantErr: true},
		"invalid day":      {text: "2024-02-30", wantErr: true},
		"invalid month":    {text: "2024-13-01", wantErr: true},
		"unpadded month":   {text: "2024-1-01", wantErr: true},
		"time zone suffix": {text: "2024-01-01Z", wantErr: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			value, err := Parse(test.text)
			if test.wantErr {
				if err == nil || value != nil {
					t.Errorf("Parse(%q) = %v, %v; want error", test.text, value, err)
				}

				return
			}

			if err != nil || value == nil {
				t.Fatalf("Parse(%q) = %v, %v; want valid date", test.text, value, err)
			}

			if got := value.String(); got != test.text {
				t.Errorf("String() = %q, want %q", got, test.text)
			}
		})
	}
}

func TestStringOutOfRange(t *testing.T) {
	t.Parallel()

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
