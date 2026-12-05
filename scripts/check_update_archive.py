"""Check release layouts accepted by Wails' single-root native updater."""

import argparse
import stat
import tarfile
import zipfile


def validate_archive(platform, archive):
    expected = {"darwin": "fluxus.app", "windows": "fluxus.exe", "linux": "fluxus"}
    root = expected[platform]
    executable = "fluxus.app/Contents/MacOS/fluxus" if platform == "darwin" else root
    entries = []
    if platform == "linux":
        with tarfile.open(archive, "r:gz") as source:
            entries = [(item.name, item.isdir(), item.isfile(), item.size)
                       for item in source.getmembers()]
    else:
        with zipfile.ZipFile(archive) as source:
            for item in source.infolist():
                kind = stat.S_IFMT(item.external_attr >> 16)
                regular = not item.is_dir() and kind in (0, stat.S_IFREG)
                directory = item.is_dir() and kind in (0, stat.S_IFDIR)
                entries.append((item.filename, directory, regular, item.file_size))

    seen = set()
    executable_found = False
    for name, directory, regular, size in entries:
        path = name.rstrip("/")
        parts = path.split("/")
        if (not path or "\\" in name or any(part in ("", ".", "..") for part in parts)
                or any(":" in part for part in parts)):
            raise ValueError(f"unsafe archive path: {name!r}")
        if parts[0] != root:
            raise ValueError(f"archive must contain only the {root!r} root, found {name!r}")
        if path in seen:
            raise ValueError(f"duplicate archive entry: {name!r}")
        seen.add(path)
        if not directory and not regular:
            raise ValueError(f"links and special files are unsupported: {name!r}")
        if platform == "darwin" and path == root and not directory:
            raise ValueError("the macOS app root must be a directory")
        if platform != "darwin" and (path != root or not regular):
            raise ValueError(f"archive must contain only the {root!r} executable")
        if path == executable and regular and size > 0:
            executable_found = True
    if not executable_found:
        raise ValueError(f"archive is missing a nonempty {executable!r} executable")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("platform", choices=("darwin", "windows", "linux"))
    parser.add_argument("archive")
    args = parser.parse_args()
    try:
        validate_archive(args.platform, args.archive)
    except (ValueError, OSError, zipfile.BadZipFile, tarfile.TarError) as error:
        parser.exit(1, f"Invalid update archive: {error}\n")
    print(f"Validated {args.platform} update archive: {args.archive}")
