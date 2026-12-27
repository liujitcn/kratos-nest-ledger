package kratosnestledger

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"strings"
	"testing"

	adminbackend "github.com/liujitcn/kratos-admin/backend"
	corebiz "github.com/liujitcn/kratos-core/biz"
	corejob "github.com/liujitcn/kratos-core/job"
	kitgorm "github.com/liujitcn/kratos-kit/database/gorm"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/task/manager/app"
	"github.com/liujitcn/kratos-nest-ledger/backend/migration"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestProvideTasks 验证 Admin 任务保留和固定支出扫描的成功、失败日志。
func TestProvideTasks(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"))
	if err != nil {
		if strings.Contains(err.Error(), "CGO_ENABLED=0") {
			t.Skip("SQLite 集成测试需要 CGO")
		}
		t.Fatal(err)
	}
	var pool *sql.DB
	pool, err = db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err = pool.Close(); err != nil {
			t.Error(err)
		}
	})

	if err = db.AutoMigrate(&models.LedgerFixedRule{}); err != nil {
		t.Fatal(err)
	}
	adminTasks := adminbackend.AdminTasks{{Name: "system.admin.WorkflowTimeout", Exec: &app.LedgerFixedOccurrenceTask{}}}
	var tasks corejob.Tasks
	var cleanup func()
	tasks, cleanup, err = ProvideTasks(adminTasks, &corebiz.BaseCase{}, map[string]*kitgorm.Client{kitgorm.DefaultClientName: {DB: db}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	var registry *corejob.Registry
	registry, err = corejob.NewRegistry(tasks)
	if err != nil {
		t.Fatal(err)
	}
	if exec, ok := registry.Lookup(adminTasks[0].Name); !ok || exec != adminTasks[0].Exec {
		t.Fatal("Admin 任务执行器未保留")
	}
	exec, registered := registry.Lookup(app.LedgerFixedOccurrenceTaskName)
	if !registered || exec == adminTasks[0].Exec {
		t.Fatal("固定支出任务未独立注册")
	}
	var output []string
	output, err = exec.Exec(t.Context(), nil)
	if err != nil {
		t.Fatalf("通过注册表执行固定支出扫描失败：%v", err)
	}
	if len(output) != 1 || output[0] != "__I18N__:manager.ledger.job.result.fixed_occurrences_generated?Count=0" {
		t.Fatalf("扫描结果应包含可翻译的生成条数：%v", output)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = exec.Exec(ctx, nil)
	if !errors.Is(err, context.Canceled) || !strings.HasPrefix(err.Error(), "__I18N__:manager.ledger.job.error.fixed_occurrence_scan_failed?Count=0\n") {
		t.Fatalf("扫描失败应保留生成条数和原始错误：%v", err)
	}
}

// TestLedgerFixedOccurrenceJobSeeds 验证两种数据库仅在新装时启用固定支出任务。
func TestLedgerFixedOccurrenceJobSeeds(t *testing.T) {
	const target = "'" + app.LedgerFixedOccurrenceTaskName + "'"
	for _, dialect := range []string{"mysql", "postgres"} {
		path := "v0.0.1/" + dialect + "/"
		content, err := fs.ReadFile(migration.Assets(), path+"default_data.up.sql")
		if err != nil {
			t.Fatal(err)
		}
		seeds := string(content)
		if strings.Count(seeds, target) != 1 || !strings.Contains(seeds, target+", '[]', '0 */5 * * * *', 1, 0,") {
			t.Errorf("%s 应仅初始化一条启用的固定支出任务，每五分钟运行一次", dialect)
		}
		content, err = fs.ReadFile(migration.Assets(), path+"default_data_update.up.sql")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(content), target) {
			t.Errorf("%s 不应在旧库更新脚本中启用固定支出任务", dialect)
		}
	}
}
