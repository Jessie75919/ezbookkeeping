package iif

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/converters/converter"
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func makeIIFSplitFixture(splitCount, parentAmount int) []byte {
	var input strings.Builder
	input.WriteString("!TRNS\tDATE\tACCNT\tAMOUNT\n!SPL\tDATE\tACCNT\tAMOUNT\n!ENDTRNS\t\t\t\n")
	fmt.Fprintf(&input, "TRNS\t09/01/2024\tsynthetic-source\t-%d.00\n", parentAmount)
	for i := 0; i < splitCount; i++ {
		fmt.Fprintf(&input, "SPL\t09/01/2024\tsynthetic-destination-%d\t1.00\n", i%10)
	}
	input.WriteString("ENDTRNS\t\t\t\n")
	return []byte(input.String())
}

func importIIFSplitFixture(tb testing.TB, splitCount int, input []byte) {
	tb.Helper()
	user := &models.User{Uid: 1234567890, DefaultCurrency: "USD"}
	transactions, _, _, _, _, _, err := IifTransactionDataFileImporter.ParseImportedData(
		core.NewNullContext(), user, input, time.UTC, converter.DefaultImporterOptions, nil, nil, nil, nil, nil)
	if err != nil || len(transactions) != splitCount {
		tb.Fatalf("got %d transactions and %v, want %d transactions", len(transactions), err, splitCount)
	}
}

func TestIIFImportValidatesWholeSplitTransactionBeforeReturningRows(t *testing.T) {
	importIIFSplitFixture(t, 3, makeIIFSplitFixture(3, 3))

	user := &models.User{Uid: 1234567890, DefaultCurrency: "USD"}
	transactions, _, _, _, _, _, err := IifTransactionDataFileImporter.ParseImportedData(
		core.NewNullContext(), user, makeIIFSplitFixture(3, 4), time.UTC, converter.DefaultImporterOptions, nil, nil, nil, nil, nil)
	if err == nil || err.Error() != errs.ErrNotSupportedSplitTransactions.Message || len(transactions) != 0 {
		t.Fatalf("got %d transactions and %v, want unbalanced split error and no transactions", len(transactions), err)
	}
}

func BenchmarkIIFImportSplitTransaction(b *testing.B) {
	for _, splitCount := range []int{500, 2000} {
		b.Run(fmt.Sprintf("%d_splits", splitCount), func(b *testing.B) {
			input := makeIIFSplitFixture(splitCount, splitCount)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				importIIFSplitFixture(b, splitCount, input)
			}
		})
	}
}
