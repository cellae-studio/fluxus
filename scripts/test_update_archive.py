import io
from pathlib import Path
import stat
import tarfile
import tempfile
import unittest
import zipfile

from check_update_archive import validate_archive


class UpdateArchiveContract(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.archive = Path(self.directory.name) / "update"

    def zip(self, names, symlink=None):
        with zipfile.ZipFile(self.archive, "w") as archive:
            for name in names:
                entry = zipfile.ZipInfo(name)
                entry.create_system = 3
                entry.external_attr = (stat.S_IFLNK if name == symlink else stat.S_IFREG) << 16
                archive.writestr(entry, b"executable")

    def tar(self, name="fluxus", kind=tarfile.REGTYPE):
        with tarfile.open(self.archive, "w:gz") as archive:
            entry = tarfile.TarInfo(name)
            entry.type = kind
            entry.linkname = "/outside" if kind != tarfile.REGTYPE else ""
            entry.size = 10 if kind == tarfile.REGTYPE else 0
            archive.addfile(entry, io.BytesIO(b"executable") if entry.size else None)

    def test_platform_layouts(self):
        for platform, names in (
            ("darwin", ["fluxus.app/Contents/MacOS/fluxus", "fluxus.app/Contents/Info.plist"]),
            ("windows", ["fluxus.exe"]),
        ):
            with self.subTest(platform=platform):
                self.zip(names)
                validate_archive(platform, self.archive)
        self.tar()
        validate_archive("linux", self.archive)

    def test_macos_resource_sidecar_is_a_second_root(self):
        self.zip(["fluxus.app/Contents/MacOS/fluxus", "__MACOSX/fluxus.app/._Contents"])
        with self.assertRaisesRegex(ValueError, "only the.*root"):
            validate_archive("darwin", self.archive)

    def test_macos_requires_the_native_executable(self):
        self.zip(["fluxus.app/Contents/Info.plist"])
        with self.assertRaisesRegex(ValueError, "missing"):
            validate_archive("darwin", self.archive)
        self.zip(["fluxus.app", "fluxus.app/Contents/MacOS/fluxus"])
        with self.assertRaisesRegex(ValueError, "directory"):
            validate_archive("darwin", self.archive)

    def test_windows_requires_a_single_root_executable(self):
        for names in (["bin/fluxus.exe"], ["fluxus.exe", "README.txt"], ["fluxus.exe/child"]):
            with self.subTest(names=names):
                self.zip(names)
                with self.assertRaises(ValueError):
                    validate_archive("windows", self.archive)

    def test_unsafe_zip_paths_and_links_are_rejected(self):
        executable = "fluxus.app/Contents/MacOS/fluxus"
        for name in ("fluxus.app/../outside", "/fluxus.app/outside", "fluxus.app\\outside"):
            with self.subTest(name=name):
                self.zip([executable, name])
                with self.assertRaises(ValueError):
                    validate_archive("darwin", self.archive)
        self.zip([executable], symlink=executable)
        with self.assertRaisesRegex(ValueError, "links"):
            validate_archive("darwin", self.archive)

    def test_linux_rejects_wrong_paths_and_links(self):
        for name, kind in (("bin/fluxus", tarfile.REGTYPE), ("../fluxus", tarfile.REGTYPE),
                           ("fluxus", tarfile.SYMTYPE), ("fluxus", tarfile.LNKTYPE)):
            with self.subTest(name=name, kind=kind):
                self.tar(name, kind)
                with self.assertRaises(ValueError):
                    validate_archive("linux", self.archive)


if __name__ == "__main__":
    unittest.main()
