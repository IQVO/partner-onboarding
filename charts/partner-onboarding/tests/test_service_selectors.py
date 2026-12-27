#!/usr/bin/env python3
"""Assert every Service of this chart selects exactly one Deployment.

`app.kubernetes.io/name` + `instance` are identical on every pod a release
creates, so a Service selecting on those two alone selects all of them the day a
second component is added. Every Deployment and Service also pins
`app.kubernetes.io/component`.

Run: python3 charts/partner-onboarding/tests/test_service_selectors.py
Needs: helm, PyYAML.
"""

from __future__ import annotations

import subprocess
import sys
from pathlib import Path

CHART = Path(__file__).resolve().parents[1]
COMPONENT = "app.kubernetes.io/component"


def render() -> list[dict]:
    out = subprocess.run(
        ["helm", "template", "partner-onboarding", str(CHART), "-f", str(CHART / "ci" / "all-components-values.yaml")],
        capture_output=True, text=True, check=True,
    ).stdout
    try:
        import yaml  # type: ignore
    except ModuleNotFoundError:  # pragma: no cover - environment guard
        print("FAIL: PyYAML not available; a selector test must not pass vacuously", file=sys.stderr)
        raise SystemExit(1)
    return [d for d in yaml.safe_load_all(out) if d]


def main() -> int:
    docs = render()
    deployments = [d for d in docs if d.get("kind") == "Deployment"]
    services = [d for d in docs if d.get("kind") == "Service"]
    failures: list[str] = []
    if not deployments or not services:
        failures.append("the render has no Deployment or no Service")
    for d in deployments:
        selector = d["spec"]["selector"]["matchLabels"]
        labels = d["spec"]["template"]["metadata"]["labels"]
        if COMPONENT not in selector:
            failures.append(f"Deployment {d['metadata']['name']} does not select on {COMPONENT}")
        if not selector.items() <= labels.items():
            failures.append(f"Deployment {d['metadata']['name']} does not label its pods with its selector")
    for s in services:
        selector = s["spec"]["selector"]
        matched = [d["metadata"]["name"] for d in deployments
                   if selector.items() <= d["spec"]["template"]["metadata"]["labels"].items()]
        if COMPONENT not in selector or len(matched) != 1:
            failures.append(f"Service {s['metadata']['name']} selects {matched} with {selector}")
    if failures:
        print("FAIL: partner-onboarding chart Service selectors")
        for f in failures:
            print(f"  - {f}")
        return 1
    print(f"PASS: {len(services)} Service(s), each selecting exactly one Deployment")
    return 0


if __name__ == "__main__":
    sys.exit(main())
