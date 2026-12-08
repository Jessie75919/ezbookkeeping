package ofx

import (
	"fmt"
	"testing"
	"time"

	"github.com/mayswind/ezbookkeeping/pkg/converters/converter"
	"github.com/mayswind/ezbookkeeping/pkg/core"
	"github.com/mayswind/ezbookkeeping/pkg/models"
)

func TestOFXImportKeepsTransactionsWithTheirStatementAccounts(t *testing.T) {
	for _, tt := range []struct {
		name, responseSet, wrapper, statement, account, transactionType string
	}{
		{"bank", "BANKMSGSRSV1", "STMTTRNRS", "STMTRS", "BANKACCTFROM", "DEBIT"},
		{"credit card", "CREDITCARDMSGSRSV1", "CCSTMTTRNRS", "CCSTMTRS", "CCACCTFROM", "DEBIT"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			makeStatement := func(accountID, date, amount string) string {
				return fmt.Sprintf("<%[1]s><TRNUID>%[5]s</TRNUID><%[2]s><CURDEF>USD</CURDEF><%[3]s><ACCTID>%[5]s</ACCTID></%[3]s><BANKTRANLIST><STMTTRN><TRNTYPE>%[4]s</TRNTYPE><DTPOSTED>%[6]s</DTPOSTED><TRNAMT>%[7]s</TRNAMT></STMTTRN></BANKTRANLIST></%[2]s></%[1]s>",
					tt.wrapper, tt.statement, tt.account, tt.transactionType, accountID, date, amount)
			}
			input := "<OFX><" + tt.responseSet + ">" +
				makeStatement("account-a", "20240901", "-1.00") +
				makeStatement("account-b", "20240902", "-2.00") +
				"</" + tt.responseSet + "></OFX>"
			user := &models.User{Uid: 1234567890, DefaultCurrency: "USD"}

			transactions, _, _, _, _, _, err := OFXTransactionDataImporter.ParseImportedData(
				core.NewNullContext(), user, []byte(input), time.UTC, converter.DefaultImporterOptions, nil, nil, nil, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			got := make(map[string]int64)
			for _, transaction := range transactions {
				got[transaction.OriginalSourceAccountName] += transaction.Amount
			}
			if len(transactions) != 2 || got["account-a"] != 100 || got["account-b"] != 200 {
				t.Fatalf("got %d transactions with amounts %v, want account-a:100 and account-b:200", len(transactions), got)
			}
		})
	}
}
