#!/usr/bin/env python3
"""Verify the Harness Open Source HTTP contract against a running server.

The contract lives in pkg/auth/osscontract.json and is the same document the CLI
codes against. This script makes it executable: every declared operation is
performed against a live server and any divergence fails the build with the
measured status code next to the expected one.

Why this shape:
  - No third-party dependencies (the CI image already has python3), so the
    verifier cannot rot from a pinned library.
  - Failures name the operation, the expected status set and the actual status,
    because "contract broke" is not actionable and "GET /spaces/{ref}/repos
    expected 200 got 404" is.
  - The written report is an artifact: a divergence is diagnosable 30 days
    later without re-running anything.
"""

from __future__ import annotations

import json
import os
import sys
import urllib.error
import urllib.request

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CONTRACT = os.path.join(ROOT, "pkg", "auth", "osscontract.json")
BASE = os.environ.get("OSS_URL", "http://localhost:3000")
TOKEN = os.environ.get("PAT", "")
REPORT = os.path.join(os.getcwd(), "oss-contract-report.txt")

lines: list[str] = []
failures: list[str] = []


def log(msg: str) -> None:
    print(msg)
    lines.append(msg)


def call(method: str, path: str, body: dict | None = None) -> tuple[int, str]:
    url = BASE + path
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(url, data=data, method=method)
    if TOKEN:
        req.add_header("Authorization", "Bearer " + TOKEN)
    if data is not None:
        req.add_header("Content-Type", "application/json")
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            return resp.status, resp.read(4096).decode("utf-8", "replace")
    except urllib.error.HTTPError as e:
        return e.code, e.read(4096).decode("utf-8", "replace")
    except Exception as e:  # network failure is a contract failure too
        return 0, str(e)


def expect(step: str, method: str, path: str, want: list[int], body: dict | None = None) -> str:
    status, resp = call(method, path, body)
    ok = status in want
    mark = "OK  " if ok else "FAIL"
    log(f"[{mark}] {step}: {method} {path} -> {status} (esperado {want})")
    if not ok:
        failures.append(f"{step}: {method} {path} -> {status}, esperado {want}. Corpo: {resp[:300]}")
        log(f"        corpo: {resp[:300]}")
    return resp


def main() -> int:
    with open(CONTRACT, encoding="utf-8") as fh:
        c = json.load(fh)

    log("== Contrato do Harness Open Source ==")
    log(f"servidor : {BASE}")
    log(f"imagem   : {c['server']['image']}")
    log("")

    # --- auth/space: bootstrap a principal that owns nothing -----------------
    expect("memberships inicial (usuário novo não tem espaço)",
           "GET", c["space"]["list_memberships"]["path"], [200])
    expect("criar espaço default",
           "POST", c["space"]["create"]["path"], [200, 201, 409],
           c["space"]["create"].get("body") and {"identifier": "default", "description": "contract"})
    expect("espaço default existe", "GET", "/api/v1/spaces/default", [200])
    expect("memberships reflete o espaço",
           "GET", c["space"]["list_memberships"]["path"], [200])

    # --- repos ---------------------------------------------------------------
    expect("listar repositórios do espaço", "GET", "/api/v1/spaces/default/repos", [200])
    expect("criar repositório", "POST", c["repo"]["create"]["path"], [200, 201, 409],
           {"parent_ref": "default", "identifier": "contract-repo", "description": "contract"})
    expect("listar repositórios (com o novo)", "GET", "/api/v1/spaces/default/repos", [200])

    # The single most expensive mistake in this repository's history: the repo id
    # is ONE percent-encoded segment. The two-segment form is a router 404.
    expect("encontrar repositório por {space}%2F{repo}",
           "GET", "/api/v1/repos/default%2Fcontract-repo", [200])
    two_segment_status, _ = call("GET", "/api/v1/repos/default/contract-repo")
    log(f"[INFO] forma de dois segmentos /repos/default/contract-repo -> {two_segment_status} "
        f"(esperado 404: é o router, não o objeto)")
    if two_segment_status != 404:
        failures.append(
            "o servidor passou a aceitar /repos/{space}/{repo} (dois segmentos); "
            "o adapter em pkg/auth/ossadapter.go pode ser simplificado")
    expect("listar branches", "GET", "/api/v1/repos/default%2Fcontract-repo/branches", [200])

    # --- negative: the Cloud surface must not exist --------------------------
    #
    # A status code cannot answer this. Measured: the OSS frontend answers 200
    # with HTML for *every* unknown path, so /gateway/... returning 200 means
    # "SPA", not "Cloud API". The only trustworthy signal is the content type:
    # a JSON API answers application/json, the SPA answers text/html.
    #
    # This distinction is the single most expensive one in this repository: a
    # 200 from this server has never meant anything.
    for prefix in ("/gateway/code/api/v1/repos", "/ng/api/projects"):
        st, body = call("GET", prefix)
        is_html = body.lstrip().lower().startswith("<!doctype") or "<html" in body[:200].lower()
        log(f"[INFO] superfície Cloud {prefix} -> {st}, html={is_html}")
        if st == 200 and not is_html:
            failures.append(
                f"{prefix} respondeu 200 com JSON: o OSS passou a servir a API do Cloud, "
                f"o adapter em pkg/auth/ossadapter.go pode deixar de fazer sentido")
        if not is_html:
            log(f"        (não é a SPA — corpo: {body[:160]})")

    with open(REPORT, "w", encoding="utf-8") as fh:
        fh.write("\n".join(lines) + "\n")
        if failures:
            fh.write("\n== DIVERGÊNCIAS ==\n")
            fh.write("\n".join(failures) + "\n")

    if failures:
        print("\n::error::contrato divergiu do documento pkg/auth/osscontract.json")
        for f in failures:
            print(f"::error::{f}")
        return 1

    log("")
    log(f"CONTRATO OK — {len(lines)} verificações")
    return 0


if __name__ == "__main__":
    sys.exit(main())
