"""End-to-end handler tests with all external calls mocked."""

import io
import json
import os
from types import SimpleNamespace
from unittest.mock import MagicMock, patch

import pytest
from botocore.exceptions import ClientError

import handler as handler_module
from handler import handler


# ---------------------------------------------------------------------------
# Fixtures and helpers
# ---------------------------------------------------------------------------


def _sqs_event(*record_bodies: dict) -> dict:
    return {"Records": [{"body": json.dumps(b)} for b in record_bodies]}


def _minimal_request(**overrides) -> dict:
    req = {
        "transcriptionId": "txn_abc123",
        "submissionId": "sub_abc123",
        "userId": "user_xyz",
        "imageUrl": "s3://test-bucket/uploads/test.jpg",
        "problem": {
            "id": "prob_01",
            "prompt": [
                {"type": "prose", "markdown": "Find the derivative of"},
                {"type": "math", "latex": "f(x) = x^3"},
            ],
        },
        "options": {"extractSteps": False},
    }
    req.update(overrides)
    return req


def _fake_tool_use_block(latex="3x^2", confidence=0.92, steps=None):
    if steps is None:
        steps = []
    return SimpleNamespace(
        type="tool_use",
        input={"final_answer_latex": latex, "confidence": confidence, "steps": steps},
    )


def _fake_anthropic_response(latex="3x^2", confidence=0.92, steps=None):
    block = _fake_tool_use_block(latex, confidence, steps)
    usage = SimpleNamespace(
        input_tokens=100,
        output_tokens=50,
        cache_read_input_tokens=0,
        cache_creation_input_tokens=0,
    )
    return SimpleNamespace(content=[block], usage=usage)


def _make_client_error(code: str = "NoSuchKey") -> ClientError:
    return ClientError(
        {"Error": {"Code": code, "Message": "test"}},
        "HeadObject",
    )


_TINY_JPEG = b"\xff\xd8\xff\xe0" + b"\x00" * 10 + b"\xff\xd9"

_DEFAULT_ENV = {
    "CALLBACK_BASE_URL": "https://api.gmath.io",
    "INTERNAL_SECRET": "secret123",
    "S3_BUCKET": "test-bucket",
}


def _fake_s3_for_url(image_url: str, content_type: str = "image/jpeg", body: bytes = _TINY_JPEG):
    """Build a fake S3 client that serves a valid response for image_url."""
    s3 = MagicMock()
    s3.head_object.return_value = {"ContentLength": len(body)}
    s3.get_object.return_value = {
        "ContentType": content_type,
        "Body": io.BytesIO(body),
    }
    return s3


# ---------------------------------------------------------------------------
# Tests
# ---------------------------------------------------------------------------


class TestHandlerHappyPath:
    def test_happy_path_returns_none(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        fake_s3 = _fake_s3_for_url("s3://test-bucket/uploads/test.jpg")
        fake_response = _fake_anthropic_response()

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = fake_response
                with patch("handler.post_callback") as mock_cb:
                    result = handler(_sqs_event(_minimal_request()), None)

        assert result is None
        mock_cb.assert_called_once()

    def test_happy_path_callback_error_is_none(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        fake_s3 = _fake_s3_for_url("s3://test-bucket/uploads/test.jpg")
        fake_response = _fake_anthropic_response(latex="3x^2", confidence=0.95)

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = fake_response
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(_minimal_request()), None)

        payload = mock_cb.call_args[0][1]
        assert payload["error"] is None
        assert payload["finalAnswer"]["latex"] == "3x^2"
        assert payload["finalAnswer"]["confidence"] == 0.95

    def test_extract_steps_false_steps_empty_in_payload(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        req = _minimal_request()
        req["options"]["extractSteps"] = False

        fake_s3 = _fake_s3_for_url("s3://test-bucket/uploads/test.jpg")
        fake_response = _fake_anthropic_response(steps=[])

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = fake_response
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(req), None)

        payload = mock_cb.call_args[0][1]
        assert payload["steps"] == []

    def test_extract_steps_true_steps_in_payload(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        req = _minimal_request()
        req["options"]["extractSteps"] = True

        steps = ["f(x) = x^3", "f'(x) = 3x^2"]
        fake_s3 = _fake_s3_for_url("s3://test-bucket/uploads/test.jpg")
        fake_response = _fake_anthropic_response(steps=steps)

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = fake_response
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(req), None)

        payload = mock_cb.call_args[0][1]
        assert payload["steps"] == [{"latex": s} for s in steps]


class TestHandlerPermanentErrors:
    def test_bucket_mismatch_callback_with_error_no_anthropic_call(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        req = _minimal_request(imageUrl="s3://wrong-bucket/key.jpg")
        fake_s3 = MagicMock()
        fake_s3.head_object.return_value = {"ContentLength": 100}

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(req), None)

        payload = mock_cb.call_args[0][1]
        assert payload["error"] == "invalid image url"
        mock_client.messages.create.assert_not_called()

    def test_image_too_large_callback_with_error(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        req = _minimal_request()
        fake_s3 = MagicMock()
        # ContentLength bigger than default MAX_IMAGE_BYTES (3932160)
        fake_s3.head_object.return_value = {"ContentLength": 99_999_999}

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(req), None)

        payload = mock_cb.call_args[0][1]
        assert payload["error"] == "image too large"
        mock_client.messages.create.assert_not_called()

    def test_unsupported_content_type_callback_with_error(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        req = _minimal_request()
        fake_s3 = MagicMock()
        fake_s3.head_object.return_value = {"ContentLength": 100}
        fake_s3.get_object.return_value = {
            "ContentType": "image/heic",
            "Body": io.BytesIO(b"heic data"),
        }

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(req), None)

        payload = mock_cb.call_args[0][1]
        assert payload["error"] == "unsupported image format"
        mock_client.messages.create.assert_not_called()

    def test_no_tool_use_block_callback_with_transcription_failed_error(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        fake_s3 = _fake_s3_for_url("s3://test-bucket/uploads/test.jpg")
        # Response with no tool_use block
        no_tool_response = SimpleNamespace(
            content=[SimpleNamespace(type="text", text="I can't help with that.")],
            usage=SimpleNamespace(
                input_tokens=10,
                output_tokens=5,
                cache_read_input_tokens=0,
                cache_creation_input_tokens=0,
            ),
        )

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = no_tool_response
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(_minimal_request()), None)

        payload = mock_cb.call_args[0][1]
        assert payload["error"].startswith("transcription failed:")


class TestHandlerTransientErrors:
    def test_s3_client_error_on_head_object_raises_not_callback(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        fake_s3 = MagicMock()
        fake_s3.head_object.side_effect = _make_client_error("AccessDenied")

        with patch.object(handler_module, "_s3", fake_s3):
            with patch("handler.post_callback") as mock_cb:
                with pytest.raises(ClientError):
                    handler(_sqs_event(_minimal_request()), None)

        mock_cb.assert_not_called()

    def test_anthropic_api_error_raises_not_callback(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        import anthropic as anthropic_lib

        fake_s3 = _fake_s3_for_url("s3://test-bucket/uploads/test.jpg")

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.side_effect = anthropic_lib.APIConnectionError(
                    request=MagicMock()
                )
                with patch("handler.post_callback") as mock_cb:
                    with pytest.raises(anthropic_lib.APIConnectionError):
                        handler(_sqs_event(_minimal_request()), None)

        mock_cb.assert_not_called()


class TestHandlerBatchProcessing:
    def test_multiple_records_each_processed_independently(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        req1 = _minimal_request()
        req1["transcriptionId"] = "txn_001"
        req2 = _minimal_request()
        req2["transcriptionId"] = "txn_002"

        fake_s3 = MagicMock()
        fake_s3.head_object.return_value = {"ContentLength": len(_TINY_JPEG)}
        fake_s3.get_object.return_value = {
            "ContentType": "image/jpeg",
            "Body": io.BytesIO(_TINY_JPEG),
        }

        fake_response = _fake_anthropic_response()

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = fake_response
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(req1, req2), None)

        assert mock_cb.call_count == 2
        ids = {c[0][0] for c in mock_cb.call_args_list}
        assert "txn_001" in ids
        assert "txn_002" in ids

    def test_permanent_error_on_first_record_does_not_block_second(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        req1 = _minimal_request(imageUrl="s3://wrong-bucket/k.jpg")
        req1["transcriptionId"] = "txn_bad"
        req2 = _minimal_request()
        req2["transcriptionId"] = "txn_good"

        fake_s3 = MagicMock()
        fake_s3.head_object.return_value = {"ContentLength": 100}
        fake_s3.get_object.return_value = {
            "ContentType": "image/jpeg",
            "Body": io.BytesIO(_TINY_JPEG),
        }

        fake_response = _fake_anthropic_response()

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = fake_response
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(req1, req2), None)

        assert mock_cb.call_count == 2
        payloads = {c[0][0]: c[0][1] for c in mock_cb.call_args_list}
        assert payloads["txn_bad"]["error"] == "invalid image url"
        assert payloads["txn_good"]["error"] is None


class TestHandlerEnvVars:
    def test_transcriber_model_env_var_respected(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)
        monkeypatch.setenv("TRANSCRIBER_MODEL", "claude-opus-99")

        fake_s3 = _fake_s3_for_url("s3://test-bucket/uploads/test.jpg")
        fake_response = _fake_anthropic_response()

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = fake_response
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(_minimal_request()), None)

        payload = mock_cb.call_args[0][1]
        assert payload["diagnostics"]["model"] == "claude-opus-99"
        # Verify it was passed to Anthropic
        create_kwargs = mock_client.messages.create.call_args[1]
        assert create_kwargs["model"] == "claude-opus-99"

    def test_default_model_when_env_var_absent(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)
        monkeypatch.delenv("TRANSCRIBER_MODEL", raising=False)

        fake_s3 = _fake_s3_for_url("s3://test-bucket/uploads/test.jpg")
        fake_response = _fake_anthropic_response()

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = fake_response
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(_minimal_request()), None)

        payload = mock_cb.call_args[0][1]
        assert payload["diagnostics"]["model"] == "claude-sonnet-4-6"

    def test_max_image_bytes_env_var_respected(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)
        monkeypatch.setenv("MAX_IMAGE_BYTES", "50")  # very small limit

        req = _minimal_request()
        fake_s3 = MagicMock()
        fake_s3.head_object.return_value = {"ContentLength": 100}  # > 50 bytes

        with patch.object(handler_module, "_s3", fake_s3):
            with patch("handler.post_callback") as mock_cb:
                handler(_sqs_event(req), None)

        payload = mock_cb.call_args[0][1]
        assert payload["error"] == "image too large"

    def test_options_missing_defaults_to_no_extract_steps(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        req = _minimal_request()
        del req["options"]  # omit options entirely

        fake_s3 = _fake_s3_for_url("s3://test-bucket/uploads/test.jpg")
        fake_response = _fake_anthropic_response(steps=[])

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = fake_response
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(req), None)

        # Should not crash; steps empty
        payload = mock_cb.call_args[0][1]
        assert payload["error"] is None

    def test_payload_shape_matches_spec(self, monkeypatch):
        for k, v in _DEFAULT_ENV.items():
            monkeypatch.setenv(k, v)

        fake_s3 = _fake_s3_for_url("s3://test-bucket/uploads/test.jpg")
        fake_response = _fake_anthropic_response(latex="3x^2 + 2", confidence=0.88, steps=["x^3"])

        req = _minimal_request()
        req["options"]["extractSteps"] = True

        with patch.object(handler_module, "_s3", fake_s3):
            with patch.object(handler_module, "_anthropic") as mock_client:
                mock_client.messages.create.return_value = fake_response
                with patch("handler.post_callback") as mock_cb:
                    handler(_sqs_event(req), None)

        payload = mock_cb.call_args[0][1]
        # Verify all required fields from the spec TranscriptionResult shape
        assert "transcriptionId" in payload
        assert "submissionId" in payload
        assert "userId" in payload
        assert "finalAnswer" in payload
        assert "latex" in payload["finalAnswer"]
        assert "confidence" in payload["finalAnswer"]
        assert "steps" in payload
        assert isinstance(payload["steps"], list)
        assert "diagnostics" in payload
        assert "model" in payload["diagnostics"]
        assert "processingMs" in payload["diagnostics"]
        assert "costUsd" in payload["diagnostics"]
        assert "error" in payload
        assert payload["transcriptionId"] == "txn_abc123"
        assert payload["submissionId"] == "sub_abc123"
        assert payload["userId"] == "user_xyz"
