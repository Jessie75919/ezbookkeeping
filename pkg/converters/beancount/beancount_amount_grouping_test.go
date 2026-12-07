package beancount

import (
	"testing"

	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
)

func TestBeancountPostingThousandsGrouping(t *testing.T) {
	ctx := core.NewNullContext()
	tests := []struct {
		amount string
		want   string
	}{
		{"-1,234,567.89", "-1234567.89"},
		{"(1,234.50 + 2,000) / 2", "1617.25"},
		{"1,23", ""},
		{",123", ""},
		{"1,,234", ""},
		{"1.2,34", ""},
		{"1,234 + 5,67", ""},
	}

	for _, tt := range tests {
		t.Run(tt.amount, func(t *testing.T) {
			reader, err := createNewBeancountDataReader(ctx, []byte("2024-01-01 *\n  Assets:TestAccount "+tt.amount+" CNY\n"))
			if err != nil {
				t.Fatal(err)
			}
			data, err := reader.read(ctx)
			if tt.want == "" {
				if err == nil || err.Error() != errs.ErrAmountInvalid.Message {
					t.Fatalf("expected invalid amount, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := data.Transactions[0].Postings[0].Amount; got != tt.want {
				t.Fatalf("amount = %s, want %s", got, tt.want)
			}
		})
	}
}
