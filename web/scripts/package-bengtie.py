#!/usr/bin/env python3
"""Build or verify the official self-contained custom frontend ZIP."""

import argparse
from io import BytesIO
from pathlib import Path
from zipfile import ZipFile, ZipInfo


def build(source: Path) -> bytes:
    output = BytesIO()
    with ZipFile(output, "w") as bundle:
        for path in sorted(source.iterdir()):
            entry = ZipInfo(path.name, date_time=(1980, 1, 1, 0, 0, 0))
            entry.create_system = 3
            entry.external_attr = 0o100644 << 16
            content = path.read_text(encoding="utf-8").encode("utf-8")
            bundle.writestr(entry, content)
    return output.getvalue()


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="verify the checked-in ZIP without writing it")
    args = parser.parse_args()
    web = Path(__file__).resolve().parents[1]
    destination = web / "src" / "assets" / "ui-examples" / "bengtie.zip"
    result = build(web / "examples" / "bengtie")
    if args.check:
        if not destination.is_file() or destination.read_bytes() != result:
            parser.exit(1, "The bengtie ZIP is out of date. Run package-bengtie.py to regenerate it.\n")
    else:
        destination.parent.mkdir(parents=True, exist_ok=True)
        destination.write_bytes(result)


if __name__ == "__main__":
    main()
