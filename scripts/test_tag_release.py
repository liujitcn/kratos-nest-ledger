import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from scripts import tag_release


class TagReleaseTests(unittest.TestCase):
    def test_release_tags_resume_only_matching_tags(self) -> None:
        """仅补推同一提交缺失的标签，不覆盖已发布版本。"""
        version = (0, 1, 19)
        self.assertEqual(tag_release.release_tags(version), ("v0.1.19", "backend/v0.1.19"))
        with patch.object(tag_release, "tag_commit", side_effect={"backend/v0.1.19": "head"}.get):
            self.assertEqual(tag_release.resolve_release_tags(version, "head"), ("v0.1.19",))
            with self.assertRaisesRegex(RuntimeError, "拒绝覆盖"):
                tag_release.resolve_release_tags(version, "other")

    def test_release_recovers_with_conflicting_local_tag_and_missing_root_tag(self) -> None:
        """在隔离仓库验证同名本地标签不影响远端发布和断点恢复。"""
        with tempfile.TemporaryDirectory() as directory:
            checkout = Path(directory) / "checkout"
            remote = Path(directory) / "origin.git"
            subprocess.run(["git", "init", "--quiet", "--bare", str(remote)], check=True)
            subprocess.run(["git", "init", "--quiet", "--initial-branch=main", str(checkout)], check=True)

            run = tag_release.run

            def git(*args: str) -> str:
                return run(["git", *args], cwd=checkout)

            git("config", "user.name", "Release test")
            git("config", "user.email", "release@example.invalid")
            git("config", "commit.gpgsign", "false")
            git("config", "fetch.pruneTags", "true")
            git("remote", "add", "origin", str(remote))
            git("commit", "--quiet", "--allow-empty", "-m", "Initial commit")
            base = git("rev-parse", "HEAD")
            git("push", "origin", "main", f"{base}:refs/tags/v0.1.18")
            git("commit", "--quiet", "--allow-empty", "-m", "chore(release): 统一升级 v0.1.19")
            head = git("rev-parse", "HEAD")
            git("tag", "v0.1.18", head)

            with patch.object(tag_release, "run", side_effect=lambda cmd, **kwargs: run(cmd, cwd=checkout, **kwargs)):
                tag_release.fetch_remote("main")
                self.assertEqual(tag_release.tag_commit("v0.1.18"), base)
                self.assertEqual(git("rev-parse", "refs/tags/v0.1.18"), head)
                self.assertEqual(tag_release.release_commit_at_head(head, base), (0, 1, 19))
                with self.assertRaisesRegex(RuntimeError, "未与 origin 同步"):
                    tag_release.release_commit_at_head(base, head)

                git("push", "origin", "main", f"{head}:refs/tags/backend/v0.1.19")
                tag_release.fetch_remote("main")
                self.assertEqual(tag_release.release_commit_at_head(head, head), (0, 1, 19))
                git("tag", "v0.1.19", base)
                tag_release.push_tag("v0.1.19", head)
                tag_release.fetch_remote("main")
                self.assertEqual(tag_release.tag_commit("v0.1.19"), head)
                self.assertEqual(git("rev-parse", "refs/tags/v0.1.19"), base)
                self.assertEqual(git("rev-parse", "refs/tags/v0.1.18"), head)
