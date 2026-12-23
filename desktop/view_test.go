// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/James-HoneyBadger/hb-sunrise/pkg/converters/msmoney"
	"github.com/James-HoneyBadger/hb-sunrise/pkg/converters/msmoney/synthetic"
)

// buildTestView extracts the synthetic database and builds the workspace
// views the desktop app derives from it.
func buildTestView(t *testing.T) *extractionView {
	t.Helper()

	data := synthetic.MoneyFile()
	extracted, err := msmoney.ExtractMicrosoftMoneyData(appContext{Context: context.Background()}, data)

	if err != nil {
		t.Fatalf("extract synthetic database: %v", err)
	}

	return buildExtractionView("synthetic.mny", data, extracted, msmoney.ValidateTransactions(extracted), time.Now())
}

func TestBuildExtractionViewProvenance(t *testing.T) {
	view := buildTestView(t)

	if view.File.Name != "synthetic.mny" {
		t.Errorf("file name = %q, want synthetic.mny", view.File.Name)
	}

	if len(view.File.Sha256) != 64 {
		t.Errorf("sha256 = %q, want 64 hex characters", view.File.Sha256)
	}
}

func TestBuildExtractionViewCategories(t *testing.T) {
	view := buildTestView(t)

	if len(view.Categories) == 0 {
		t.Fatal("categories view is empty, want the categorized transactions")
	}

	var counted, expense, income int64

	for _, category := range view.Categories {
		if category.Count <= 0 {
			t.Errorf("category %q count = %d, want positive", category.Path, category.Count)
		}

		counted += int64(category.Count)
		expense += category.Expense
		income += category.Income
	}

	// The synthetic database holds two categorized transactions: groceries
	// and rent. The engine reports expense amounts as positive magnitudes.
	if counted != 2 {
		t.Errorf("categorized transaction count = %d, want 2", counted)
	}

	if expense != 5000 || income != 0 {
		t.Errorf("expense = %d income = %d, want 5000 and 0", expense, income)
	}
}

func TestBuildExtractionViewTransfers(t *testing.T) {
	view := buildTestView(t)

	// Money stores both sides of a transfer; the engine keeps the outgoing
	// side only, with the receiving side's own amount attached.
	if len(view.Transfers) != 1 {
		t.Fatalf("transfers = %d, want 1", len(view.Transfers))
	}

	transfer := view.Transfers[0]

	if transfer.Account != "Checking" || transfer.TransferAccount != "Savings" {
		t.Errorf("transfer accounts = %q -> %q, want Checking -> Savings", transfer.Account, transfer.TransferAccount)
	}

	if transfer.Amount != 10000 || transfer.TransferAmount != 10000 {
		t.Errorf("transfer amounts = %d / %d, want 10000 / 10000", transfer.Amount, transfer.TransferAmount)
	}

	if !transfer.Matched {
		t.Errorf("synthetic transfer should carry a matched receiving amount: %+v", transfer)
	}
}

func TestBuildExtractionViewSplits(t *testing.T) {
	view := buildTestView(t)

	if len(view.Splits) != 2 {
		t.Fatalf("splits = %d, want 2 fragments", len(view.Splits))
	}

	for _, fragment := range view.Splits {
		if fragment.ParentHandle == 0 || fragment.ParentHandle != view.Splits[0].ParentHandle || fragment.SourceHandle == 0 || fragment.SourceAmount == 0 {
			t.Errorf("missing exact source provenance: %+v", fragment)
		}
		if fragment.Account == "" {
			t.Errorf("split fragment has empty account: %+v", fragment)
		}
	}
}

func TestBuildExtractionViewPayees(t *testing.T) {
	view := buildTestView(t)

	byName := make(map[string]payeeSummaryView, len(view.Payees))

	for _, payee := range view.Payees {
		byName[payee.Name] = payee
	}

	groceria, ok := byName["Groceria Market"]

	if !ok {
		t.Fatalf("payees = %+v, want Groceria Market", view.Payees)
	}

	if groceria.Count != 1 || groceria.Expense != 3000 {
		t.Errorf("Groceria Market = %+v, want 1 transaction of 30.00", groceria)
	}

	landlord, ok := byName["Landlord"]

	if !ok {
		t.Fatalf("payees = %+v, want Landlord", view.Payees)
	}

	if landlord.Count != 1 || landlord.Expense != 2000 {
		t.Errorf("Landlord = %+v, want 1 transaction of 20.00", landlord)
	}
}

func TestBuildExtractionViewAccountFlagsAndSummary(t *testing.T) {
	view := buildTestView(t)

	byName := make(map[string]accountView, len(view.Accounts))

	for _, account := range view.Accounts {
		byName[account.Name] = account
	}

	oldJoint, ok := byName["Old Joint"]

	if !ok {
		t.Fatalf("accounts = %+v, want Old Joint", view.Accounts)
	}

	if !oldJoint.Closed {
		t.Errorf("Old Joint should carry its closed flag: %+v", oldJoint)
	}

	if byName["Checking"].Closed || byName["Savings"].Closed {
		t.Errorf("active accounts should not be closed: %+v", view.Accounts)
	}

	summary := view.ValidationSummary

	if summary.TransactionCount != 3 || summary.ExpenseCount != 2 || summary.TransferCount != 1 {
		t.Errorf("summary = %+v, want 3 transactions: 2 expenses and 1 transfer", summary)
	}

	if summary.ExpenseTotal != 5000 {
		t.Errorf("expense total = %d, want 5000", summary.ExpenseTotal)
	}
}

func TestBuildExtractionViewStructuredSkippedAndCalculatedTotals(t *testing.T) {
	view := buildTestView(t)

	if view.Skipped != 3 || view.SkippedBreakdown != (skippedBreakdownView{SplitTotals: 1, Investments: 1, TransferReceivingSide: 1}) {
		t.Fatalf("skipped = %d %+v, want 3 with split total, investment and receiving side", view.Skipped, view.SkippedBreakdown)
	}

	if len(view.ValidationSummary.CurrencyTotals) != 1 {
		t.Fatalf("currency totals = %+v", view.ValidationSummary.CurrencyTotals)
	}

	total := view.ValidationSummary.CurrencyTotals[0]

	if total.Currency != "USD" || total.Income != "0" || total.Expense != "5000" {
		t.Fatalf("calculated USD total = %+v, want income 0 expense 5000", total)
	}

	wire, err := json.Marshal(view)

	if err != nil {
		t.Fatal(err)
	}

	text := string(wire)

	for _, field := range []string{`"skippedBreakdown":{"splitTotals":1`, `"currencyTotals":[{"currency":"USD","income":"0","expense":"5000"}]`} {
		if !strings.Contains(text, field) {
			t.Errorf("wire view missing %s", field)
		}
	}
}

func TestBuildExtractionViewMixedCurrencyTotalsStaySeparate(t *testing.T) {
	day := time.Date(2024, 3, 5, 0, 0, 0, 0, time.UTC)
	data := &msmoney.ExtractedData{
		Accounts: []msmoney.ExtractedAccount{{Name: "Dollars", Currency: "USD"}, {Name: "Euros", Currency: "EUR"}},
		Transactions: []msmoney.ExtractedTransaction{
			{Time: day, Type: msmoney.ExtractedTypeIncome, Account: "Dollars", Currency: "USD", Amount: 9223372036854775807},
			{Time: day, Type: msmoney.ExtractedTypeExpense, Account: "Euros", Currency: "EUR", Amount: 123},
		},
	}
	view := buildExtractionView("mixed.mny", []byte("source"), data, msmoney.ValidateTransactions(data), time.Now())

	if len(view.ValidationSummary.CurrencyTotals) != 2 {
		t.Fatalf("currency totals = %+v", view.ValidationSummary.CurrencyTotals)
	}

	if view.ValidationSummary.CurrencyTotals[0] != (currencyTotalView{Currency: "EUR", Income: "0", Expense: "123"}) ||
		view.ValidationSummary.CurrencyTotals[1] != (currencyTotalView{Currency: "USD", Income: "9223372036854775807", Expense: "0"}) {
		t.Fatalf("currency totals = %+v", view.ValidationSummary.CurrencyTotals)
	}

	if !view.ValidationSummary.TotalsUnavailable || view.ValidationSummary.IncomeTotal != 0 || view.ValidationSummary.ExpenseTotal != 0 {
		t.Fatalf("legacy mixed-currency totals should be unavailable, got %+v", view.ValidationSummary)
	}
}
