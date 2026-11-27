"""Python view of the shared build target manifest."""

import json
from pathlib import Path
import platform
import sys


ROOT = Path(__file__).resolve().parents[2]
DIST_DIR = ROOT / "dist"
WHEELHOUSE_DIR = ROOT / "wheelhouse"

PLATFORM_TARGETS = {
    target["key"]: {
        **target,
        "binary_name": target["binName"],
        "dist_name": target["output"],
    }
    for target in json.loads((ROOT / "scripts/build/targets.json").read_text(encoding="utf-8"))
}


def detect_current_target():
    machine = platform.machine().lower()
    arch = {"x86_64": "x64", "amd64": "x64", "aarch64": "arm64"}.get(machine, machine)
    key = f"{sys.platform}-{arch}"
    if key not in PLATFORM_TARGETS:
        supported = ", ".join(sorted(PLATFORM_TARGETS))
        raise RuntimeError(
            f"unsupported host platform: {sys.platform}-{machine}. Supported targets: {supported}"
        )
    return key
