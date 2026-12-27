#!/usr/bin/env python3
"""KIL-DAP DA06: deterministic offline archive bundle and restore manifest.

The archive is a content-addressed tar stream, optionally split into
fixed-size volumes. Encryption is delegated to the operator's openssl binary;
the passphrase is never stored in the manifest. A real optical burn remains a
manual owner action.
"""
from __future__ import annotations

import gzip
import hashlib
import io
import json
import os
import shutil
import subprocess
import tarfile
from pathlib import Path
from typing import Any

SCHEMA = "kil-dap.offline-bundle.v0"


def _sha(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def _tar_bytes(files: dict[str, bytes]) -> bytes:
    raw = io.BytesIO()
    with gzip.GzipFile(fileobj=raw, mode="wb", filename="", mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w", format=tarfile.USTAR_FORMAT) as tar:
            for name in sorted(files):
                if name.startswith("/") or ".." in Path(name).parts:
                    raise ValueError(f"unsafe bundle path: {name}")
                data = files[name]
                info = tarfile.TarInfo(name=name)
                info.size = len(data)
                info.mtime = 0
                info.mode = 0o644
                info.uid = 0
                info.gid = 0
                info.uname = ""
                info.gname = ""
                tar.addfile(info, io.BytesIO(data))
    return raw.getvalue()


def _openssl(data: bytes, passphrase: str, decrypt: bool = False) -> bytes:
    if not shutil.which("openssl"):
        raise RuntimeError("openssl is required for encrypted bundle operation")
    cmd = ["openssl", "enc", "-aes-256-cbc", "-pbkdf2", "-salt"]
    if decrypt:
        cmd.append("-d")
    cmd += ["-pass", "env:KIL_DAP_BUNDLE_PASSPHRASE"]
    env = dict(os.environ)
    env["KIL_DAP_BUNDLE_PASSPHRASE"] = passphrase
    proc = subprocess.run(cmd, input=data, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env)
    if proc.returncode != 0:
        raise ValueError("bundle encryption/decryption failed")
    return proc.stdout


def build_bundle(
    files: dict[str, bytes],
    out_dir: Path,
    *,
    name: str = "asset-bundle",
    volume_bytes: int = 0,
    passphrase: str | None = None,
) -> dict[str, Any]:
    if not isinstance(files, dict) or not files:
        raise ValueError("files must be a non-empty mapping")
    out_dir = Path(out_dir)
    out_dir.mkdir(parents=True, exist_ok=True)
    archive = _tar_bytes(files)
    payload = _openssl(archive, passphrase) if passphrase else archive
    size = len(payload)
    volumes: list[dict[str, Any]] = []
    if volume_bytes and volume_bytes > 0:
        chunks = [payload[i:i + volume_bytes] for i in range(0, size, volume_bytes)]
    else:
        chunks = [payload]
    for index, chunk in enumerate(chunks):
        vname = f"{name}.part{index:04d}"
        (out_dir / vname).write_bytes(chunk)
        volumes.append({"name": vname, "size": len(chunk), "sha256": _sha(chunk)})
    manifest = {
        "schema": SCHEMA,
        "name": name,
        "encrypted": bool(passphrase),
        "content_sha256": _sha(payload),
        "plain_sha256": _sha(archive),
        "size": size,
        "volume_bytes": volume_bytes,
        "volumes": volumes,
        "sha256_manifest": "",
    }
    manifest["sha256_manifest"] = _sha(json.dumps(
        {k: v for k, v in manifest.items() if k != "sha256_manifest"},
        sort_keys=True, separators=(",", ":")).encode())
    (out_dir / f"{name}.manifest.json").write_text(
        json.dumps(manifest, ensure_ascii=False, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    return manifest


def restore_bundle(manifest_path: Path, out_dir: Path, *, passphrase: str | None = None) -> dict[str, bytes]:
    manifest_path = Path(manifest_path)
    out_dir = Path(out_dir)
    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    if manifest.get("schema") != SCHEMA:
        raise ValueError("unsupported bundle schema")
    unsigned = {k: v for k, v in manifest.items() if k != "sha256_manifest"}
    if _sha(json.dumps(unsigned, sort_keys=True, separators=(",", ":")).encode()) != manifest.get("sha256_manifest"):
        raise ValueError("manifest hash mismatch")
    volumes = manifest.get("volumes")
    if not isinstance(volumes, list) or not volumes:
        raise ValueError("no volumes")
    payload = bytearray()
    for item in volumes:
        path = manifest_path.parent / str(item["name"])
        data = path.read_bytes()
        if len(data) != int(item["size"]) or _sha(data) != item["sha256"]:
            raise ValueError(f"volume hash/size mismatch: {item['name']}")
        payload.extend(data)
    payload_bytes = bytes(payload)
    if _sha(payload_bytes) != manifest.get("content_sha256"):
        raise ValueError("content hash mismatch")
    if manifest.get("encrypted"):
        if not passphrase:
            raise ValueError("passphrase required")
        archive = _openssl(payload_bytes, passphrase, decrypt=True)
    else:
        archive = payload_bytes
    if _sha(archive) != manifest.get("plain_sha256"):
        raise ValueError("plain archive hash mismatch")
    out_dir.mkdir(parents=True, exist_ok=True)
    result: dict[str, bytes] = {}
    with tarfile.open(fileobj=io.BytesIO(archive), mode="r:gz") as tar:
        for member in tar.getmembers():
            if not member.isfile():
                continue
            name = member.name
            if name.startswith("/") or ".." in Path(name).parts:
                raise ValueError(f"unsafe member: {name}")
            target = out_dir / name
            target.parent.mkdir(parents=True, exist_ok=True)
            data = tar.extractfile(member).read()
            target.write_bytes(data)
            result[name] = data
    return result
