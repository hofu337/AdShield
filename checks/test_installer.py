"""Offline tests of install.sh on a disposable, simulated OpenWrt filesystem."""

import hashlib
from pathlib import Path
import re
import shlex
import shutil
import subprocess
import tempfile
import unittest


REPO = Path(__file__).resolve().parents[1]
ARCHES = {
    # Package architecture, kernel machine, apk-tools build architecture
    "x86_64": ("x86_64", "x86_64"),
    "aarch64_generic": ("aarch64", "aarch64"),
    "aarch64_cortex-a53": ("aarch64", "aarch64"),
    "aarch64_cortex-a72": ("aarch64", "aarch64"),
    "aarch64_cortex-a76": ("aarch64", "aarch64"),
    "arm_cortex-a7_neon-vfpv4": ("armv7l", "armv7"),
    "arm_cortex-a15_neon-vfpv4": ("armv7l", "armv7"),
    "mips_24kc": ("mips", "mips"),
    "mipsel_24kc": ("mips", "mipsel"),
}

STUBS = r"""
ACTION=install
WORK="$ROOT/tmp"
uname() { case "$1" in -s) echo Linux ;; -m) echo "$MACHINE" ;; *) exit 95 ;; esac; }
df() { printf 'disk 999999 0 %s 1%% /\n' "$FREE"; }
opkg() {
    case "$*" in
        print-architecture) printf 'arch all 1\narch noarch 1\narch %s 10\n' "$NATIVE" ;;
        'status libc') printf 'Package: libc\nArchitecture: %s\nStatus: install hold installed\n' "$NATIVE" ;;
        'status adshield') printf 'Package: adshield\nVersion: %s\nStatus: install user installed\n' "$VERSION" ;;
        *) exit 95 ;;
    esac
}
apk() {
    case "$*" in
        --version) echo "apk-tools $APK_TOOLS, compiled for $APK_CPU." ;;
        --print-arch) echo "$APK_CPU" ;;
        '--no-network list --installed libc') echo "libc-1.2.5-r1 $NATIVE {libc} (MIT) [installed]" ;;
        '--no-network list --installed adshield') echo "adshield-$VERSION $NATIVE {package/adshield} (MIT) [installed]" ;;
        *) exit 95 ;;
    esac
}
mock_transfer() {
    while [ "$#" -gt 1 ]; do
        case "$1" in -o|-O) shift; dest=$1 ;; esac
        shift
    done
    case "$dest" in "$WORK"/*) ;; *) exit 95 ;; esac
    case "$1" in
        "$API?per_page=100") echo fixture >"$dest" ;;
        "$BASE/v$NEW/SHA256SUMS") cat "$ROOT/manifest" >"$dest" ;;
        "$BASE/v$NEW/$NAME") cat "$ROOT/payload" >"$dest" ;;
        *) exit 95 ;;
    esac
}
wget() { mock_transfer "$@"; }
if [ "$TRANSFER" = curl ]; then curl() { mock_transfer "$@"; }; fi
"""


def release_filter(entries, stable=()):
    """Generate responses for the exact jsonfilter expressions used by choose_release."""
    values = {"@[*].tag_name": [entry[0] for entry in entries]}
    for i, (tag, draft, assets) in enumerate(entries):
        prefix = f"@[{i}]"
        values[prefix + ".draft"] = ["true" if draft else "false"]
        values[prefix + ".prerelease"] = ["false" if tag in stable else "true"]
        base = f"https://github.com/hofu337/AdShield/releases/download/{tag}/"
        values[prefix + ".assets[@.state='uploaded'].browser_download_url"] = [base + n for n in assets]
        for name in assets:
            values[prefix + f".assets[@.name='{name}'].id"] = ["12345"]
            values[prefix + f".assets[@.name='{name}'].digest"] = ["sha256:" + "a" * 64]
    cases = [f"{shlex.quote(key)}) printf '%s\\n' {shlex.join(rows)} ;;"
             for key, rows in values.items()]
    return 'jsonfilter() { case "$4" in\n' + "\n".join(cases) + '\n*) exit 95 ;; esac; }\n'


class Installer(unittest.TestCase):
    @staticmethod
    def fixture_paths(source):
        return re.sub(r"(?<![\w/])(?=/(?:etc|usr|lib|proc|sys|bin|tmp|www)/)",
                      '"$ROOT"', source)

    @classmethod
    def setUpClass(cls):
        source = (REPO / "install.sh").read_text()
        # Copy only the preflight/download functions; never run the entry point.
        end = source.index("\n}", source.index("\nfetch_package() {")) + 2
        cls.prefix = cls.fixture_paths(source[:end])
        cls.manifest = {row.split()[1] for row in (REPO / "SHA256SUMS").read_text().splitlines()}

    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        for directory in ("tmp", "etc/apk", "usr/lib/opkg", "lib/apk/db", "bin", "proc/self", "tools"):
            (self.root / directory).mkdir(parents=True)
        # Only the utilities needed by the tested functions are accessible via PATH.
        for name in ("awk", "cat", "grep", "tr", "wc", "hexdump", "sha256sum"):
            cmd = shutil.which(name)
            if not cmd and name == "hexdump":
                continue
            self.assertIsNotNone(cmd, name)
            (self.root / "tools" / name).symlink_to(cmd)
        self.sh = [shutil.which("busybox"), "ash"] if shutil.which("busybox") else ["/bin/sh"]

    def check_shell(self, body="platform", *, pm="opkg", arch="x86_64", os_id="OpenWrt",
                    version=None, kernel=None, native=None, apk_cpu=None, config_arch=None, apk_tools="3.0.5",
                    db=None, uid=0, endian=None, free=16384, transfer="curl", missing_arch=False,
                    refusal=None):
        machine, build = ARCHES.get(arch, ("x86_64", "x86_64"))
        db = db if db is not None else [pm]
        for mgr, path in (("opkg", "usr/lib/opkg/status"), ("apk", "lib/apk/db/installed")):
            file = self.root / path
            if mgr in db:
                file.write_text("fixture package database")
            elif file.exists():
                file.unlink()
        release = version or ("25.12.0" if pm == "apk" else "24.10.5")
        (self.root / "etc/openwrt_release").write_text(
            f"DISTRIB_ID='{os_id}'\nDISTRIB_RELEASE='{release}'\n"
            f"DISTRIB_ARCH='{'' if missing_arch else arch}'\n")
        (self.root / "etc/rc.common").touch()
        (self.root / "etc/apk/arch").write_text((config_arch or arch) + "\n")
        (self.root / "proc/self/status").write_text(f"Uid:\t{uid}\n")
        (self.root / "bin/busybox").write_bytes(b"\x7fELF\x01" + bytes([endian or (2 if arch == "mips_24kc" else 1)]))
        script = self.root / "run.sh"
        script.write_text(self.prefix + "\n" + STUBS + "\n" + body + "\n")
        env = dict(ROOT=str(self.root), PATH=str(self.root / "tools"), MACHINE=kernel or machine,
                   APK_CPU=apk_cpu or build, NATIVE=native or arch, VERSION="0.1.0-r9",
                   APK_TOOLS=apk_tools, FREE=str(free), TRANSFER=transfer)
        if not (self.root / "tools/hexdump").exists():
            env["ENDIAN"] = str((self.root / "bin/busybox").read_bytes()[5])
            script.write_text('hexdump() { echo "$ENDIAN"; }\n' + script.read_text())
        result = subprocess.run([*self.sh, str(script)], cwd=self.root, env=env, text=True,
                                capture_output=True, timeout=10)
        if refusal:
            self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
            self.assertIn(refusal, result.stderr)
        else:
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        return result.stdout

    def test_release_architecture_matrix(self):
        for arch in ARCHES:
            for pm in ("opkg", "apk"):
                with self.subTest(pm=pm, arch=arch):
                    output = self.check_shell('platform; pkg_name "$(installed)"', arch=arch, pm=pm)
                    name = (f"adshield_0.1.0-r9_{arch}.ipk" if pm == "opkg"
                            else f"adshield-{arch}-0.1.0-r9.apk")
                    self.assertEqual(output.splitlines()[-1], name)
                    self.assertIn(name, self.manifest)

    def test_legacy_version_label(self):
        self.check_shell("matches_installed 0.1.0-r2 'AdShield 0.1.0'")
        self.check_shell("matches_installed 0.1.0-r3 'AdShield 0.1.0-r3'")
        for wrong in ("0.1.0", "0.1.0-r2", "0.1.0-r4"):
            self.check_shell(f"matches_installed 0.1.0-r3 'AdShield {wrong}' || die 版本不符",
                             refusal="版本不符")

    def test_firmware_variants(self):
        for version in ("22.03.7", "23.05.6", "24.10.5"):
            output = self.check_shell(version=version, os_id="iStoreOS", missing_arch=True)
            self.assertIn(f"iStoreOS {version}", output)
        (self.root / "etc/os-release").write_text('ID="istoreos"\n')
        self.assertIn("iStoreOS", self.check_shell())
        output = self.check_shell(pm="apk", arch="aarch64_generic", missing_arch=True)
        self.assertIn("aarch64_generic", output)

    def test_snapshot_and_backported_managers(self):
        for system in ("OpenWrt", "Kwrt", "iStoreOS", "ImmortalWrt", "FriendlyWrt"):
            for pm in ("opkg", "apk"):
                for version in ("21.02.7", "21.02-SNAPSHOT", "22.03-SNAPSHOT", "23.05-SNAPSHOT", "24.10-SNAPSHOT",
                                "25.12-SNAPSHOT", "25.12.6", "25.12.0-rc1", "24.10.0-rc4", "SNAPSHOT"):
                    with self.subTest(system=system, pm=pm, version=version):
                        result = self.check_shell('platform; pkg_name "$(installed)"', version=version,
                                                  pm=pm, arch="aarch64_generic", os_id=system)
                        self.assertIn("aarch64_generic", result)
                        self.assertTrue(result.strip().endswith(".ipk" if pm == "opkg" else ".apk"))

    def test_ambiguous_and_incomplete_metadata(self):
        meta = self.root / "etc/os-release"
        meta.write_text('ID=kwrt\nVERSION_ID="25.12-snapshot"\nOPENWRT_ARCH=aarch64_generic\n')
        self.assertIn("Kwrt 25.12-SNAPSHOT", self.check_shell(version="25.12-SNAPSHOT",
                      os_id="Kwrt", arch="aarch64_generic", pm="opkg"))
        self.check_shell(os_id="Kwrt", refusal="架构冲突")
        self.check_shell(missing_arch=True, arch="aarch64_generic", refusal="版本冲突")
        self.assertIn("aarch64_generic", self.check_shell(
            version="25.12-SNAPSHOT", missing_arch=True, arch="aarch64_generic", os_id="OpenWrt"))
        meta.write_text('ID=other\n')
        self.check_shell(refusal="系统标识")
        meta.unlink()
        self.check_shell('opkg() { case "$*" in print-architecture) echo "arch x86_64 10";; esac; }; platform',
                         version="SNAPSHOT", refusal="libc")
        self.check_shell('opkg() { case "$*" in print-architecture) echo "arch x86_64 10";; '
                         '*) printf "Architecture: aarch64_generic\\nStatus: install ok installed\\n";; esac; }; platform',
                         refusal="libc")

    def test_invalid_platforms(self):
        for kwargs, message in [
            (dict(uid=1000), "root"), (dict(os_id="UnknownFirmware"), "兼容"),
            (dict(version="19.07.10"), "未验证"), (dict(version="future"), "未验证"),
            (dict(version="25.12-typo"), "未验证"), (dict(version="24.102"), "未验证"),
            (dict(db=[]), "数据库"), (dict(db=["opkg", "apk"]), "数据库"),
            (dict(arch="riscv64", kernel="riscv64"), "没有匹配"),
            (dict(kernel="armv7l"), "没有匹配"), (dict(native="mips_24kc"), "opkg 不接受"),
            (dict(pm="apk", apk_tools="2.14.0"), "apk-tools"),
            (dict(pm="apk", native="mipsel_24kc"), "libc"),
            (dict(pm="apk", config_arch="mips_24kc"), "apk 配置架构"),
            (dict(pm="apk", apk_cpu="aarch64"), "apk 架构"),
            (dict(arch="mips_24kc", endian=1), "大小端"),
            (dict(arch="mipsel_24kc", endian=2), "大小端"),
        ]:
            with self.subTest(**kwargs):
                self.check_shell(**kwargs, refusal=message)

    def test_derivative_ids_and_version_conflicts(self):
        meta = self.root / "etc/os-release"
        for system in ("ImmortalWrt", "FriendlyWrt"):
            for first, second in [(system, "openwrt"), ("OpenWrt", system.lower()), ("", system.lower())]:
                with self.subTest(first=first, second=second):
                    meta.write_text(f'ID="{second}"\nVERSION_ID="24.10.5"\nOPENWRT_BOARD="rockchip/armv8"\n')
                    output = self.check_shell(os_id=first, arch="aarch64_generic")
                    self.assertIn(system, output)
                    self.assertIn("rockchip/armv8", output)
        self.check_shell(os_id="ImmortalWrt", refusal="标识不一致")
        meta.write_text("ID=immortalwrt\nVERSION_ID=24.10.4\n")
        self.check_shell(refusal="版本冲突")
        meta.write_text("ID=friendlywrt\nID=openwrt\n")
        self.check_shell(refusal="重复")
        meta.write_text('ID=custom\nID_LIKE="lede openwrt"\n')
        self.check_shell(refusal="系统标识")
        meta.write_text("ID=friendlywrt\nOPENWRT_BOARD=rockchip/armv8\n")
        self.check_shell("echo DISTRIB_TARGET=x86/64 >> \"$ROOT/etc/openwrt_release\"; platform",
                         refusal="目标冲突")
        meta.write_text("ID=openwrt\nVERSION_ID=25.12-snapshot\nOPENWRT_ARCH=aarch64_generic\n")
        self.assertIn("25.12-snapshot", self.check_shell(
            ': > "$ROOT/etc/openwrt_release"; platform', arch="aarch64_generic", pm="apk"))

    def test_ambiguous_package_database(self):
        for command in ("unset -f opkg", "unset -f apk"):
            self.check_shell(command + "; platform", db=["opkg", "apk"], refusal="数据库")
        self.check_shell("unset -f opkg; platform", refusal="缺少对应包管理器")
        self.check_shell("opkg() { case \"$*\" in print-architecture) echo 'arch x86_64 10';; "
                         "*) printf 'Architecture: mips_24kc\\nArchitecture: x86_64\\n"
                         "Status: install ok installed\\n';; esac; }; platform", refusal="libc")
        self.check_shell(pm="apk", config_arch="x86_64\naarch64_generic", refusal="架构不唯一")
        self.check_shell("apk() { case \"$*\" in --version) echo apk-tools 3.0.5;; "
                         "--print-arch) echo x86_64;; *) printf 'libc-1 x86_64\\nlibc-2 aarch64_generic\\n';; "
                         "esac; }; platform", pm="apk", refusal="libc")

    def test_board_identification_and_privacy(self):
        dmi = self.root / "sys/class/dmi/id"
        dmi.mkdir(parents=True)
        (dmi / "product_name").write_text("System Product Name\n")
        (dmi / "board_name").write_text("Firewall-4L\nprivate-data\n")
        (dmi / "sys_vendor").write_text("Test OEM\n")
        (dmi / "product_serial").write_text("private-data\n")
        output = self.check_shell("platform; device_info")
        self.assertIn("Test OEM Firewall-4L", output)
        self.assertNotIn("private-data", output)
        mock = """ubus() { echo private-data; }
jsonfilter() { [ "$*" = '-q -e @.model' ] && echo 'FriendlyElec NanoPi R5S'; }
platform; device_info"""
        output = self.check_shell(mock, arch="aarch64_generic")
        self.assertIn("FriendlyElec NanoPi R5S", output)
        self.assertNotIn("private-data", output)
        (self.root / "tmp/sysinfo").mkdir()
        (self.root / "tmp/sysinfo/model").write_text("Test ARM\n")
        self.assertIn("Test ARM", self.check_shell("platform; device_info", arch="aarch64_generic"))

    def test_read_only_services_and_ports(self):
        init = self.root / "etc/init.d"
        init.mkdir()
        for name in ("passwall", "openclash", "open-box", "dnsmasq"):
            script = init / name
            script.write_text('#!/bin/sh\necho unsafe > "$ROOT/ran"\n')
            script.chmod(0o755)
        (self.root / "tmp/ports").write_text(
            "tcp 0 0 192.0.2.11:53 0.0.0.0:* LISTEN\nudp 0 0 :::53 :::*\n"
            "tcp 0 0 [::]:5354 :::* LISTEN\nudp 0 0 192.0.2.11:18088 0.0.0.0:*\n")
        output = self.check_shell("""ubus() { case "$*" in *dnsmasq*) echo true;; *) echo false;; esac; }
jsonfilter() { cat; }
network_info; port_info""")
        for expected in ("PassWall", "OpenClash", "Open-Box", "procd 确认运行： dnsmasq。",
                         "53 TCP/UDP", "5354 TCP", "8088 未监听"):
            self.assertIn(expected, output)
        self.assertNotIn("192.0.2.11", output)
        self.assertFalse((self.root / "ran").exists())

    def test_memory_guard(self):
        mem = self.root / "proc/meminfo"
        mem.write_text("MemAvailable: 49152 kB\n")
        self.assertIn("49152 KiB", self.check_shell("memory_check 49152"))
        self.check_shell("memory_check 49153", refusal="内存不足")
        for bad in ("MemTotal: 65536 kB", "MemAvailable: unknown kB", "MemAvailable: 256 MB"):
            mem.write_text(bad + "\n")
            self.check_shell("memory_check 49152", refusal="无法确认可用内存")

    def test_standalone_inspection(self):
        for path in ("sys/class/dmi/id", "usr/share/luci/menu.d", "www/luci-static/resources/view",
                     "etc/init.d", "etc/config"):
            (self.root / path).mkdir(parents=True)
        for path, content in {
            "etc/os-release": 'ID=immortalwrt\nVERSION_ID=24.10.5\nOTHER=private-data\n',
            "sys/class/dmi/id/sys_vendor": "OEM\n",
            "sys/class/dmi/id/product_name": "FW-4\n",
            "sys/class/dmi/id/product_serial": "private-data\n",
            "etc/init.d/passwall": "private-data",
            "etc/config/openclash": "private-data",
            "www/luci-static/resources/luci.js": "fixture",
            "www/luci-static/resources/rpc.js": "fixture",
            "proc/meminfo": "MemAvailable: 65536 kB\n",
        }.items():
            (self.root / path).write_text(content)
        source = self.fixture_paths((REPO / "checks/inspect.sh").read_text())
        mock = """ubus() { echo private-data; }
jsonfilter() { [ "$*" = '-q -e @.model' ] && echo 'OEM FW-4'; }
netstat() { printf 'udp 0 0 192.0.2.11:53 0.0.0.0:*\\nudp 0 0 :::53 :::*\\n'; }
"""
        output = self.check_shell(mock + source, os_id="ImmortalWrt")
        for expected in ("ID=immortalwrt", "database=opkg", "libc_arch=x86_64", "model=OEM FW-4",
                         "product_name=FW-4", "luci=found", "service_entry=passwall",
                         "service_entry=openclash", "MemAvailable: 65536", "root_available_KiB=16384"):
            self.assertIn(expected, output)
        self.assertEqual(output.count("bound=udp/53"), 1)
        self.assertNotIn("192.0.2.11", output)
        self.assertNotIn("private-data", output)
        self.assertIn("database=ambiguous", self.check_shell(mock + source, db=["opkg", "apk"]))

    def test_space_guard(self):
        self.check_shell("space / 16384")
        self.check_shell("space / 16384", free=16383, refusal="只剩")
        self.check_shell("space / 16384", free="unknown", refusal="可用空间")

    def test_selection_and_downgrade(self):
        rows = []
        for revision in (11, 10, 12, 13, 9, 14):
            version = f"0.1.0-r{revision}"
            arch = "mips_24kc" if revision == 12 else "x86_64"
            assets = [f"adshield_{version}_{arch}.ipk"]
            if revision != 11:
                assets.append("SHA256SUMS")
            if revision == 14:
                assets[0] += ".bak"
            rows.append(("v" + version, revision == 13, assets))
        script = release_filter(rows) + 'platform; choose_release; echo "$NEW"'
        self.assertEqual(self.check_shell(script).splitlines()[-1], "0.1.0-r10")
        self.check_shell("OLD=0.1.0-r11\n" + script, refusal="降级")
        self.check_shell(script, pm="apk", refusal="没有")

    def test_numeric_tags_and_legacy_rollback(self):
        for pm in ("opkg", "apk"):
            tags = ["v0.1.0-r9", "0.2.0", "0.10.0", "v0.11.0", "0.10.2-rc1",
                    "0.10.1", "0.12.0-r1", "0.010.5", "1234567890.0.0"]
            def package(v):
                if pm == "apk":
                    return f"adshield-x86_64-{v}.apk"
                return f"adshield_{v}_x86_64.ipk"
            rows = [(tag, False, [package(tag.lstrip("v")), "SHA256SUMS"]) for tag in tags]
            choose = release_filter(rows, stable=set(tags)-{"0.10.1"}) + 'platform; choose_release; echo "$NEW"'
            self.assertEqual(self.check_shell("OLD=0.1.0-r9; "+choose, pm=pm).splitlines()[-1], "0.10.1")
            self.assertEqual(self.check_shell("ACTION=auto-update; "+choose, pm=pm).splitlines()[-1], "0.10.0")
            self.check_shell("OLD=0.11.0; "+choose, pm=pm, refusal="降级")
        self.assertEqual(self.check_shell("release_tag 0.1.0-r9"), "v0.1.0-r9")
        self.assertEqual(self.check_shell("release_tag 0.2.0"), "0.2.0")

    def test_auto_update_only_uses_stable(self):
        rows = [(f"v0.1.0-r{i}", False, [f"adshield_0.1.0-r{i}_x86_64.ipk", "SHA256SUMS"])
                for i in (8, 4)]
        script = release_filter(rows, stable={"v0.1.0-r4"}) + 'platform; choose_release; echo "$NEW"'
        self.assertEqual(self.check_shell(script).splitlines()[-1], "0.1.0-r8")
        self.assertEqual(self.check_shell("ACTION=auto-update\n" + script).splitlines()[-1], "0.1.0-r4")
        self.check_shell("ACTION=auto-update; OLD=0.1.0-r8\n" + script, refusal="降级")
        self.check_shell("ACTION=auto-update\n" + release_filter(rows) + "platform; choose_release",
                         refusal="没有")

    def test_release_integrity_constants(self):
        manifest = (REPO / "SHA256SUMS").read_bytes()
        key = (REPO / "packaging/openwrt/adshield-r4.pem").read_text()
        self.assertIn(hashlib.sha256(manifest).hexdigest(), (REPO / "install.sh").read_text())
        for name in ["install.sh", "packaging/openwrt/manage.sh"]:
            self.assertEqual((REPO / name).read_text().count(key), 1)
        manager = (REPO / "packaging/openwrt/manage.sh").read_bytes()
        self.assertIn(hashlib.sha256(manager).hexdigest() + "  manage.sh", manifest.decode().splitlines())

    def test_sha_checks(self):
        payload = b"local test package"
        digest = hashlib.sha256(payload).hexdigest()
        for variant in ("curl", "wget", "corrupt", "duplicate", "api", "pinned"):
            with self.subTest(variant=variant):
                version = "0.1.0-r9" if variant == "pinned" else "0.1.0-r10"
                row = f"{digest}  adshield_{version}_x86_64.ipk\n"
                data = (row * (2 if variant == "duplicate" else 1)).encode()
                (self.root / "manifest").write_bytes(data)
                (self.root / "payload").write_bytes(b"changed" if variant == "corrupt" else payload)
                mh = hashlib.sha256(data).hexdigest()
                ph = "0" * 64 if variant == "api" else digest
                refusal = {"duplicate": "摘要", "api": "摘要", "corrupt": "SHA-256",
                           "pinned": "SHA-256"}.get(variant)
                script = (f'platform; NEW={version}; NAME=$(pkg_name "$NEW"); '
                          f'fetch_package "$NEW" "$WORK/package" sha256:{mh} sha256:{ph}')
                self.check_shell(script, transfer="wget" if variant == "wget" else "curl", refusal=refusal)


if __name__ == "__main__":
    unittest.main()
