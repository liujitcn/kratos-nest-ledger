package app

import (
	"context"
	"fmt"
	"time"

	"github.com/liujitcn/kratos-kit/transport/cron"
	biz "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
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

// Exec 执行一次固定支出到期扫描并返回生成数量。
func (t *LedgerFixedOccurrenceTask) Exec(ctx context.Context, _ map[string]string) ([]string, error) {
	generated, err := t.occurrenceCase.ScanDueRules(ctx, time.Now())
	if err != nil {
		return nil, fmt.Errorf("扫描到期固定支出规则失败（已生成 %d 条）: %w", generated, err)
	}
	return []string{fmt.Sprintf("生成固定支出发生记录 %d 条", generated)}, nil
}
