package qif

import (
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/converters/converter"
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestQIFImportPreservesSlashInTransferAccountNames(t *testing.T) {
	ctx := core.NewNullContext()
	user := &models.User{Uid: 1234567890, DefaultCurrency: "USD"}

	for _, category := range []string{"[Savings/Travel]", "[Savings/Travel]/Business"} {
		t.Run(category, func(t *testing.T) {
			data := []byte("!Type:Bank\nD2024-09-02\nT-5.00\nL" + category + "\n^\n")
			transactions, _, _, _, _, _, err := QifYearMonthDayTransactionDataImporter.ParseImportedData(
				ctx, user, data, time.UTC, converter.DefaultImporterOptions, nil, nil, nil, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(transactions) != 1 {
				t.Fatalf("got %d transactions, want 1", len(transactions))
			}
			got := transactions[0]
			if got.Type != models.TRANSACTION_DB_TYPE_TRANSFER_OUT || got.OriginalDestinationAccountName != "Savings/Travel" {
				t.Fatalf("got type %v and destination %q, want transfer to Savings/Travel", got.Type, got.OriginalDestinationAccountName)
			}
		})
	}
}
