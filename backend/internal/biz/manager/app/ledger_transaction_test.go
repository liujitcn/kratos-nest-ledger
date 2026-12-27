package app

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
)

// TestParseLedgerDateRange 验证统计和交易共用的日期边界、月份兼容及跨度校验。
func TestParseLedgerDateRange(t *testing.T) {
	var err error
	for _, test := range []struct {
		month, start, end, wantStart, wantEnd string
	}{
		{"2024-02", "", "", "2024-02-01", "2024-03-01"},
		{"2024-03", "2024-02-29", "2024-02-29", "2024-02-29", "2024-03-01"},
		{"", "2024-01-01", "2024-12-31", "2024-01-01", "2025-01-01"},
		{"", "2025-07-01", "2026-06-30", "2025-07-01", "2026-07-01"},
	} {
		var start, end time.Time
		start, end, err = parseLedgerDateRange(test.month, test.start, test.end)
		if err != nil || formatLedgerDate(start) != test.wantStart || formatLedgerDate(end) != test.wantEnd || start.Location() != time.Local || end.Location() != time.Local {
			t.Fatalf("日期范围解析错误：%+v，得到 %v 至 %v，%v", test, start, end, err)
		}
	}
	for _, dates := range [][2]string{
		{"2024-01-01", ""}, {"", "2024-01-01"}, {"2024-02-30", "2024-03-01"},
		{"2024-01-01", "2024-1-2"}, {"2024-01-01T00:00:00Z", "2024-01-01"},
		{"2024-03-02", "2024-03-01"}, {"2024-01-01", "2025-01-01"}, {"2025-07-01", "2026-07-01"},
	} {
		if _, _, err = parseLedgerDateRange("2024-01", dates[0], dates[1]); err == nil {
			t.Fatalf("不应接受日期范围：%v", dates)
		}
	}
}

// TestNewTransactionCreateHistory 验证创建历史的 JSON 快照包含入库后的流水信息。
func TestNewTransactionCreateHistory(t *testing.T) {
	item := &models.LedgerTransaction{ID: 7, TenantID: 1, CreatedBy: 2, PaymentChannelID: 21003, Amount: 11100}
	history, err := newTransactionCreateHistory(item, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if history.BeforeSnapshot != "{}" || history.TransactionID != item.ID || history.ChangedBy != item.CreatedBy {
		t.Fatalf("创建历史不符合预期：%+v", history)
	}
	var snapshot models.LedgerTransaction
	if err = json.Unmarshal([]byte(history.AfterSnapshot), &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.ID != item.ID || snapshot.Amount != item.Amount || snapshot.PaymentChannelID != item.PaymentChannelID {
		t.Fatalf("创建后快照与流水不一致：%s", history.AfterSnapshot)
	}
}
