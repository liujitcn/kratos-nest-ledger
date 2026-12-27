#!/usr/bin/env python3
"""发布前只读校验国际化语言包及其生成产物。"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from collections.abc import Iterator
from pathlib import Path

SCRIPT_DIR = Path(__file__).resolve().parent
ROOT = SCRIPT_DIR.parent
sys.path.insert(0, str(SCRIPT_DIR))

from generate_locale_drafts import parse_primary_i18n_sources, parse_sql_values  # noqa: E402
from sync_locales import (  # noqa: E402
    DEFAULT_LOCALE,
    LOCALE_DIRECTORIES,
    locale_files,
    validate_locale_sets,
)


LOCALE_PATTERN = re.compile(r"^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8})*$")
TARGET_KEY_PATTERN = re.compile(r"^[a-z][a-z0-9_]*(?:\.[a-z][a-z0-9_]*)+$")
SQL_FILE_PATTERN = re.compile(r"^i18n\.(?P<locale>[^.]+)\.up\.sql$")
SQL_INSERT_PATTERN = re.compile(r'INSERT(?: IGNORE)? INTO [`"]base_i18n[`"]')
GO_ERROR_CALL_PATTERN = re.compile(r'errorsx\.(?P<method>\w+)\s*\(')
SOURCE_TOKEN_PATTERN = re.compile(r'"(?:\\.|[^"\\])*"|\x27(?:\\.|[^\x27\\])*\x27|`[^`]*`|//[^\n]*|/\*[\s\S]*?\*/|[()\[\]{},]')
PROTO_MESSAGE_KEY_PATTERN = re.compile(r'\bid:\s*"([^"\n]+)"')
FRONTEND_MESSAGE_KEY_PATTERN = re.compile(r"[\"'`]((?:common|core|system|rag|bi|manager|module)\.[A-Za-z0-9_.-]+)[\"'`]")
# 模板字符串形式的动态 key（如 `module.ledger.icons.${key}`），只校验静态前缀是否有对应词条。
FRONTEND_TEMPLATE_KEY_PATTERN = re.compile(r"`((?:common|core|system|rag|bi|manager|module)\.(?:[A-Za-z0-9_-]+\.)+)\$\{")
SSE_EVENT_NAMES = {"system.admin.codegen", "system.admin.runtime-console", "system.admin.ops-monitoring"}
PERSISTED_MESSAGE_KEY_PATTERN = re.compile(r'(?:EncodeMessage|WrapMessageError)\(\s*"([^"\n]+)"|(?:NameKey|DescriptionKey):\s*"([^"\n]+)"')
GO_ERROR_KEY_PREFIX = "legacy.error."
# 仅面向开发者的调用：文案实参不要求进入语言包；-1 表示全部实参，None 表示按 errorsx 方法决定文案位置。
GO_DEVELOPER_CALLS: tuple[tuple[re.Pattern, int | None], ...] = (
    (GO_ERROR_CALL_PATTERN, None),
    (re.compile(r"fmt\.Errorf\s*\("), 0),
    (re.compile(r"errors\.New\s*\("), 0),
    (re.compile(r"\b(?:log|logger)\.\w+\s*\("), -1),
)
# 允许出现中文字面量的 Go 文件及其原因。
GO_CJK_LITERAL_ALLOWLIST = {
    "backend/internal/const/app.go": "项目展示名称是品牌专名，界面文案由 base_config 译文提供",
}
GO_STRUCT_TAG_PATTERN = re.compile(r'^(?:[A-Za-z_]+:"[^"]*"\s*)+$')
SQL_ZH_TW_VALUE_PATTERN = re.compile(r"WHEN 'zh-TW' THEN '((?:[^']|'')*)'")
OPENAPI_LOCALIZED_FIELD_PATTERN = re.compile(
    r"^(?P<indent>\s*)(?P<field>description|summary|title):(?:\s.*)?$"
)
OPENAPI_REQUIRED_MARKERS = ("openapi:", "info:", "paths:", "components:", "tags:")
OPENAPI_CJK_PATTERN = re.compile(r"[一-龥]")
OPENAPI_JA_UNTRANSLATED_TERMS = ("出库", "入库")
OPENAPI_TEMPLATE_OUTPUT_PATTERN = re.compile(r"^(\s*out:\s*)(\.\./internal/openapi/assets)\s*$", re.MULTILINE)
# 简体专用字：由底座与本项目的 zh-CN/zh-TW 对齐语料推导并人工复核，用于发现繁体译文中的简体残留。
SIMPLIFIED_ONLY_CHARACTERS = frozenset(
    "与业两严个为举义乐于产仅从仪众优会传体侧储关内册写冲决凭划则刚创删别办务动势区协单历参发变叠号后吗听启员周响团园围国图块处复头奖娱实审对导将"
    "尝尽层属岗带帮并库应开异张弹强归录径循忆志态总懒户托执扫护报择换据掩无时昵显暂术机权材条来构标栏树样档检欢汇没测浏温湾滤点状环现电盖盘码础确"
    "礼离称稳笔筛签简类级线细终结给络绝统继续维缀缓编职联脚脱节范装见观规览触计认讨议记许论设证评识词译试话询该详语误说请读调败账购费资趋转载较辑"
    "输边迁过运还这进连迟选递逻钟钥钮钱银链销锁错键长门闭问间阅队际陆随隐静页顶项顺须预频题颜额风饮驳验骤"
)
SOURCE_LOCALE = DEFAULT_LOCALE


class VerificationError(ValueError):
    """表示一个国际化校验项失败。"""


def parse_locales(value: str) -> list[str]:
    """解析并去重命令行传入的目标语言。"""
    locales: list[str] = []
    for item in value.split(","):
        locale = item.strip()
        if not locale:
            continue
        if not LOCALE_PATTERN.fullmatch(locale):
            raise VerificationError(f"语言代码不是有效的 BCP 47 代码: {locale}")
        if locale not in locales:
            locales.append(locale)
    if not locales:
        raise VerificationError("目标语言列表不能为空")
    return locales


def parse_sql_records(path: Path) -> list[tuple[str, int, str, str]]:
    """读取一个 i18n SQL 文件中的翻译记录。"""
    records: list[tuple[str, int, str, str]] = []
    for line_number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), start=1):
        if not SQL_INSERT_PATTERN.search(line):
            continue
        values = parse_sql_values(line)
        if values is None or len(values) != 4:
            raise VerificationError(f"{path}:{line_number} 的 base_i18n INSERT 格式无效")
        try:
            target_key = str(values[0] or "")
            target_id = int(values[1] or "")
        except ValueError as error:
            raise VerificationError(f"{path}:{line_number} 的翻译目标编号无效") from error
        if not TARGET_KEY_PATTERN.fullmatch(target_key):
            raise VerificationError(f"{path}:{line_number} 的翻译目标键格式无效")
        locale = str(values[2] or "")
        name = str(values[3] or "")
        if not locale:
            raise VerificationError(f"{path}:{line_number} 的翻译语言为空")
        records.append((target_key, target_id, locale, name))
    if not records:
        raise VerificationError(f"SQL 文件没有 base_i18n 翻译记录: {path}")
    return records


def verify_language_bundles() -> list[str]:
    """校验语言集合、语言键、占位符和前端注册生成物。"""
    file_sets = {name: locale_files(directory) for name, directory in LOCALE_DIRECTORIES.items()}
    locales = validate_locale_sets(file_sets)
    for terminal in ("admin", "uni-app", "taro-app"):
        script = ROOT / "frontend" / terminal / "scripts/sync-locales.mjs"
        result = subprocess.run(["node", str(script)], cwd=ROOT, capture_output=True, text=True)
        if result.returncode != 0:
            raise VerificationError(f"前端语言注册生成物校验失败: {script}: {result.stderr.strip() or result.stdout.strip()}")
    return locales


def verify_sql(locales: list[str], source_locale: str) -> None:
    """校验两种数据库的译文集合、默认源记录和跨数据库一致性。"""
    expected_locales = set(locales) - {source_locale}
    migration_root = ROOT / "backend/migration/assets"
    groups: dict[Path, dict[str, Path]] = {}
    for database in ("mysql", "postgres"):
        for path in migration_root.glob(f"*/{database}/i18n.*.up.sql"):
            match = SQL_FILE_PATTERN.fullmatch(path.name)
            if match is None or not LOCALE_PATTERN.fullmatch(match.group("locale")):
                raise VerificationError(f"SQL 文件名不是 i18n.<locale>.up.sql: {path}")
            groups.setdefault(path.parent, {})[match.group("locale")] = path
    if not groups:
        raise VerificationError(f"未找到国际化 SQL 文件: {migration_root}")

    database_records: dict[tuple[Path, str], list[tuple[str, int, str, str]]] = {}
    for directory, files in sorted(groups.items(), key=lambda item: str(item[0])):
        if set(files) != expected_locales:
            raise VerificationError(
                f"{directory} 的 SQL 语言集合不一致: "
                f"缺少 {sorted(expected_locales - set(files))}，多出 {sorted(set(files) - expected_locales)}"
            )
        sources = parse_primary_i18n_sources(directory / "default_data.up.sql")
        required_keys = {
            key for key, value in sources.items()
            if key[0] != "base_config.value" and value
        }
        reference_keys: list[tuple[str, int]] | None = None
        for locale, path in sorted(files.items()):
            records = parse_sql_records(path)
            keys = [(item[0], item[1]) for item in records]
            if len(set(keys)) != len(records):
                raise VerificationError(f"SQL 翻译记录重复: {path}")
            if reference_keys is not None and keys != reference_keys:
                raise VerificationError(f"{path} 的翻译目标或顺序与其他语言不一致")
            reference_keys = keys
            if any(item[2] != locale for item in records):
                raise VerificationError(f"{path} 包含与文件名不一致的 locale")
            missing = sorted(required_keys - set(keys))
            orphaned = sorted(set(keys) - set(sources))
            if missing or orphaned:
                raise VerificationError(f"{path} 缺少默认译文 {missing}，无默认源记录的译文 {orphaned}")
            database_records[(directory, locale)] = records

    for (directory, locale), records in database_records.items():
        if directory.name != "mysql":
            continue
        postgres_directory = directory.parent / "postgres"
        if postgres_directory.exists() and database_records.get((postgres_directory, locale)) != records:
            raise VerificationError(f"{directory.parent} 的 MySQL/PostgreSQL {locale} 译文不一致")


def normalized_openapi(text: str) -> tuple[str, ...]:
    """屏蔽可翻译字段值，保留 OpenAPI 契约结构和非翻译内容。"""
    normalized: list[str] = []
    for line in text.splitlines():
        match = OPENAPI_LOCALIZED_FIELD_PATTERN.fullmatch(line)
        if match:
            normalized.append(f"{match.group('indent')}{match.group('field')}: <localized>")
        else:
            normalized.append(line)
    return tuple(normalized)


def verify_openapi(target_locales: list[str]) -> None:
    """校验 OpenAPI 源文档和各语言文档的契约结构一致。"""
    output_dir = ROOT / "backend/internal/openapi/assets"
    source_path = output_dir / "openapi.yaml"
    source_text = source_path.read_text(encoding="utf-8")
    if any(marker not in source_text for marker in OPENAPI_REQUIRED_MARKERS):
        raise VerificationError(f"OpenAPI 源文档缺少必要结构: {source_path}")
    source_shape = normalized_openapi(source_text)
    for locale in target_locales:
        path = output_dir / f"openapi.{locale}.yaml"
        if not path.exists():
            raise VerificationError(f"缺少 OpenAPI {locale} 文档: {path}")
        text = path.read_text(encoding="utf-8")
        if any(marker not in text for marker in OPENAPI_REQUIRED_MARKERS):
            raise VerificationError(f"OpenAPI {locale} 文档缺少必要结构: {path}")
        if normalized_openapi(text) != source_shape:
            raise VerificationError(
                f"OpenAPI {locale} 文档与源文档结构不一致，请执行 make i18n: {path}"
            )
        localized_fields = [
            line
            for line in text.splitlines()
            if OPENAPI_LOCALIZED_FIELD_PATTERN.fullmatch(line)
        ]
        if locale == "en-US":
            residual = [line.strip() for line in localized_fields if OPENAPI_CJK_PATTERN.search(line)]
            if residual:
                raise VerificationError(
                    f"OpenAPI {locale} 文案仍包含中文，请补充本地化术语: {path}: {residual[:3]}"
                )
        if locale == "ja-JP":
            residual = [
                line.strip()
                for line in localized_fields
                if any(term in line for term in OPENAPI_JA_UNTRANSLATED_TERMS)
            ]
            if residual:
                raise VerificationError(
                    f"OpenAPI {locale} 文案仍包含简体中文术语，请补充本地化术语: {path}: {residual[:3]}"
                )


def locate_tool(name: str) -> str | None:
    """在 PATH、GOBIN 和 GOPATH 的 bin 目录中查找命令。"""
    path = shutil.which(name)
    if path:
        return path
    for variable in ("GOBIN", "GOPATH"):
        result = subprocess.run(["go", "env", variable], capture_output=True, text=True)
        for directory in result.stdout.split(os.pathsep):
            candidate = Path(directory.strip()) / ("bin" if variable == "GOPATH" else "") / name
            if candidate.is_file():
                return str(candidate)
    return None


def normalize_openapi_artifact(text: str) -> str:
    """按 Makefile 的 openapi 目标统一生成文档中的命名。"""
    for source, target in (("BaseI18N", "BaseI18n"), ("baseI18N", "baseI18n"), ("ConfigService_GetI18NCustom", "ConfigService_GetI18nCustom")):
        text = text.replace(source, target)
    return text


def verify_openapi_freshness() -> None:
    """校验 OpenAPI 源文档与当前 Proto 一致，避免多语言文档基于过期的源文生成。"""
    tools = {name: locate_tool(name) for name in ("buf", "protoc-gen-openapi")}
    missing = sorted(name for name, path in tools.items() if path is None)
    if missing:
        raise VerificationError(
            f"未找到 {', '.join(missing)}，无法校验 OpenAPI 源文档是否与 Proto 一致；"
            "请先执行 make -C backend cli，或传入 --skip-openapi-freshness 跳过"
        )
    template_path = ROOT / "backend/api/buf.openapi.gen.yaml"
    template = template_path.read_text(encoding="utf-8")
    if not OPENAPI_TEMPLATE_OUTPUT_PATTERN.search(template):
        raise VerificationError(f"OpenAPI 生成模板缺少默认输出目录: {template_path}")
    committed = ROOT / "backend/internal/openapi/assets/openapi.yaml"
    with tempfile.TemporaryDirectory() as temporary:
        output = Path(temporary)
        generated = OPENAPI_TEMPLATE_OUTPUT_PATTERN.sub(lambda match: f"{match.group(1)}{output.as_posix()}", template, count=1)
        template_file = output / "buf.openapi.gen.yaml"
        template_file.write_text(generated, encoding="utf-8")
        environment = dict(os.environ)
        environment["PATH"] = os.pathsep.join([str(Path(tools["protoc-gen-openapi"]).parent), environment.get("PATH", "")])
        result = subprocess.run(
            [tools["buf"], "generate", "--template", str(template_file)],
            cwd=ROOT / "backend/api", env=environment, capture_output=True, text=True,
        )
        document = output / "openapi.yaml"
        if result.returncode != 0 or not document.exists():
            raise VerificationError(f"生成 OpenAPI 源文档失败: {result.stderr.strip() or result.stdout.strip()}")
        if normalize_openapi_artifact(document.read_text(encoding="utf-8")) != committed.read_text(encoding="utf-8"):
            raise VerificationError("OpenAPI 源文档与 Proto 不一致，请执行 make -C backend openapi")


def go_call_arguments(source: str, call_end: int) -> list[tuple[int, int]]:
    """返回调用各实参在源码中的区间，正确跳过错误实参内的嵌套调用、逗号和字符串。"""
    arguments: list[tuple[int, int]] = []
    depth = 0
    start = call_end
    for token in SOURCE_TOKEN_PATTERN.finditer(source, call_end):
        value = token.group()
        if value in ("(", "[", "{"):
            depth += 1
        elif value == ")" and depth == 0:
            arguments.append((start, token.start()))
            break
        elif value in (")", "]", "}"):
            depth -= 1
        elif value == "," and depth == 0:
            arguments.append((start, token.start()))
            start = token.end()
    return arguments


def go_error_messages(source: str) -> Iterator[tuple[int, str]]:
    """提取 errorsx 静态文案，正确跳过错误实参内的嵌套调用、逗号和字符串。"""
    for call in GO_ERROR_CALL_PATTERN.finditer(source):
        arguments = go_call_arguments(source, call.end())
        index = 1 if call.group("method") == "WrapInternal" else 0
        if len(arguments) <= index:
            continue
        start, end = arguments[index]
        argument = source[start:end].strip()
        if re.fullmatch(r'"(?:\\.|[^"\\])*"', argument):
            yield call.start(), json.loads(argument)
        elif re.fullmatch(r"`[^`]*`", argument):
            yield call.start(), argument[1:-1]


def iter_go_string_literals(source: str) -> Iterator[tuple[int, str]]:
    """按 Go 词法列出字符串字面量的位置和内容，跳过注释、字符字面量和结构体标签。"""
    index = 0
    length = len(source)
    while index < length:
        char = source[index]
        if char == "/" and index + 1 < length and source[index + 1] == "/":
            end = source.find("\n", index)
            index = length if end < 0 else end
        elif char == "/" and index + 1 < length and source[index + 1] == "*":
            end = source.find("*/", index + 2)
            index = length if end < 0 else end + 2
        elif char in "\"'":
            quote = char
            end = index + 1
            while end < length and source[end] != quote and source[end] != "\n":
                end += 2 if source[end] == "\\" else 1
            if quote == '"':
                yield index, source[index + 1:end]
            index = end + 1
        elif char == "`":
            end = source.find("`", index + 1)
            end = length if end < 0 else end
            value = source[index + 1:end]
            if not GO_STRUCT_TAG_PATTERN.fullmatch(value):
                yield index, value
            index = end + 1
        else:
            index += 1


def go_developer_message_spans(source: str) -> list[tuple[int, int]]:
    """返回仅面向开发者的调用实参区间：errorsx 文案、fmt.Errorf、errors.New 和日志输出。"""
    spans: list[tuple[int, int]] = []
    for pattern, index in GO_DEVELOPER_CALLS:
        for call in pattern.finditer(source):
            arguments = go_call_arguments(source, call.end())
            if index is None:
                selected = [1 if call.group("method") == "WrapInternal" else 0]
            elif index == -1:
                selected = range(len(arguments))
            else:
                selected = [index]
            spans.extend(arguments[position] for position in selected if position < len(arguments))
    return spans


def verify_go_hardcoded_messages() -> None:
    """校验 Go 源码中的中文字面量只出现在统一文案入口或面向开发者的错误与日志里。"""
    violations: list[str] = []
    for path in sorted((ROOT / "backend").rglob("*.go")):
        relative = path.relative_to(ROOT).as_posix()
        if path.name.endswith("_test.go") or {"gen", "migration"}.intersection(path.parts) or relative in GO_CJK_LITERAL_ALLOWLIST:
            continue
        source = path.read_text(encoding="utf-8")
        spans = go_developer_message_spans(source)
        for offset, value in iter_go_string_literals(source):
            if not OPENAPI_CJK_PATTERN.search(value):
                continue
            if any(start <= offset < end for start, end in spans):
                continue
            violations.append(f"{relative}:{source.count(chr(10), 0, offset) + 1}: {value[:40]}")
    if violations:
        raise VerificationError(
            "后端存在未经过语言包的中文字面量: " + "；".join(violations[:10])
            + "。用户可见文案请改用 errorsx 或语言包，仅面向开发者的输出请加入允许清单"
        )


def simplified_residual(value: str) -> str:
    """返回文案中出现的简体专用字，没有则为空字符串。"""
    return "".join(sorted(set(value) & SIMPLIFIED_ONLY_CHARACTERS))


def verify_zh_tw_residuals() -> None:
    """校验繁体语言包、SQL 译文和 OpenAPI 文档没有残留简体专用字。"""
    residuals: list[str] = []
    for name, directory in LOCALE_DIRECTORIES.items():
        path = directory / "zh-TW.json"
        if not path.exists():
            continue
        messages = json.loads(path.read_text(encoding="utf-8"))
        for key, value in messages.items():
            text = value.get("other", "") if isinstance(value, dict) else value
            hit = simplified_residual(text) if isinstance(text, str) else ""
            if hit:
                residuals.append(f"{path.relative_to(ROOT)}: {key} 残留 {hit}")
    for path in sorted((ROOT / "backend/migration/assets").glob("*/*/i18n.zh-TW.up.sql")):
        for target_key, target_id, _, name in parse_sql_records(path):
            hit = simplified_residual(name)
            if hit:
                residuals.append(f"{path.relative_to(ROOT)}: {target_key}/{target_id} 残留 {hit}")
    for path in sorted((ROOT / "backend/migration/assets").glob("*/mysql/default_data_update.up.sql")):
        for match in SQL_ZH_TW_VALUE_PATTERN.finditer(path.read_text(encoding="utf-8")):
            hit = simplified_residual(match.group(1).replace("''", "'"))
            if hit:
                residuals.append(f"{path.relative_to(ROOT)}: 更新脚本译文残留 {hit}")
    output_dir = ROOT / "backend/internal/openapi/assets"
    path = output_dir / "openapi.zh-TW.yaml"
    if path.exists():
        for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), start=1):
            hit = simplified_residual(line)
            if hit:
                residuals.append(f"{path.relative_to(ROOT)}:{number} 残留 {hit}")
    if residuals:
        raise VerificationError("zh-TW 译文残留简体专用字: " + "；".join(residuals[:10]))


def verify_go_error_messages() -> None:
    """校验 errorsx 构造文案、WrapInternal 文案及 Proto CEL 消息键。"""
    bundles = {
        locale: json.loads(path.read_text(encoding="utf-8"))
        for locale, path in locale_files(LOCALE_DIRECTORIES["backend"]).items()
    }
    missing: list[str] = []
    go_root = ROOT / "backend"
    for path in go_root.rglob("*.go"):
        if path.name.endswith("_test.go") or "gen" in path.parts or "migration" in path.parts:
            continue
        source = path.read_text(encoding="utf-8")
        for offset, message in go_error_messages(source):
            key = GO_ERROR_KEY_PREFIX + hashlib.sha256(message.encode()).hexdigest()[:16]
            if any(key not in bundle for bundle in bundles.values()):
                line = source.count("\n", 0, offset) + 1
                missing.append(f"{path.relative_to(ROOT)}:{line}: {key} ({message})")
    for path in (go_root / "api/proto").rglob("*.proto"):
        source = path.read_text(encoding="utf-8")
        for match in PROTO_MESSAGE_KEY_PATTERN.finditer(source):
            key = match.group(1)
            if any(key not in bundle for bundle in bundles.values()):
                line = source.count("\n", 0, match.start()) + 1
                missing.append(f"{path.relative_to(ROOT)}:{line}: {key}")
    if missing:
        raise VerificationError("后端消息缺少语言包词条: " + "；".join(missing))


def verify_frontend_message_keys() -> None:
    """校验界面命名空间中的静态 key 和后端下发给前端的消息键。"""
    bundles: dict[str, dict[str, set[str]]] = {}
    directories = LOCALE_DIRECTORIES.copy()
    # 宿主从 npm 加载底座与系统模块，业务仓库只维护自己的翻译。
    for terminal, workspace in (("admin", "admin"), ("uni", "uni-app"), ("taro", "taro-app")):
        packages = ROOT / "frontend" / workspace / "apps" / workspace / "node_modules/@liujitcn"
        source = "dist/package/src" if terminal == "admin" else "src"
        for directory in packages.glob(f"kratos-{workspace}-*/{source}/locales"):
            directories[f"{terminal}-{directory.relative_to(packages).parts[0]}"] = directory
    for name, directory in directories.items():
        if name == "backend":
            continue
        terminal = name.split("-", 1)[0]
        for locale, path in locale_files(directory).items():
            bundles.setdefault(terminal, {}).setdefault(locale, set()).update(
                json.loads(path.read_text(encoding="utf-8"))
            )
    missing: list[str] = []
    for terminal, workspace in (("admin", "admin"), ("uni", "uni-app"), ("taro", "taro-app")):
        for directory, children, files in os.walk(ROOT / "frontend" / workspace):
            children[:] = [name for name in children if name not in {
                "node_modules", "dist", "rpc", "locales", "tests", "test"
            }]
            for filename in files:
                path = Path(directory) / filename
                if path.suffix not in {".ts", ".tsx", ".vue", ".uvue", ".mjs"} or re.search(r"\.(?:test|spec)\.", filename):
                    continue
                source = path.read_text(encoding="utf-8")
                for match in FRONTEND_MESSAGE_KEY_PATTERN.finditer(source):
                    key = match.group(1)
                    # SSE 名称属于事件协议；结尾点号是动态查找前缀。
                    if key.endswith(".") or key in SSE_EVENT_NAMES:
                        continue
                    if any(key not in keys for keys in bundles[terminal].values()):
                        line = source.count("\n", 0, match.start()) + 1
                        missing.append(f"{path.relative_to(ROOT)}:{line}: {key}")
    for path in (ROOT / "backend").rglob("*.go"):
        if path.name.endswith("_test.go") or "gen" in path.parts:
            continue
        source = path.read_text(encoding="utf-8")
        for match in PERSISTED_MESSAGE_KEY_PATTERN.finditer(source):
            key = match.group(1) or match.group(2)
            if any(key not in keys for keys in bundles["admin"].values()):
                line = source.count("\n", 0, match.start()) + 1
                missing.append(f"{path.relative_to(ROOT)}:{line}: {key}")
    if missing:
        raise VerificationError("前端引用未定义的语言 key: " + "；".join(missing))


def verify_frontend_dynamic_key_prefixes() -> None:
    """校验模板字符串动态 key 的静态前缀在语言包中至少有一个词条。"""
    # 与 verify_frontend_message_keys 使用同一组语言包来源。
    directories = LOCALE_DIRECTORIES.copy()
    for terminal, workspace in (("admin", "admin"), ("uni", "uni-app"), ("taro", "taro-app")):
        packages = ROOT / "frontend" / workspace / "apps" / workspace / "node_modules/@liujitcn"
        source_root = "dist/package/src" if terminal == "admin" else "src"
        for directory in packages.glob(f"kratos-{workspace}-*/{source_root}/locales"):
            directories[f"{terminal}-{directory.relative_to(packages).parts[0]}"] = directory
    prefixes: dict[str, set[str]] = {}
    for name, directory in directories.items():
        terminal = name.split("-", 1)[0]
        bundle = prefixes.setdefault(terminal, set())
        for path in directory.glob("*.json"):
            for key in json.loads(path.read_text(encoding="utf-8")):
                parts = key.split(".")
                bundle.update(".".join(parts[:index]) + "." for index in range(1, len(parts)))
    unknown: list[str] = []
    for terminal, workspace in (("admin", "admin"), ("uni", "uni-app"), ("taro", "taro-app")):
        for directory, children, files in os.walk(ROOT / "frontend" / workspace):
            children[:] = [name for name in children if name not in {
                "node_modules", "dist", "rpc", "locales", "tests", "test"
            }]
            for filename in files:
                path = Path(directory) / filename
                if path.suffix not in {".ts", ".tsx", ".vue", ".uvue", ".mjs"} or re.search(r"\.(?:test|spec)\.", filename):
                    continue
                source = path.read_text(encoding="utf-8")
                for match in FRONTEND_TEMPLATE_KEY_PATTERN.finditer(source):
                    if match.group(1) not in prefixes[terminal]:
                        line = source.count("\n", 0, match.start()) + 1
                        unknown.append(f"{path.relative_to(ROOT)}:{line}: {match.group(1)}*")
    if unknown:
        raise VerificationError("前端动态 key 前缀没有任何语言词条: " + "；".join(unknown))


def main() -> int:
    """执行全部国际化发布前校验。"""
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-locale", default=SOURCE_LOCALE, help="语言包主语言")
    parser.add_argument("--locales", default="en-US,zh-TW,ja-JP", help="OpenAPI 目标语言")
    parser.add_argument("--skip-openapi-freshness", action="store_true", help="跳过 OpenAPI 源文档与 Proto 的一致性校验")
    args = parser.parse_args()

    try:
        target_locales = parse_locales(args.locales)
        target_locales = [locale for locale in target_locales if locale != args.source_locale]
    except VerificationError as error:
        print(f"国际化发布校验失败: {error}", file=sys.stderr)
        return 1

    errors: list[str] = []
    locales: list[str] | None = None
    try:
        locales = verify_language_bundles()
    except (OSError, json.JSONDecodeError, VerificationError, ValueError) as error:
        errors.append(f"语言包: {error}")

    if locales is not None:
        if args.source_locale not in locales:
            errors.append(f"语言包: 缺少主语言 {args.source_locale}")
        try:
            verify_sql(locales, SOURCE_LOCALE)
        except (OSError, json.JSONDecodeError, VerificationError, ValueError) as error:
            errors.append(f"SQL: {error}")

    try:
        verify_openapi(target_locales)
    except (OSError, json.JSONDecodeError, VerificationError, ValueError) as error:
        errors.append(f"OpenAPI: {error}")

    try:
        verify_go_error_messages()
    except (OSError, json.JSONDecodeError, VerificationError, ValueError) as error:
        errors.append(f"后端消息: {error}")

    try:
        verify_frontend_message_keys()
    except (OSError, json.JSONDecodeError, VerificationError, ValueError) as error:
        errors.append(f"前端引用: {error}")

    try:
        verify_frontend_dynamic_key_prefixes()
    except (OSError, json.JSONDecodeError, VerificationError, ValueError) as error:
        errors.append(f"前端动态 key: {error}")

    try:
        verify_go_hardcoded_messages()
    except (OSError, VerificationError, ValueError) as error:
        errors.append(f"后端硬编码文案: {error}")

    try:
        verify_zh_tw_residuals()
    except (OSError, json.JSONDecodeError, VerificationError, ValueError) as error:
        errors.append(f"zh-TW 残留: {error}")

    if not args.skip_openapi_freshness:
        try:
            verify_openapi_freshness()
        except (OSError, VerificationError, ValueError) as error:
            errors.append(f"OpenAPI 新鲜度: {error}")

    if errors:
        print("国际化发布校验失败:", file=sys.stderr)
        for error in errors:
            print(f"- {error}", file=sys.stderr)
        return 1

    assert locales is not None

    print(
        "国际化发布校验通过："
        f"语言包({len(locales)})、前端引用、后端错误/Proto、SQL({len(set(locales) - {SOURCE_LOCALE})}种目标语言)、"
        f"OpenAPI({len(target_locales)}种目标语言)"
    )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
