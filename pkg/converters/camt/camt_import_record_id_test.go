package camt

import (
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/converters/converter"
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/errs"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestCamtImportReportsEntryWithoutTransactionDetails(t *testing.T) {
	for _, tc := range []struct {
		name, details string
	}{
		{"without entry details", ""},
		{"empty entry details", "<NtryDtls/>"},
		{"one transaction detail", "<NtryDtls><TxDtls/></NtryDtls>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := `<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02"><BkToCstmrStmt><Stmt>
				<Acct><Id><IBAN>synthetic-account</IBAN></Id><Ccy>USD</Ccy></Acct>
				<Ntry><Amt Ccy="USD">1.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><BookgDt><Dt>2024-09-01</Dt></BookgDt></Ntry>
				<Ntry><Amt Ccy="USD">2.00</Amt><CdtDbtInd>CRDT</CdtDbtInd>` + tc.details + `</Ntry>
				</Stmt></BkToCstmrStmt></Document>`
			user := &models.User{Uid: 1234567890, DefaultCurrency: "USD"}
			_, _, _, _, _, _, err := Camt053TransactionDataImporter.ParseImportedData(
				core.NewNullContext(), user, []byte(input), time.UTC, converter.DefaultImporterOptions, nil, nil, nil, nil, nil)
			importErr, ok := err.(*errs.Error)
			if !ok || importErr.Message != errs.ErrMissingTransactionTime.Message {
				t.Fatalf("expected missing booking time, got %v", err)
			}
			errorContext, ok := importErr.Context.(*errs.ImportErrorContext)
			if !ok || errorContext.RecordId != "statement:1-entry:2-record:1" {
				t.Fatalf("error context = %+v, want statement:1-entry:2-record:1", importErr.Context)
			}
		})
	}
}
