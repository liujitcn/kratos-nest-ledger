#!/usr/bin/env python3
"""统一升级根项目和 Backend 版本并推送 tag。"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PROJECT_VERSION_FILE = ROOT / "backend/internal/const/app.go"
TAG_RE = re.compile(r"^v(\d+)\.(\d+)\.(\d+)$")
PROJECT_VERSION_RE = re.compile(r'(?m)^(\s*Version\s*=\s*")[^"]+("\s*)$')
REMOTE_TAGS = "refs/kratos-release/origin/tags/"
RELEASE_COMMIT_PREFIX = "chore(release): 统一升级 "


def run(cmd: list[str], *, cwd: Path = ROOT, check: bool = True) -> str:
    """执行命令并返回标准输出。"""
    result = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True)
    if check and result.returncode != 0:
        detail = result.stderr.strip() or result.stdout.strip()
        raise RuntimeError(f"命令执行失败: {' '.join(cmd)}\n{detail}")
    return result.stdout.strip()


def run_stream(cmd: list[str], *, cwd: Path = ROOT) -> None:
    """执行命令并直接转发输出。"""
    result = subprocess.run(cmd, cwd=cwd)
    if result.returncode != 0:
        raise RuntimeError(f"命令执行失败: {' '.join(cmd)}")


def parse_version(value: str) -> tuple[int, int, int]:
    """解析 vX.Y.Z 格式的版本。"""
    raw = value.strip()
    if raw.startswith("v"):
        raw = raw[1:]
    match = TAG_RE.fullmatch(f"v{raw}")
    if not match:
        raise RuntimeError(f"非法版本号: {value}，应为 X.Y.Z 或 vX.Y.Z")
    return tuple(int(part) for part in match.groups())


def version_text(version: tuple[int, int, int]) -> str:
    """格式化版本号。"""
    return ".".join(str(part) for part in version)


def tag_text(version: tuple[int, int, int]) -> str:
    """格式化根目录 tag。"""
    return f"v{version_text(version)}"


def detect_remote_branch() -> str:
    """读取 origin 默认分支名称。"""
    remote_head = run(
        ["git", "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"],
        check=False,
    )
    if remote_head.startswith("origin/"):
        return remote_head.split("/", 1)[1]
    if remote_head:
        return remote_head

    symref = run(["git", "ls-remote", "--symref", "origin", "HEAD"], check=False)
    for line in symref.splitlines():
        if line.startswith("ref: refs/heads/") and line.endswith("\tHEAD"):
            return line.removeprefix("ref: refs/heads/").removesuffix("\tHEAD")
    return "main"


def fetch_remote(branch: str) -> None:
    """刷新远端分支和发布用标签快照，保留本地标签。"""
    run([
        "git", "fetch", "--no-tags", "--prune", "--no-prune-tags", "--refmap=", "origin",
        f"+refs/heads/{branch}:refs/remotes/origin/{branch}",
        f"+refs/tags/*:{REMOTE_TAGS}*",
    ])


def ensure_release_branch(branch: str) -> tuple[str, str]:
    """确认当前分支是远程默认分支，并读取两端提交。"""
    current = run(["git", "branch", "--show-current"])
    if current != branch:
        raise RuntimeError(f"发布必须在远程默认分支 {branch} 上执行，当前分支为 {current or '<detached>'}")

    remote_head = run(["git", "rev-parse", "--verify", f"refs/remotes/origin/{branch}"])
    return run(["git", "rev-parse", "HEAD"]), remote_head


def release_commit_at_head(head: str, remote_head: str) -> tuple[int, int, int] | None:
    """识别可继续发布的版本提交，拒绝未同步的普通提交。"""
    subject = run(["git", "show", "-s", "--format=%s", head])
    version = subject.removeprefix(RELEASE_COMMIT_PREFIX)
    if subject != version and TAG_RE.fullmatch(version):
        if head == remote_head or run(["git", "rev-parse", f"{head}^"], check=False) == remote_head:
            return parse_version(version)
    if head != remote_head:
        raise RuntimeError("当前分支未与 origin 同步，请先提交并推送代码后再发布")
    return None


def latest_tag(prefix: str) -> tuple[tuple[int, int, int], str] | None:
    """读取远端指定前缀下最大的语义化版本 tag。"""
    refs = run(["git", "for-each-ref", "--format=%(refname)", REMOTE_TAGS + f"{prefix}v*"])
    tags = [ref.removeprefix(REMOTE_TAGS) for ref in refs.splitlines()]
    parsed: list[tuple[tuple[int, int, int], str]] = []
    for tag in tags:
        if not tag.startswith(prefix):
            continue
        raw = tag[len(prefix) :]
        if not TAG_RE.fullmatch(raw):
            continue
        parsed.append((parse_version(raw), tag))
    if not parsed:
        return None
    parsed.sort(key=lambda item: item[0], reverse=True)
    return parsed[0]


def next_version(latest: tuple[int, int, int] | None) -> tuple[int, int, int]:
    """计算下一个 patch 版本。"""
    if latest is None:
        return 0, 0, 1
    major, minor, patch = latest
    patch += 1
    if patch >= 100:
        minor += 1
        patch = 0
    if minor >= 100:
        major += 1
        minor = 0
    return major, minor, patch


def resolve_version(requested: str | None) -> tuple[int, int, int]:
    """解析显式版本，未指定时按根目录最新 tag 自动递增。"""
    if requested:
        return parse_version(requested)

    root_latest = latest_tag("")
    backend_latest = latest_tag("backend/")
    if root_latest and backend_latest and root_latest[0] != backend_latest[0]:
        raise RuntimeError(
            f"根目录与 backend 最新 tag 不一致: {root_latest[1]} / {backend_latest[1]}，请显式指定 VERSION 修复版本线"
        )
    latest = root_latest[0] if root_latest else backend_latest[0] if backend_latest else None
    return next_version(latest)


def tag_commit(tag: str) -> str:
    """读取远端 tag 指向的提交，兼容附注标签。"""
    return run(["git", "rev-parse", "--verify", "--quiet", f"{REMOTE_TAGS}{tag}^{{commit}}"], check=False)


def release_tags(version: tuple[int, int, int]) -> tuple[str, ...]:
    """生成根项目和 Backend 发布 tag。"""
    root_tag = tag_text(version)
    return root_tag, f"backend/{root_tag}"


def resolve_release_tags(version: tuple[int, int, int], commit: str | None = None) -> tuple[str, ...]:
    """检查所有目标标签，返回尚未推送的最终标签。"""
    missing = []
    for tag in release_tags(version):
        current = tag_commit(tag)
        if current and current != commit:
            raise RuntimeError(f"远端 tag {tag} 已指向其他提交，拒绝覆盖")
        if not current:
            missing.append(tag)
    return tuple(missing)


def update_project_version(version: tuple[int, int, int]) -> bool:
    """将后端服务版本更新为不带 v 前缀的发布版本。"""
    target = version_text(version)
    try:
        content = PROJECT_VERSION_FILE.read_text(encoding="utf-8")
    except OSError as err:
        raise RuntimeError(f"无法读取后端版本文件: {PROJECT_VERSION_FILE}: {err}") from err
    updated, count = PROJECT_VERSION_RE.subn(rf"\g<1>{target}\g<2>", content)
    if count != 1:
        raise RuntimeError(f"后端版本文件中应有且只有一个 Version 定义: {PROJECT_VERSION_FILE}")
    if updated == content:
        return False
    PROJECT_VERSION_FILE.write_text(updated, encoding="utf-8")
    return True


def commit_all_changes(version: tuple[int, int, int]) -> None:
    """提交版本更新以及工作区中的全部本地改动。"""
    status = run(["git", "status", "--porcelain"])
    if not status:
        return
    run(["git", "add", "-A"])
    run(["git", "commit", "-m", RELEASE_COMMIT_PREFIX + tag_text(version)])


def run_frontend_package() -> None:
    """检查并打包全部前端 npm 包。"""
    run_stream(["make", "-C", "frontend", "package"])


def push_branch(branch: str, commit: str) -> None:
    """推送已校验的版本提交到默认分支。"""
    run(["git", "push", "--no-follow-tags", "origin", f"{commit}:refs/heads/{branch}"])


def push_tag(tag: str, commit: str) -> None:
    """从指定提交推送新标签，避免使用同名本地标签。"""
    ref = f"refs/tags/{tag}"
    run(["git", "push", "--no-follow-tags", "origin", f"{commit}:{ref}"])
    print(f"已推送 tag: {tag}")
    if not run(["git", "rev-parse", "--verify", "--quiet", ref], check=False):
        try:
            run(["git", "update-ref", ref, commit, ""])
        except RuntimeError as err:
            print(f"远端标签已推送，本地标签同步失败: {err}", file=sys.stderr)


def run_backend_tests() -> None:
    """发布前执行后端完整测试。"""
    run_stream(["go", "test", "./..."], cwd=ROOT / "backend")


def main() -> int:
    """检查并发布根项目和后端，支持中断后补推缺失的标签。"""
    parser = argparse.ArgumentParser(description="统一发布根项目和 backend tag")
    parser.add_argument("--version", help="目标版本，支持 X.Y.Z 或 vX.Y.Z；不指定时自动递增")
    parser.add_argument("--dry-run", action="store_true", help="仅检查并打印目标，不修改文件、不提交、不推送")
    args = parser.parse_args()

    try:
        branch = detect_remote_branch()
        fetch_remote(branch)
        head, remote_head = ensure_release_branch(branch)
        version = release_commit_at_head(head, remote_head)
        dirty = bool(run(["git", "status", "--porcelain"]))
        requested = parse_version(args.version) if args.version else None
        if version is None and not dirty:
            latest = latest_tag("")
            if latest and tag_commit(latest[1]) == head:
                version = latest[0]

        if version is not None:
            tags = resolve_release_tags(version, head)
            if not dirty or tags or head != remote_head:
                if dirty:
                    raise RuntimeError(f"{tag_text(version)} 发布待续跑，工作区有新改动，请先保存后重试")
                if requested is not None and requested != version:
                    raise RuntimeError(f"当前提交对应 {tag_text(version)}，无法发布为 {args.version}")
                print(f"继续检查发布 {tag_text(version)}，待补推标签: {', '.join(tags) or '无'}")
                if args.dry_run:
                    print("dry-run：未推送分支或 tag。")
                    return 0
                if head != remote_head:
                    run_backend_tests()
                    run_frontend_package()
                    push_branch(branch, head)
                for tag in tags:
                    push_tag(tag, head)
                return 0

        version = resolve_version(args.version)
        tags = resolve_release_tags(version)
        target = version_text(version)
        print(f"发布版本: {target}")
        print(f"发布顺序: 后端测试 -> 前端打包 -> 版本提交 -> 推送分支 -> {' -> '.join(tags)}")

        if args.dry_run:
            print("dry-run：未修改文件、未提交、未推送。")
            return 0

        update_project_version(version)
        run_backend_tests()
        run_frontend_package()
        commit_all_changes(version)
        commit = run(["git", "rev-parse", "HEAD"])
        push_branch(branch, commit)
        for tag in tags:
            push_tag(tag, commit)
        return 0
    except RuntimeError as err:
        print(str(err), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
