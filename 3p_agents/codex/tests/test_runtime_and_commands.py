import asyncio
import json
import tomllib
from pathlib import Path

import pytest

from app.codex_runner import CodexRunner
from app.config import config


@pytest.fixture
def launch(tmp_path, monkeypatch):
    monkeypatch.setenv("CODEX_HOME", str(tmp_path / ".codex-home"))
    monkeypatch.setattr(config, "models", {})
    captured = {}

    class _Stream:
        async def read(self, _size):
            return b""

    class _Process:
        def __init__(self):
            self.pid = 321
            self.stdin = self
            self.stdout = _Stream()
            self.stderr = _Stream()

        def write(self, _data):
            return None

        async def drain(self):
            return None

        def close(self):
            return None

    async def _fake_exec(*command, **kwargs):
        captured["command"] = list(command)
        captured["cwd"] = kwargs["cwd"]
        captured["env"] = kwargs["env"]
        return _Process()

    monkeypatch.setattr(asyncio, "create_subprocess_exec", _fake_exec)

    def run(provider_base_url=None):
        runner = CodexRunner(workspace_dir=tmp_path / "workspace" / "task", provider_base_url=provider_base_url)
        asyncio.run(runner.start(
            [{"role": "system", "content": "system"}, {"role": "user", "content": "user"}],
            tmp_path / "stdout.log", tmp_path / "stderr.log"))
        return captured
    return run

def test_codex_runner_requires_provider_api_key(tmp_path, monkeypatch):
    monkeypatch.setattr(config, "models", {})
    monkeypatch.delenv("NOCA_PROVIDER_API_KEY", raising=False)
    monkeypatch.setenv("CODEX_HOME", str(tmp_path / ".codex-home"))
    runner = CodexRunner(workspace_dir=tmp_path / "workspace" / "task")

    with pytest.raises(RuntimeError, match="NOCA_PROVIDER_API_KEY"):
        asyncio.run(
            runner.start(
                [{"role": "system", "content": "system"}, {"role": "user", "content": "user"}],
                tmp_path / "stdout.log",
                tmp_path / "stderr.log",
            )
        )


@pytest.mark.parametrize('context_window', [200000, 131072])
@pytest.mark.parametrize('main_model', [False, True])
def test_codex_runner_uses_main_config_and_internal_proxy(tmp_path, monkeypatch, context_window, main_model, launch):
    import shutil
    project = tmp_path / 'project'
    shutil.copytree(config.resolved_project_codex_dir, project / '.codex')
    shutil.copytree(config.resolved_project_codex_dir.parent / 'skills', project / 'skills')
    source = project / '.codex' / 'config.toml'
    source.write_text(source.read_text().replace('model_context_window = 200000',
                                               f'model_context_window = {context_window}'))
    monkeypatch.setattr(config.codex, 'project_config_dir', str(project / '.codex'))
    monkeypatch.setenv("NOCA_PROVIDER_API_KEY", "test-key")
    monkeypatch.setenv("CODEX_HOME", str(tmp_path / ".codex-home"))

    if main_model:
        from noca_agent.config import ModelSettings
        monkeypatch.setattr(config, 'models', {'default': ModelSettings(
            model='main-config-model', base_url='https://main.example/v1',
            api_key='main-test-secret', context_window=155000, reasoning_effort='low')})
        monkeypatch.delenv('NOCA_PROVIDER_API_KEY', raising=False)

    captured = launch(provider_base_url="http://127.0.0.1:12345/v1")

    import sys
    assert captured["env"]["PATH"].split(":")[0] == str(Path(sys.executable).parent)
    assert captured["cwd"] == str(config.resolved_project_codex_dir.parent)
    assert captured["env"]["NOCA_PROVIDER_API_KEY"] == ("main-test-secret" if main_model else "test-key")
    assert "main-test-secret" not in json.dumps(captured["command"])
    assert "main-test-secret" not in json.dumps(config.codex_provider_metadata)
    assert (Path(captured["env"]["CODEX_HOME"]) / "skills/noca-runtime/SKILL.md").is_file()
    assert 'model_provider="noca_proxy"' in captured["command"]
    assert ('model="main-config-model"' if main_model else 'model="azure/openai/gpt-5.5"') in captured["command"]
    assert 'model_providers.noca_proxy.base_url="http://127.0.0.1:12345/v1"' in captured["command"]
    assert ('model_context_window=155000' in captured['command']) == main_model
    assert ('model_reasoning_effort="low"' in captured['command']) == main_model
    saved_config = Path(captured['env']['CODEX_HOME']) / 'config.toml'
    assert tomllib.loads(saved_config.read_text())['model_context_window'] == context_window
    assert tomllib.loads(saved_config.read_text())["approval_policy"] == "never"
    assert "--cd" in captured["command"]


def test_codex_runner_uses_configured_upstream_without_proxy(monkeypatch, launch):
    from noca_agent.config import ModelSettings
    monkeypatch.setattr(config, "models", {"default": ModelSettings(
        model="configured-model", base_url="https://configured.example/v1", api_key="configured-key")})
    monkeypatch.delenv("NOCA_PROVIDER_API_KEY", raising=False)
    captured = launch()
    command = captured["command"]
    assert 'model="configured-model"' in command
    assert 'model_provider="noca_proxy"' in command
    assert 'model_providers.noca_proxy.base_url="https://configured.example/v1"' in command
    assert "--dangerously-bypass-approvals-and-sandbox" not in command
    assert not any(arg.startswith("sandbox_mode=") for arg in command)
    assert captured["env"]["NOCA_PROVIDER_API_KEY"] == "configured-key"
