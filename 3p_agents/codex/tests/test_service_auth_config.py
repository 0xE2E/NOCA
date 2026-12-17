from unittest.mock import MagicMock, patch

import pytest

from app.config import ServiceSettings
from pydantic import SecretStr
from pathlib import Path
from app.commands import _common
from app.commands._common import ToolServiceHTTPError


def test_tool_servers_auth_headers_empty_without_token():
    settings = ServiceSettings(auth_token="")

    assert settings.auth_headers == {}


def test_tool_servers_auth_headers_uses_configured_header():
    settings = ServiceSettings(auth_header="Authorization", auth_token="secret")

    assert settings.auth_headers == {"Authorization": "Bearer secret"}


def test_common_request_sends_tool_service_auth(monkeypatch):
    fake_response = MagicMock()
    fake_response.status_code = 200
    fake_response.json.return_value = {"ok": True}
    fake_response.raise_for_status.return_value = None
    monkeypatch.setattr(
        _common.config.services,
        "auth_token",
        SecretStr("secret"),
    )

    with patch("httpx.Client") as client_cls:
        client = client_cls.return_value.__enter__.return_value
        client.request.return_value = fake_response

        result = _common.request("GET", "https://127.0.0.1:8000/health")

    assert result == {"ok": True}
    assert client.request.call_args.kwargs["headers"] == {
        "Authorization": "Bearer secret"
    }


def test_common_request_preserves_structured_4xx_without_retry(monkeypatch):
    fake_response = MagicMock()
    fake_response.status_code = 409
    fake_response.json.return_value = {
        "detail": {"code": "stale_snapshot_id", "message": "expired"}
    }

    with patch("httpx.Client") as client_cls:
        client = client_cls.return_value.__enter__.return_value
        client.request.return_value = fake_response

        with pytest.raises(ToolServiceHTTPError) as exc:
            _common.request("POST", "https://127.0.0.1:8000/accessibility/snapshot")

    assert exc.value.status_code == 409
    assert exc.value.payload["detail"]["code"] == "stale_snapshot_id"
    assert client.request.call_count == 1


def test_service_defaults_and_cli_injected_transport():
    import ssl
    settings = ServiceSettings(base_host='[::1]')
    assert settings.computer_use_url == 'https://[::1]:8000'
    assert settings.browser_url == 'https://[::1]:8001'
    assert settings.terminal_use_url == 'https://[::1]:8002'
    assert settings.tls_context.verify_mode == ssl.CERT_REQUIRED
    assert settings.tls_context.check_hostname



def test_invalid_ca_fails_before_request(monkeypatch):
    monkeypatch.setattr(_common.config.services, 'ca_file', Path('/nonexistent/ca.pem'))
    with patch('httpx.Client') as client:
        with pytest.raises(FileNotFoundError):
            _common.request('GET', 'https://localhost/health')
    client.assert_not_called()


def test_mutation_network_failure_not_retried(monkeypatch):
    import httpx
    with patch('httpx.Client') as client_cls:
        client = client_cls.return_value.__enter__.return_value
        client.request.side_effect = httpx.ReadTimeout('outcome unknown')
        with pytest.raises(RuntimeError, match='outcome unknown'):
            _common.request('POST', 'https://localhost/actions', json_payload={})
        assert client.request.call_count == 1
        assert client_cls.call_args.kwargs.get('trust_env', True) is True
        assert client_cls.call_args.kwargs['verify'].check_hostname
