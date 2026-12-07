package qif

import (
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/converters/converter"
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestQIFImportDoesNotSilentlyDropIncompleteFinalEntry(t *testing.T) {
	ctx := core.NewNullContext()
	user := &models.User{Uid: 1234567890, DefaultCurrency: "USD"}
	const entries = "!Type:Bank\nD2024-09-01\nT-5.00\n^\nD2024-09-02\nT25.00\n"
	importFile := func(input string) (models.ImportedTransactionSlice, error) {
		transactions, _, _, _, _, _, err := QifYearMonthDayTransactionDataImporter.ParseImportedData(
			ctx, user, []byte(input), time.UTC, converter.DefaultImporterOptions, nil, nil, nil, nil, nil)
		return transactions, err
	}

	transactions, err := importFile(entries)
	if err == nil || err.Error() != errs.ErrInvalidQIFFile.Message || len(transactions) != 0 {
		t.Fatalf("unterminated final entry: got %d transactions and %v, want invalid file and no transactions", len(transactions), err)
	}

	transactions, err = importFile(entries + "^\n")
	if err != nil || len(transactions) != 2 {
		t.Fatalf("terminated entries: got %d transactions and %v, want two transactions", len(transactions), err)
	}
}
