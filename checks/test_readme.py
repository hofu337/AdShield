"""Verify the public overview and the package links in the detailed catalogue."""

from pathlib import Path
import re
import unittest


ROOT = Path(__file__).resolve().parents[1]


class Overview(unittest.TestCase):
    def test_summary_and_package_links(self):
        home = (ROOT / "README.md").read_text()
        full = (ROOT / "docs/targets.md").read_text()
        self.assertNotRegex(home.replace("127.0.0.1", ""), r"\b[vV]?\d+\.\d+|开发与复验|go build|SDK|<details>|/Users/")
        rows = [line for line in home.splitlines() if line.startswith("|")]
        self.assertEqual(rows[0], "| 设备类别 | 目标型号数量 | 安装包下载入口 |")
        self.assertTrue(all(line.count("|") == 4 for line in rows))
        counts = [int(line.split("|")[2].strip(" *")) for line in rows[2:]]
        self.assertEqual(sum(counts[:-1]), counts[-1])
        self.assertEqual(counts[-1], len(re.findall(r"^\| \d+ \|", full, re.M)))
        for anchor in re.findall(r"docs/targets.md#([\w-]+)", home):
            self.assertIn(f'<a name="{anchor}"></a>', full)
        assets = {line.split()[1] for line in (ROOT / "SHA256SUMS").read_text().splitlines()}
        links = re.findall(r"/releases/download/[^/]+/([^ )]+)\)", full)
        self.assertTrue(links)
        self.assertLessEqual(set(links), assets | {"SHA256SUMS"})

    def test_ssh_examples(self):
        guide = (ROOT / "docs/install.md").read_text()
        commands = [line for line in (ROOT / "README.md").read_text().splitlines()
                    if line.startswith("(s=$(mktemp)")]
        self.assertEqual(len(commands), 4)
        for command in commands:
            self.assertIn(command, guide.splitlines())
        self.assertEqual({cmd.rsplit(" ", 1)[1] for cmd in commands},
                         {"install)", "update)", "uninstall)"})
