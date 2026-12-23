// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later

package export

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"

	"github.com/James-HoneyBadger/hb-sunrise/pkg/converters/msmoney"
)

// frozenGoldenData exercises the six frozen writers with a transfer, a
// resolved cross-currency transfer, a formula-like memo and quoted text. The
// expected bytes below are a regression lock: changing them is a compatible
// export decision that needs explicit approval.
func frozenGoldenData() *msmoney.ExtractedData {
	day := time.Date(2024, 3, 5, 0, 0, 0, 0, time.UTC)

	return &msmoney.ExtractedData{
		Accounts: []msmoney.ExtractedAccount{{Name: "Checking", Currency: "USD"}, {Name: "Savings", Currency: "USD"}, {Name: "Euro", Currency: "EUR"}},
		Transactions: []msmoney.ExtractedTransaction{
			{Time: day, Type: msmoney.ExtractedTypeExpense, Account: "Checking", Currency: "USD", Amount: 1234, Category: "Food", SubCategory: "Groceries", Memo: "Milk, \"2%\"\nand eggs", Payee: "Corner Shop"},
			{Time: day, Type: msmoney.ExtractedTypeIncome, Account: "Checking", Currency: "USD", Amount: 500000, Category: "Salary", SubCategory: "Pay", Memo: "=Salary", Payee: "Employer"},
			{Time: day, Type: msmoney.ExtractedTypeTransfer, Account: "Checking", Currency: "USD", Amount: 10000, TransferAccount: "Savings", TransferCurrency: "USD", TransferAmount: 10000, Memo: "Move"},
			{Time: day, Type: msmoney.ExtractedTypeTransfer, Account: "Checking", Currency: "USD", Amount: 15000, TransferAccount: "Euro", TransferCurrency: "EUR", TransferAmount: 13725, Memo: "FX move"},
		},
	}
}

func TestFrozenFormatsKeepExactBytes(t *testing.T) {
	testCases := []struct {
		name     string
		write    func(*bytes.Buffer) error
		expected string
	}{
		{name: "csv", write: func(b *bytes.Buffer) error { return WriteCSV(b, frozenGoldenData()) }, expected: "\ufeffDate,Type,Account,Currency,Amount,Transfer Account,Category,Subcategory,Memo\n2024-03-05,Expense,Checking,USD,-12.34,,Food,Groceries,\"Milk, \"\"2%\"\"\nand eggs\"\n2024-03-05,Income,Checking,USD,5000.00,,Salary,Pay,'=Salary\n2024-03-05,Transfer,Checking,USD,-100.00,Savings,,,Move\n2024-03-05,Transfer,Checking,USD,-150.00,Euro,,,FX move\n"},
		{name: "tsv", write: func(b *bytes.Buffer) error { return WriteTSV(b, frozenGoldenData()) }, expected: "\ufeffDate\tType\tAccount\tCurrency\tAmount\tTransfer Account\tCategory\tSubcategory\tMemo\n2024-03-05\tExpense\tChecking\tUSD\t-12.34\t\tFood\tGroceries\t\"Milk, \"\"2%\"\"\nand eggs\"\n2024-03-05\tIncome\tChecking\tUSD\t5000.00\t\tSalary\tPay\t'=Salary\n2024-03-05\tTransfer\tChecking\tUSD\t-100.00\tSavings\t\t\tMove\n2024-03-05\tTransfer\tChecking\tUSD\t-150.00\tEuro\t\t\tFX move\n"},
		{name: "honeyledger", write: func(b *bytes.Buffer) error { return WriteHoneyLedgerCSV(b, frozenGoldenData()) }, expected: "Time,Timezone,Type,Category,Sub Category,Account,Account Currency,Amount,Account2,Account2 Currency,Account2 Amount,Geographic Location,Tags,Description\n2024-03-05 00:00:00,+00:00,Expense,Food,Groceries,Checking,USD,12.34,,,,,,\"Milk, \"\"2%\"\"\nand eggs\"\n2024-03-05 00:00:00,+00:00,Income,Salary,Pay,Checking,USD,5000.00,,,,,,'=Salary\n2024-03-05 00:00:00,+00:00,Transfer,,,Checking,USD,100.00,Savings,USD,100.00,,,Move\n2024-03-05 00:00:00,+00:00,Transfer,,,Checking,USD,150.00,Euro,EUR,137.25,,,FX move\n"},
		{name: "qif", write: func(b *bytes.Buffer) error { return WriteQIF(b, frozenGoldenData()) }, expected: "!Account\nNChecking\nTBank\n^\n!Type:Bank\nD03/05/2024\nT-12.34\nPCorner Shop\nMMilk, \"2%\" and eggs\nLFood:Groceries\n^\nD03/05/2024\nT5000.00\nPEmployer\nM=Salary\nLSalary:Pay\n^\nD03/05/2024\nT-100.00\nPMove\nMMove\nL[Savings]\n^\nD03/05/2024\nT-150.00\nPFX move\nMFX move\nL[Euro]\n^\n!Account\nNEuro\nTBank\n^\n!Type:Bank\nD03/05/2024\nT137.25\nPFX move\nMFX move\nL[Checking]\n^\n!Account\nNSavings\nTBank\n^\n!Type:Bank\nD03/05/2024\nT100.00\nPMove\nMMove\nL[Checking]\n^\n"},
		{name: "json", write: func(b *bytes.Buffer) error { return WriteJSON(b, "HB SunRise test", frozenGoldenData()) }, expected: "{\n  \"source\": \"HB SunRise test\",\n  \"accounts\": [\n    {\n      \"name\": \"Checking\",\n      \"currency\": \"USD\"\n    },\n    {\n      \"name\": \"Savings\",\n      \"currency\": \"USD\"\n    },\n    {\n      \"name\": \"Euro\",\n      \"currency\": \"EUR\"\n    }\n  ],\n  \"transactions\": [\n    {\n      \"date\": \"2024-03-05\",\n      \"type\": \"Expense\",\n      \"account\": \"Checking\",\n      \"currency\": \"USD\",\n      \"amount\": \"-12.34\",\n      \"category\": \"Food\",\n      \"subcategory\": \"Groceries\",\n      \"memo\": \"Milk, \\\"2%\\\"\\nand eggs\",\n      \"payee\": \"Corner Shop\"\n    },\n    {\n      \"date\": \"2024-03-05\",\n      \"type\": \"Income\",\n      \"account\": \"Checking\",\n      \"currency\": \"USD\",\n      \"amount\": \"5000.00\",\n      \"category\": \"Salary\",\n      \"subcategory\": \"Pay\",\n      \"memo\": \"=Salary\",\n      \"payee\": \"Employer\"\n    },\n    {\n      \"date\": \"2024-03-05\",\n      \"type\": \"Transfer\",\n      \"account\": \"Checking\",\n      \"currency\": \"USD\",\n      \"amount\": \"-100.00\",\n      \"transferAccount\": \"Savings\",\n      \"memo\": \"Move\"\n    },\n    {\n      \"date\": \"2024-03-05\",\n      \"type\": \"Transfer\",\n      \"account\": \"Checking\",\n      \"currency\": \"USD\",\n      \"amount\": \"-150.00\",\n      \"transferAccount\": \"Euro\",\n      \"memo\": \"FX move\"\n    }\n  ],\n  \"skippedRows\": 0\n}\n"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, testCase.write(&out))
			assert.Equal(t, testCase.expected, out.String())
		})
	}
}

func TestSourceSideFormatsNeverFabricateUnresolvedCrossCurrencyAmounts(t *testing.T) {
	data := frozenGoldenData()
	data.Transactions[3].TransferAmount = 0

	report := msmoney.ValidateTransactions(data)
	foundFallback := false

	for _, finding := range report.Findings {
		if finding.Kind == msmoney.FindingTransferAmountFallback {
			foundFallback = true
			assert.Equal(t, msmoney.SeverityUncertain, finding.Severity, "an inferred receiving amount is not proof")
		}
	}

	assert.True(t, foundFallback, "ambiguous cross-currency transfer must keep its receiving amount unknown")

	for name, write := range map[string]func(*bytes.Buffer) error{
		"csv":  func(b *bytes.Buffer) error { return WriteCSV(b, data) },
		"tsv":  func(b *bytes.Buffer) error { return WriteTSV(b, data) },
		"json": func(b *bytes.Buffer) error { return WriteJSON(b, "HB SunRise test", data) },
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, write(&out))
			text := out.String()
			assert.Contains(t, text, "150.00", "the source row amount is preserved")
			assert.Contains(t, text, "Euro", "the transfer account is preserved")
			assert.NotContains(t, text, "137.25", "no receiving amount is invented")
		})
	}

	var out bytes.Buffer
	assert.ErrorContains(t, WriteHoneyLedgerCSV(&out, data), "unresolved cross-currency")
	assert.Empty(t, out.String())

	out.Reset()
	assert.ErrorContains(t, WriteQIF(&out, data), "unresolved cross-currency")
	assert.Empty(t, out.String())
}

func TestTextFormatsPreserveExtremeAmountPrecision(t *testing.T) {
	day := time.Date(2024, 3, 5, 0, 0, 0, 0, time.UTC)
	data := &msmoney.ExtractedData{
		Accounts:     []msmoney.ExtractedAccount{{Name: "Checking", Currency: "USD"}},
		Transactions: []msmoney.ExtractedTransaction{{Time: day, Type: msmoney.ExtractedTypeIncome, Account: "Checking", Currency: "USD", Amount: math.MaxInt64, Memo: "large"}},
	}

	assert.Equal(t, "92233720368547758.07", formatAmount(math.MaxInt64))

	var csvOut bytes.Buffer
	require.NoError(t, WriteCSV(&csvOut, data))
	assert.Contains(t, csvOut.String(), "92233720368547758.07")

	var jsonOut bytes.Buffer
	require.NoError(t, WriteJSON(&jsonOut, "test", data))
	assert.Contains(t, jsonOut.String(), `"amount": "92233720368547758.07"`)

	var honeyOut bytes.Buffer
	require.NoError(t, WriteHoneyLedgerCSV(&honeyOut, data))
	assert.Contains(t, honeyOut.String(), ",92233720368547758.07,")

	var qifOut bytes.Buffer
	require.NoError(t, WriteQIF(&qifOut, data))
	assert.Contains(t, qifOut.String(), "T92233720368547758.07\n")
}

func TestXLSXRetainsDocumentedFloatConversionLimitation(t *testing.T) {
	day := time.Date(2024, 3, 5, 0, 0, 0, 0, time.UTC)
	const amount = int64(9007199254740993) // exact minor units beyond float64 integer precision
	data := &msmoney.ExtractedData{
		Accounts:     []msmoney.ExtractedAccount{{Name: "Checking", Currency: "USD"}},
		Transactions: []msmoney.ExtractedTransaction{{Time: day, Type: msmoney.ExtractedTypeIncome, Account: "Checking", Currency: "USD", Amount: amount}},
	}

	var out bytes.Buffer
	require.NoError(t, WriteXLSX(&out, data))

	file, err := excelize.OpenReader(&out)
	require.NoError(t, err)
	defer file.Close()

	rows, err := file.GetRows("Transactions")
	require.NoError(t, err)
	require.Len(t, rows, 2)
	// The CSV text format keeps every digit; XLSX currently converts through
	// float64, so this test documents the limitation without changing bytes.
	var csvOut bytes.Buffer
	require.NoError(t, WriteCSV(&csvOut, data))
	assert.Contains(t, csvOut.String(), "90071992547409.93")
	assert.NotEqual(t, "90071992547409.93", rows[1][4])
}

func TestFrozenCSVHeaderAndColumnsStayStable(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, WriteCSV(&out, frozenGoldenData()))
	lines := strings.Split(strings.TrimPrefix(out.String(), "\ufeff"), "\n")
	assert.Equal(t, "Date,Type,Account,Currency,Amount,Transfer Account,Category,Subcategory,Memo", lines[0])
}
