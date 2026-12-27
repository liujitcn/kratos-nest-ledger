package migration

import (
	"encoding/json"
	"io/fs"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	_ "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// TestLedgerMenuOperations 对照生成的服务描述，核对两套方言的菜单接口和管理端按钮权限。
func TestLedgerMenuOperations(t *testing.T) {
	contracts := make(map[string]bool)
	for _, pkg := range []protoreflect.FullName{"manager.admin.v1", "manager.app.v1"} {
		protoregistry.GlobalFiles.RangeFilesByPackage(pkg, func(file protoreflect.FileDescriptor) bool {
			for i := range file.Services().Len() {
				service := file.Services().Get(i)
				for j := range service.Methods().Len() {
					method := service.Methods().Get(j)
					contracts["/"+string(service.FullName())+"/"+string(method.Name())] = true
				}
			}
			return true
		})
	}
	mysql := ledgerMenuOperations(t, "mysql")
	if !reflect.DeepEqual(mysql, ledgerMenuOperations(t, "postgres")) {
		t.Fatal("两种数据库的菜单接口授权不一致")
	}
	covered := make(map[string]bool)
	for id, operations := range mysql {
		for _, op := range operations {
			if !strings.HasPrefix(op, "/manager.") {
				continue
			}
			if !contracts[op] {
				t.Errorf("菜单 %s 引用了未注册接口 %s", id, op)
			}
			covered[op] = true
		}
	}
	for op := range contracts {
		if !covered[op] {
			t.Errorf("菜单缺少接口 %s", op)
		}
	}
	for _, op := range []string{appv1.OperationLedgerFamilyServiceRenameFamily, appv1.OperationLedgerFamilyServiceDissolveFamily} {
		if !slices.Contains(mysql["99040100"], op) {
			t.Errorf("家庭管理按钮缺少接口 %s", op)
		}
	}
	for id, service := range map[string]string{"40000500": "LedgerCategory", "40000600": "LedgerPaymentChannel"} {
		if !slices.Equal(mysql[id], []string{"/manager.admin.v1." + service + "Service/Page" + service}) {
			t.Errorf("管理端菜单 %s 仅应授予分页查询，其他操作由按钮授权", id)
		}
	}
}

// ledgerMenuOperations 从初始化和底座更新脚本读取菜单 ID 及接口数组。
func ledgerMenuOperations(t *testing.T, dialect string) map[string][]string {
	t.Helper()
	ids := regexp.MustCompile(`(?:VALUES \(|WHERE .id. = )([0-9]+)`)
	arrays := regexp.MustCompile(`'(\[[^']*\])'`)
	menus := make(map[string][]string)
	for _, file := range []string{"default_data.up.sql", "default_data_update.up.sql"} {
		content, err := fs.ReadFile(Assets(), "v0.0.1/"+dialect+"/"+file)
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.Lines(string(content)) {
			if !strings.Contains(line, "base_menu") || !strings.Contains(line, "/manager.") {
				continue
			}
			id := ids.FindStringSubmatch(line)
			array := arrays.FindStringSubmatch(line)
			if id == nil || array == nil {
				t.Fatalf("无法识别 %s 的菜单授权 %s", file, line)
			}
			var operations []string
			if err = json.Unmarshal([]byte(array[1]), &operations); err != nil {
				t.Fatal(err)
			}
			menus[id[1]] = operations
		}
	}
	return menus
}
