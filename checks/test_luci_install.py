"""Exercise the LuCI fragment inside install.sh using temporary directories and stub RPC."""
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest


class LuCIInstall(unittest.TestCase):
    def setUp(self):
        source = Path(__file__).resolve().parents[1] / "install.sh"
        body = source.read_text().split("# BEGIN ADSHIELD LUCI\n", 1)[1]
        self.assertIn("# END ADSHIELD LUCI", body)
        body = body.split("# END ADSHIELD LUCI", 1)[0]
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.resources = self.root / "www/luci-static/resources"
        self.view = self.resources / "view/adshield.js"
        self.menu = self.root / "usr/share/luci/menu.d/luci-app-adshield.json"
        self.view.parent.mkdir(parents=True)
        self.menu.parent.mkdir(parents=True)
        for name in ["luci.js", "rpc.js"]:
            (self.resources / name).write_text("// fixture\n")
        self.script = body.replace("/www/", '"$ROOT"/www/').replace("/usr/share/", '"$ROOT"/usr/share/')

    def run_shell(self, command, success=True):
        script = 'set -eu\numask 077\nsay() { :; }\nwarn() { echo "$*" >&2; }\n'
        with tempfile.TemporaryDirectory(dir=self.root) as work:
            result = subprocess.run(["sh", "-c", script + self.script + "\n" + command],
                                    env=dict(os.environ, ROOT=str(self.root), WORK=work),
                                    capture_output=True, text=True)
        self.assertEqual(result.returncode == 0, success, result.stderr)
        return result.stderr

    def test_install_and_uninstall(self):
        self.run_shell("luci_install")
        menu = json.loads(self.menu.read_text())["admin/services/adshield"]
        self.assertEqual(menu["action"], dict(type="view", path="adshield"))
        self.assertEqual(menu["depends"]["acl"], ["luci-base"])
        for path in (self.menu, self.view):
            self.assertEqual(path.stat().st_mode & 0o777, 0o644)
        self.run_shell("luci_install")
        self.run_shell("luci_remove")
        self.assertFalse(self.menu.exists() or self.view.exists())
        self.run_shell("luci_remove")

    def test_rollback(self):
        self.run_shell("luci_install; luci_rollback")
        self.assertFalse(self.menu.exists() or self.view.exists())
        self.run_shell("luci_install")
        self.view.write_text(self.view.read_text() + "// older\n")
        old = self.menu.read_bytes(), self.view.read_bytes()
        for action in ("luci_install", "luci_remove"):
            self.run_shell(action + "; luci_rollback; luci_rollback")
            self.assertEqual(old, (self.menu.read_bytes(), self.view.read_bytes()))
        # Fail the second atomic rename after the first succeeded.
        self.run_shell("""
mv() {
    if [ "$3" = "$LUCI_MENU" ] && [ ! -f "$WORK/fault" ]; then
        : > "$WORK/fault"; return 1
    fi
    command mv "$@"
}
luci_install""", False)
        self.assertEqual(old, (self.menu.read_bytes(), self.view.read_bytes()))

    def test_foreign_files(self):
        self.menu.write_text("foreign plugin")
        self.view.symlink_to(self.menu)
        for action in ("luci_install", "luci_remove"):
            self.run_shell(action, False)
        self.assertEqual(self.menu.read_text(), "foreign plugin")
        self.menu.unlink()
        self.run_shell("luci_install", False)
        self.assertTrue(self.view.is_symlink())
        self.view.unlink()
        (self.resources / "rpc.js").unlink()
        self.assertIn("--no-luci", self.run_shell("luci_preflight", False))

    def test_status_view(self):
        self.run_shell("luci_install")
        test = """
const assert = require('node:assert/strict');
const script = require('node:fs').readFileSync(process.argv[1], 'utf8');
const E = (tag, attrs, children) => ({tag, attrs, children});
async function render(info, ips, host, old) {
    const rpc = {declare: o => (...args) => {
        if (o.object === 'rc' && o.method === 'list') {
            assert.deepEqual(args, ['adshield']);
            return info ? Promise.resolve(info) : Promise.reject(new Error('denied'));
        }
        if ((o.object === 'luci' && o.method === 'getInitList') ||
            (o.object === 'service' && o.method === 'list')) {
            assert.deepEqual(args, ['adshield']);
            return old ? Promise.resolve(old[o.object]) : Promise.reject(new Error('denied'));
        }
        assert.equal(o.object + '.' + o.method, 'network.interface.dump');
        return Promise.resolve(ips);
    }};
    const page = Function('view','rpc','L','window','E',script)(
        {extend: v=>v}, rpc, {resolveDefault: (p,d)=>p.catch(()=>d)}, {location:{hostname:host}}, E);
    return page.render(await page.load());
}
(async function() {
    const lan = [{interface:'lan',up:true,'ipv4-address':[{address:'192.168.10.1'}]}];
    const ok = await render({running:true, enabled:1},lan,'router.lan');
    assert.match(JSON.stringify(ok), /运行中/);
    assert.match(JSON.stringify(ok), /已启用/);
    const link = ok.children.find(n=>n.tag==='a');
    assert.equal(link.attrs.href,'http://192.168.10.1:8088/');
    assert.equal(link.attrs.rel,'noopener noreferrer');
    for (const host of ['10.1.1.1.evil', '192.168.0.999','public.example','127.0.0.1','[::1]']) {
        const denied = await render(null,[],host);
        assert.match(JSON.stringify(denied), /无法读取/);
        assert.ok(!denied.children.some(n=>n.tag==='a'));
    }
    const off = await render({running:0,enabled:false},[],'172.16.0.1');
    assert.match(JSON.stringify(off), /未运行/);
    assert.equal(off.children.find(n=>n.tag==='a').attrs.href,'http://172.16.0.1:8088/');
    const older = await render(null, lan, 'router.lan', {
        luci: { enabled: false }, service: { instances: { a: { running: true } } }
    });
    assert.match(JSON.stringify(older), /运行中/);
    assert.match(JSON.stringify(older), /已禁用/);
})().catch(e=>{ console.error(e); process.exitCode = 1; });
"""
        subprocess.run(["node", "-e", test, str(self.view)], check=True)


if __name__ == "__main__":
    unittest.main()
