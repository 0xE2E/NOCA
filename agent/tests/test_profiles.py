# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

import asyncio
import os
import signal
import subprocess
import shutil
import sys
from pathlib import Path
import tempfile
import unittest
from unittest.mock import AsyncMock, patch

import httpx2
from pydantic_ai import ModelRetry

from nemocua_agent.clients import ServiceClients, ServiceError
from nemocua_agent.config import load_settings, TransferSettings
from nemocua_agent.profiles import profile_tools
from nemocua_agent.task_command import prepare_workspace
from test_config import VALID


class ProfileTests(unittest.IsolatedAsyncioTestCase):
    async def asyncSetUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.identity = Path(temp.name).resolve()
        self.root = prepare_workspace(self.identity)
        self.addCleanup(shutil.rmtree, self.root)
        config = self.root / "config.toml"
        config.write_text(VALID)
        self.settings = load_settings(config, environ={})
        self.clients = ServiceClients(
            self.settings, transport=httpx2.MockTransport(lambda r: httpx2.Response(200, json={}))
        )
        self.addAsyncCleanup(self.clients.aclose)
        self.tools = {f.__name__: f for f in profile_tools("terminal_use", self.clients, self.identity)}

    @unittest.skipUnless(sys.platform == "linux", "Linux write guard")
    async def test_local_files_are_distinct_from_target_files(self):
        file = self.tools["local_file"]
        await file("write", "nested/result.txt", "hello")
        self.assertEqual((await file("read", "nested/result.txt"))["content"], "hello")
        original_open = Path.open

        def ascii_default(path, mode="r", buffering=-1, encoding=None, errors=None, newline=None):
            return original_open(path, mode, buffering, encoding or "ascii", errors, newline)

        content = "Résumé — 日本語"
        with patch.object(Path, "open", ascii_default):
            await file("write", "nested/unicode.txt", content)
            self.assertEqual((await file("read", "nested/unicode.txt"))["content"], content)
        self.assertEqual((self.root / "nested/unicode.txt").read_bytes(), content.encode("utf-8"))
        with self.assertRaises(ModelRetry):
            await file("write", "../outside", "no")

    @unittest.skipUnless(sys.platform == "linux", "Linux write guard")
    async def test_local_command_retains_exit_code_and_output(self):
        result = await self.tools["local_command"]("echo local-result")
        self.assertEqual(result["return_code"], 0)
        self.assertIn("local-result", result["stdout"])
        self.assertEqual(result["cwd"], str(self.root))

    async def test_transfer_preserves_windows_path_and_hides_password_from_argv(self):
        self.settings.transfer = TransferSettings(
            host="target.example", username="user", password="transfer-secret"
        )
        (self.root / "input.bin").write_bytes(b"content")
        process = AsyncMock()
        process.returncode = 0
        with (
            patch(
                "nemocua_agent.profiles.shutil.which", side_effect=lambda name: "/usr/bin/" + name
            ),
            patch(
                "nemocua_agent.profiles.asyncio.create_subprocess_exec", return_value=process
            ) as spawn,
        ):
            result = await self.tools["transfer_artifact"](
                "upload", "input.bin", "C:\\data\\input.bin"
            )
        args = spawn.call_args.args
        self.assertNotIn("transfer-secret", str(args))
        self.assertEqual(spawn.call_args.kwargs["env"]["SSHPASS"], "transfer-secret")
        self.assertEqual(args[-1], "user@target.example:/C:/data/input.bin")
        self.assertIn("StrictHostKeyChecking=yes", args)
        self.assertEqual(result["status"], "completed")

    async def test_failed_transfer_is_not_reported_completed(self):
        self.settings.transfer = TransferSettings(host="target.example", username="user")
        (self.root / "input.bin").write_bytes(b"content")
        process = AsyncMock()
        process.returncode = 1
        with (
            patch("nemocua_agent.profiles.shutil.which", return_value="/usr/bin/scp"),
            patch("nemocua_agent.profiles.asyncio.create_subprocess_exec", return_value=process),
        ):
            with self.assertRaises(ServiceError) as caught:
                await self.tools["transfer_artifact"]("upload", "input.bin", "/tmp/output")
        self.assertTrue(caught.exception.uncertain)

    async def test_only_explicit_profile_tools_are_exposed(self):
        self.assertEqual(
            {f.__name__ for f in profile_tools("computer_use", self.clients, self.identity)},
            {"computer", "computer_action", "accessibility", "transfer_artifact", "wait"},
        )
        self.assertEqual(
            {f.__name__ for f in profile_tools("terminal_use", self.clients, self.identity)},
            {"terminal", "local_file", "task_command", "local_command", "transfer_artifact", "wait"},
        )
        self.assertEqual(
            {f.__name__ for f in profile_tools("browser_use", self.clients, self.identity)},
            {"browser", "wait"},
        )
        self.assertNotIn("planner", self.tools)
        self.assertNotIn("verifier", self.tools)

    async def test_both_command_names_use_the_same_write_guard(self):
        with patch("nemocua_agent.profiles.run_local_command", new_callable=AsyncMock) as run:
            for name in ("local_command", "task_command"):
                await self.tools[name]("echo hello", timeout=7)
                run.assert_awaited_with(self.identity, "echo hello", 7)
                for command, timeout in (("", 1), ("echo hello", 0), ("echo hello", 3601)):
                    with self.assertRaises(ModelRetry):
                        await self.tools[name](command, timeout)

    @unittest.skipUnless(sys.platform == "linux", "Linux write guard")
    async def test_local_timeout_kills_child_after_shell_exits(self):
        # The shell exits first, but its child keeps the output pipe open.
        pid_file = self.root / "child.pid"
        child = None
        try:
            with self.assertRaises(TimeoutError):
                await self.tools["local_command"]("sleep 30 & echo $! > child.pid", timeout=0.3)
            child = int(pid_file.read_text())
            for _ in range(50):
                state = subprocess.run(
                    ["ps", "-o", "stat=", "-p", str(child)], capture_output=True, text=True
                ).stdout.strip()
                if not state or state.startswith("Z"):
                    break
                await asyncio.sleep(0.02)
            self.assertTrue(not state or state.startswith("Z"), f"Child still running: {state}")
        finally:
            if child is None and pid_file.exists():
                child = int(pid_file.read_text())
            if child is not None:
                try:
                    os.kill(child, signal.SIGKILL)
                except ProcessLookupError:
                    pass

    async def test_transfer_settings_are_explicit_and_redacted(self):
        from nemocua_agent.config import ConfigurationError

        key = self.root / "key"
        key.write_text("fixture")
        config = self.root / "transfer.toml"
        config.write_text(
            VALID + '\n[transfer]\nhost="target.example"\nusername="user"\nidentity_file="key"\n'
        )
        settings = load_settings(
            config, environ={"NEMOCUA_AGENT_TRANSFER__PASSWORD": "secret-transfer"}
        )
        self.assertEqual(settings.transfer.identity_file, key)
        self.assertNotIn("secret-transfer", settings.model_dump_json())
        with self.assertRaises(ConfigurationError):
            load_settings(config, environ={"NEMOCUA_AGENT_TRANSFER__HOST": "-oProxyCommand=bad"})
        with self.assertRaises(ConfigurationError):
            load_settings(config, environ={"NEMOCUA_AGENT_TRANSFER__USERNAME": "user:name"})
        self.assertEqual(
            TransferSettings(host="2001:db8::1", username="valid-user.name").host,
            "2001:db8::1",
        )

    async def test_transfer_ipv6_download_and_missing_artifact(self):
        self.settings.transfer = TransferSettings(host="::1", username="user")
        process = AsyncMock()
        process.returncode = 0
        with (
            patch("nemocua_agent.profiles.shutil.which", return_value="/usr/bin/scp"),
            patch(
                "nemocua_agent.profiles.asyncio.create_subprocess_exec", return_value=process
            ) as spawn,
        ):
            with self.assertRaisesRegex(ServiceError, "missing_transfer_artifact"):
                await self.tools["transfer_artifact"]("download", "download.bin", "/tmp/result.bin")

            async def received():
                (self.root / "download.bin").write_bytes(b"downloaded content")

            process.wait.side_effect = received
            result = await self.tools["transfer_artifact"](
                "download", "download.bin", "/tmp/result.bin"
            )
        self.assertEqual(spawn.call_args.args[-2], "user@[::1]:/tmp/result.bin")
        self.assertEqual(result["status"], "completed")
        self.assertEqual((self.root / "download.bin").read_bytes(), b"downloaded content")

    async def test_transfer_timeout_and_cancellation_reap_process(self):
        self.settings.transfer = TransferSettings(host="target.example", username="user")
        (self.root / "input.bin").write_bytes(b"content")
        for failure in (TimeoutError(), asyncio.CancelledError()):
            with self.subTest(failure=type(failure).__name__):
                process = AsyncMock()
                process.returncode = None
                process.pid = 12345
                process.wait.side_effect = [failure, None]
                with (
                    patch("nemocua_agent.profiles.shutil.which", return_value="/usr/bin/scp"),
                    patch(
                        "nemocua_agent.profiles.asyncio.create_subprocess_exec",
                        return_value=process,
                    ),
                    patch("nemocua_agent.profiles.os.killpg", create=True) as kill_group,
                ):
                    expected = (
                        asyncio.CancelledError
                        if isinstance(failure, asyncio.CancelledError)
                        else ServiceError
                    )
                    with self.assertRaises(expected) as caught:
                        await self.tools["transfer_artifact"]("upload", "input.bin", "/tmp/output")
                self.assertEqual(process.wait.await_count, 2)
                if os.name != "nt":
                    kill_group.assert_called_once_with(process.pid, signal.SIGKILL)
                else:
                    process.kill.assert_called_once()
                if expected is ServiceError:
                    self.assertTrue(caught.exception.uncertain)
