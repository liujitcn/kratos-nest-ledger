"""验证国际化检查能够拦截真实的缺译和 SQL 失效记录。"""

import hashlib
import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import sync_locales
import verify_i18n


class I18nVerificationTests(unittest.TestCase):
    """使用独立目录验证检查规则，不修改仓库资源。"""

    def setUp(self) -> None:
        """创建包含三个前端和后端语言目录的临时仓库。"""
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.directories = {
            "backend": self.root / "backend/internal/i18n/assets",
            "admin-core": self.root / "frontend/admin/packages/core/src/locales",
            "uni-core": self.root / "frontend/uni-app/packages/core/src/locales",
            "taro-core": self.root / "frontend/taro-app/packages/core/src/locales",
        }
        for directory in self.directories.values():
            for locale in ("zh-CN", "en-US", "zh-TW", "ja-JP"):
                self.write(directory / f"{locale}.json", "{}")
        self.addCleanup(patch.stopall)
        patch.object(verify_i18n, "ROOT", self.root).start()
        patch.object(verify_i18n, "LOCALE_DIRECTORIES", self.directories).start()

    def write(self, path: Path, content: str) -> None:
        """写入检查需要的临时源码或语言资源。"""
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")

    def test_discovers_mobile_system_bundles(self) -> None:
        """移动端的真实 workspace 路径必须参与语言发现。"""
        for workspace in ("uni-app", "taro-app"):
            (self.root / f"frontend/{workspace}/packages/modules/system/src/locales").mkdir(parents=True)
        with patch.object(sync_locales, "ROOT", self.root):
            directories = sync_locales.discover_locale_directories()
        self.assertIn("uni-system", directories)
        self.assertIn("taro-system", directories)

    def test_wrap_internal_nested_arguments_and_escaped_messages(self) -> None:
        """嵌套错误表达式和跨行调用不能让 WrapInternal 文案漏检。"""
        source = 'errorsx.WrapInternal(errors.Join(err, other),\n "查询\\\"模型\\\"失败")'
        self.write(self.root / "backend/internal/service.go", source)
        with self.assertRaisesRegex(verify_i18n.VerificationError, "legacy.error"):
            verify_i18n.verify_go_error_messages()
        message = '查询"模型"失败'
        key = "legacy.error." + hashlib.sha256(message.encode()).hexdigest()[:16]
        for path in self.directories["backend"].glob("*.json"):
            self.write(path, json.dumps({key: {"other": message}}, ensure_ascii=False))
        verify_i18n.verify_go_error_messages()

    def test_shared_openapi_message_must_have_identical_translation(self) -> None:
        """OpenAPI 合并资源前应发现后端与管理端的同名译文冲突。"""
        for path in self.directories["backend"].glob("*.json"):
            self.write(path, json.dumps({
                "system.code.gen.test": {"other": "Test"},
                "common.status.disabled": {"other": "Disabled"},
            }))
        for path in self.directories["admin-core"].glob("*.json"):
            self.write(path, '{"common.status.disabled": "Disabled"}')
        files = {name: sync_locales.locale_files(directory) for name, directory in self.directories.items()}
        sync_locales.validate_locale_sets(files)
        self.write(self.directories["admin-core"] / "ja-JP.json", '{"common.status.disabled": "Different"}')
        with self.assertRaisesRegex(ValueError, "共享词条内容不一致"):
            sync_locales.validate_locale_sets(files)

    def test_all_placeholder_shapes_are_validated(self) -> None:
        """Go 模板与 printf 占位符必须和单花括号一样参与一致性校验。"""
        # 三类占位符都能被提取
        self.assertEqual(
            sync_locales.message_placeholders(
                "时区 {{.Location}} UTC{{.Offset}}；%d(%s) %w；删除{resource}成功"
            ),
            sorted(["{{.Location}}", "{{.Offset}}", "%d", "%s", "%w", "{resource}"]),
        )
        # 百分号字面量不会被误判为占位符
        self.assertEqual(sync_locales.message_placeholders("折扣 50%off"), [])

        # 各语言放同一组三类占位符时通过（使用 codegen 前缀满足后端目录的专属约束）
        key = "system.code.gen.placeholder_shapes"
        source = "时区 {{.Location}}；调用 %d(%s) 失败 %w；{resource}"
        for path in self.directories["backend"].glob("*.json"):
            self.write(path, json.dumps({key: {"other": source}}, ensure_ascii=False))
        files = {name: sync_locales.locale_files(directory) for name, directory in self.directories.items()}
        sync_locales.validate_locale_sets(files)

        # 某一语言漏掉 Go 模板占位符时必须拦截
        ja_path = self.directories["backend"] / "ja-JP.json"
        self.write(ja_path, json.dumps({key: {"other": "时区；调用 %d(%s) 失败 %w；{resource}"}}, ensure_ascii=False))
        with self.assertRaisesRegex(ValueError, "占位符不一致"):
            sync_locales.validate_locale_sets(files)

        # 某一语言漏掉 printf 占位符时也必须拦截
        self.write(ja_path, json.dumps({key: {"other": "时区 {{.Location}}；调用失败 %w；{resource}"}}, ensure_ascii=False))
        with self.assertRaisesRegex(ValueError, "占位符不一致"):
            sync_locales.validate_locale_sets(files)

    def test_missing_proto_cel_key(self) -> None:
        """缺少 CEL RuleId 的翻译时必须失败。"""
        self.write(self.root / "backend/api/proto/login.proto", 'id: "base.login.tenant_code.required"')
        with self.assertRaisesRegex(verify_i18n.VerificationError, "base.login.tenant_code.required"):
            verify_i18n.verify_go_error_messages()

    def test_frontend_keys_include_indirect_mapping_and_all_locales(self) -> None:
        """按钮 key 映射与其他语言漏项均应被前端引用检查拦截。"""
        self.write(
            self.root / "frontend/uni-app/packages/core/src/view.vue",
            'const actions = [{ labelKey: "common.action.back" }]; t(actions[0].labelKey)',
        )
        with self.assertRaisesRegex(verify_i18n.VerificationError, "common.action.back"):
            verify_i18n.verify_frontend_message_keys()
        for path in self.directories["uni-core"].glob("*.json"):
            self.write(path, '{"common.action.back": "Back"}')
        verify_i18n.verify_frontend_message_keys()
        self.write(self.directories["uni-core"] / "ja-JP.json", "{}")
        with self.assertRaisesRegex(verify_i18n.VerificationError, "common.action.back"):
            verify_i18n.verify_frontend_message_keys()

    def test_backend_persisted_message_needs_frontend_translation(self) -> None:
        """后端日志标记必须能在管理端语言包中渲染。"""
        self.write(self.root / "backend/internal/task.go", 'i18n.EncodeMessage("system.base.job.result.done", nil)')
        with self.assertRaisesRegex(verify_i18n.VerificationError, "system.base.job.result.done"):
            verify_i18n.verify_frontend_message_keys()

    def test_sql_orphans_and_postgres_translation_drift(self) -> None:
        """同时验证无源译文和 PostgreSQL 单独修改译文的情况。"""
        locales = ["zh-CN", "en-US", "zh-TW", "ja-JP"]
        migration = self.root / "backend/migration/assets/v0.0.1"
        for database in ("mysql", "postgres"):
            prefix = "INSERT IGNORE INTO `" if database == "mysql" else 'INSERT INTO "'
            quote = "`" if database == "mysql" else '"'
            suffix = ";" if database == "mysql" else " ON CONFLICT DO NOTHING;"
            self.write(migration / database / "default_data.up.sql", f"{prefix}base_dict{quote} VALUES (1000, 'kind', '类型'){suffix}")
            for locale in locales[1:]:
                self.write(migration / database / f"i18n.{locale}.up.sql", f"{prefix}base_i18n{quote} VALUES ('base_dict.name', 1000, '{locale}', 'Type'){suffix}")
        verify_i18n.verify_sql(locales, "zh-CN")
        path = migration / "postgres/i18n.en-US.up.sql"
        content = path.read_text()
        self.write(path, content.replace("'Type'", "'Different'"))
        with self.assertRaisesRegex(verify_i18n.VerificationError, "MySQL/PostgreSQL"):
            verify_i18n.verify_sql(locales, "zh-CN")
        self.write(path, content + "\n" + content.replace("1000", "9999"))
        with self.assertRaisesRegex(verify_i18n.VerificationError, "无默认源记录"):
            verify_i18n.verify_sql(locales, "zh-CN")

    def test_template_key_prefix_must_match_bundle(self) -> None:
        """模板字符串动态 key 的静态前缀必须至少有一个词条。"""
        self.write(self.root / "frontend/uni-app/packages/core/src/view.ts", "t(`module.ledger.icons.${key}`)")
        with self.assertRaisesRegex(verify_i18n.VerificationError, r"module\.ledger\.icons\.\*"):
            verify_i18n.verify_frontend_dynamic_key_prefixes()
        for path in self.directories["uni-core"].glob("*.json"):
            self.write(path, '{"module.ledger.icons.food": "餐饮"}')
        verify_i18n.verify_frontend_dynamic_key_prefixes()

    def test_go_hardcoded_chinese_outside_developer_calls(self) -> None:
        """绕过语言包拼接中文响应或把中文落库时必须失败。"""
        source = (
            "package demo\n\n"
            "func (c *Case) names(ids []int64) map[int64]string {\n"
            '\tnames[id] = fmt.Sprintf("用户 %d", id)\n'
            "\treturn names\n"
            "}\n\n"
            'func (c *Case) owner() string { return "我" }\n\n'
            'type row struct {\n\tName string `gorm:"column:name;comment:名称"`\n}\n'
        )
        path = self.root / "backend/internal/biz/demo.go"
        self.write(path, source)
        with self.assertRaisesRegex(verify_i18n.VerificationError, "用户 %d.*我"):
            verify_i18n.verify_go_hardcoded_messages()
        self.write(path, source.replace('fmt.Sprintf("用户 %d", id)', 'fmt.Sprintf("user %d", id)').replace('return "我"', 'return ""'))
        verify_i18n.verify_go_hardcoded_messages()
        # 面向开发者的日志和内部错误不在此项检查范围内，结构体标签同样不算界面文案。
        self.write(
            path,
            'package demo\n\nfunc demo(err error) error {\n\tif err != nil {\n\t\tlog.Error("服务启动失败", "error", err)\n'
            '\t\treturn fmt.Errorf("初始化家庭邀请密钥: %w", err)\n\t}\n\treturn errors.New("内部错误")\n}\n',
        )
        verify_i18n.verify_go_hardcoded_messages()

    def test_zh_tw_simplified_residual_detected(self) -> None:
        """繁体语言包、SQL 译文和 OpenAPI 文档残留简体专用字时必须失败。"""
        backend = self.directories["backend"] / "zh-TW.json"
        self.write(backend, '{"legacy.error.demo": {"other": "账单"}, "common.clean": "帳單"}')
        with self.assertRaisesRegex(verify_i18n.VerificationError, "legacy.error.demo 残留 单账"):
            verify_i18n.verify_zh_tw_residuals()
        self.write(backend, '{"legacy.error.demo": {"other": "帳單"}}')
        migration = self.root / "backend/migration/assets/v0.0.1/mysql"
        statement = "INSERT IGNORE INTO `base_i18n` (`target_key`, `target_id`, `locale`, `name`) VALUES ('base_dict_item.label', 15301, 'zh-TW', '{}');\n"
        self.write(migration / "i18n.zh-TW.up.sql", statement.format("餐饮"))
        with self.assertRaisesRegex(verify_i18n.VerificationError, "base_dict_item.label/15301 残留 饮"):
            verify_i18n.verify_zh_tw_residuals()
        self.write(migration / "i18n.zh-TW.up.sql", statement.format("餐飲"))
        update = "UPDATE `base_i18n` SET `name` = CASE `locale` WHEN 'zh-CN' THEN '账单' WHEN 'zh-TW' THEN '{}' END WHERE `target_key` = 'base_config.value';\n"
        self.write(migration / "default_data_update.up.sql", update.format("账单"))
        with self.assertRaisesRegex(verify_i18n.VerificationError, "更新脚本译文残留 单账"):
            verify_i18n.verify_zh_tw_residuals()
        self.write(migration / "default_data_update.up.sql", update.format("帳單"))
        openapi = self.root / "backend/internal/openapi/assets/openapi.zh-TW.yaml"
        self.write(openapi, "openapi: 3.0.3\ninfo:\n  title: 记账管理\n")
        with self.assertRaisesRegex(verify_i18n.VerificationError, r"openapi\.zh-TW\.yaml:3 残留 记账"):
            verify_i18n.verify_zh_tw_residuals()
        self.write(openapi, "openapi: 3.0.3\ninfo:\n  title: 記帳管理\n")
        verify_i18n.verify_zh_tw_residuals()

    def test_openapi_artifact_normalization_matches_makefile(self) -> None:
        """OpenAPI 新鲜度比较前必须应用与 Makefile 相同的命名替换。"""
        self.assertEqual(
            verify_i18n.normalize_openapi_artifact("BaseI18N baseI18N ConfigService_GetI18NCustom BaseI18n"),
            "BaseI18n baseI18n ConfigService_GetI18nCustom BaseI18n",
        )


if __name__ == "__main__":
    unittest.main()
