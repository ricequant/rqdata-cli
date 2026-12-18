#!/usr/bin/env python3
"""Compare CLI and rqdatac row counts for the cases in cases.json."""

import argparse
import ast
import json
import os
import subprocess
import sys
from pathlib import Path

CASES = Path(__file__).with_name("cases.json")
ROOT = CASES.resolve().parents[2]
CLI = ROOT / ("rqdata.exe" if os.name == "nt" else "rqdata")


def init_rqdatac():
    import rqdatac

    if os.getenv("RQDATAC_CONF") or os.getenv("RQDATAC2_CONF"):
        rqdatac.init()
    else:
        username = os.getenv("RQDATA_USERNAME")
        password = os.getenv("RQDATA_PASSWORD")
        if not username or not password:
            path = Path.home() / ".rqdata" / "credentials"
            creds = json.loads(path.read_text(encoding="utf-8"))
            username, password = creds["username"], creds["password"]
        rqdatac.init(username, password)
    return rqdatac


def cli_rows(case):
    args = [str(CLI), *case["cmd"].split(), "--payload", json.dumps(case["payload"]), "--format", "json"]
    result = subprocess.run(args, cwd=ROOT, capture_output=True, text=True, timeout=60)
    if result.returncode:
        raise RuntimeError(result.stderr.strip() or f"CLI 退出码 {result.returncode}")
    rows = json.loads(result.stdout)
    if not isinstance(rows, list):
        raise ValueError("CLI 未返回 JSON 数组")
    return len(rows)


def python_rows(rqdatac, expression):
    # Cases contain a single rqdatac call with literal arguments.
    call = ast.parse(expression, mode="eval").body
    if not isinstance(call, ast.Call):
        raise ValueError("需要 rqdatac 函数调用")
    path = []
    node = call.func
    while isinstance(node, ast.Attribute) and not node.attr.startswith("_"):
        path.append(node.attr)
        node = node.value
    if not path or not isinstance(node, ast.Name) or node.id != "rqdatac":
        raise ValueError("仅支持 rqdatac 公共方法")
    method = rqdatac
    for name in reversed(path):
        method = getattr(method, name)
    args = [ast.literal_eval(arg) for arg in call.args]
    kwargs = {kw.arg: ast.literal_eval(kw.value) for kw in call.keywords}
    result = method(*args, **kwargs)
    if result is None:
        return 0
    if isinstance(result, (list, tuple)) or hasattr(result, "shape") and result.shape:
        return len(result)
    return 1


def check_case(rqdatac, case):
    actual = cli_rows(case)
    minimum = case["validate"]["min_rows"]
    if actual < minimum:
        raise ValueError(f"CLI 返回 {actual} 行，至少需要 {minimum} 行")
    expected = python_rows(rqdatac, case["python"])
    if actual != expected:
        raise ValueError(f"行数不匹配，CLI={actual}, Python={expected}")


def main():
    suites = json.loads(CASES.read_text(encoding="utf-8"))["suites"]
    parser = argparse.ArgumentParser(description="对比 RQData CLI 和 rqdatac 返回的行数")
    parser.add_argument("--suite", choices=sorted(suites))
    parser.add_argument("--priority", choices=["P0", "P1", "P2"])
    args = parser.parse_args()
    cases = [
        case for suite, group in suites.items()
        if not args.suite or args.suite == suite
        for case in group if not args.priority or args.priority == case["priority"]
    ]
    if not cases:
        parser.error("没有匹配的测试用例")
    if not CLI.is_file():
        parser.error("请先运行 ./build.sh 构建 rqdata")
    try:
        rqdatac = init_rqdatac()
    except Exception as exc:
        parser.error(f"rqdatac 初始化失败，请检查安装和凭证配置 ({type(exc).__name__})")

    failed = 0
    for case in cases:
        label = f"{case['id']} {case['name']}"
        try:
            check_case(rqdatac, case)
        except Exception as exc:
            failed += 1
            print(f"失败 {label} — {exc}")
        else:
            print(f"通过 {label}")
    print(f"总计 {len(cases)} | 通过 {len(cases) - failed} | 失败 {failed}")
    return int(failed > 0)


if __name__ == "__main__":
    sys.exit(main())
