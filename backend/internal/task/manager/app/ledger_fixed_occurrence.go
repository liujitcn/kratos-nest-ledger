package app

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/liujitcn/kratos-kit/transport/cron"
	biz "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/i18n"
)

// LedgerFixedOccurrenceTaskName 是固定支出发生记录生成任务的稳定调用目标。
const LedgerFixedOccurrenceTaskName = "manager.app.LedgerFixedOccurrence"

var _ cron.TaskExec = (*LedgerFixedOccurrenceTask)(nil)

// LedgerFixedOccurrenceTask 扫描到期的固定支出规则并生成发生记录。
type LedgerFixedOccurrenceTask struct {
	occurrenceCase *biz.LedgerFixedOccurrenceCase
}

// NewLedgerFixedOccurrenceTask 创建固定支出发生记录生成任务。
func NewLedgerFixedOccurrenceTask(occurrenceCase *biz.LedgerFixedOccurrenceCase) *LedgerFixedOccurrenceTask {
	return &LedgerFixedOccurrenceTask{occurrenceCase: occurrenceCase}
}

// Exec 扫描到期规则，在成功和失败日志中记录已生成的条数。
func (t *LedgerFixedOccurrenceTask) Exec(ctx context.Context, _ map[string]string) ([]string, error) {
	generated, err := t.occurrenceCase.ScanDueRules(ctx, time.Now())
	params := map[string]string{"Count": strconv.Itoa(generated)}
	if err != nil {
		return nil, fmt.Errorf("%s\n%w", i18n.EncodeMessage("manager.ledger.job.error.fixed_occurrence_scan_failed", params), err)
	}
	return []string{i18n.EncodeMessage("manager.ledger.job.result.fixed_occurrences_generated", params)}, nil
}
