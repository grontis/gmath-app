"""Unit tests for transcriber.callback — retry logic and backoff."""

from unittest.mock import MagicMock, call, patch

import pytest
import requests

from transcriber.callback import post_callback

BASE_URL = "https://api.gmath.io"
SECRET = "supersecret"
TRANSCRIPTION_ID = "txn_abc123"
PAYLOAD = {"transcriptionId": TRANSCRIPTION_ID, "error": None}
EXPECTED_URL = f"{BASE_URL}/internal/transcriptions/{TRANSCRIPTION_ID}/result"


def _make_ok_response():
    resp = MagicMock()
    resp.raise_for_status.return_value = None
    return resp


def _make_error_response():
    resp = MagicMock()
    resp.raise_for_status.side_effect = requests.HTTPError("500 Server Error")
    return resp


class TestPostCallback:
    def test_first_attempt_succeeds_post_called_once(self):
        with patch("transcriber.callback.requests.post", return_value=_make_ok_response()) as mock_post:
            post_callback(TRANSCRIPTION_ID, PAYLOAD, BASE_URL, SECRET)
        assert mock_post.call_count == 1

    def test_first_fails_second_succeeds_post_called_twice(self):
        mock_post = MagicMock(side_effect=[
            requests.ConnectionError("connection refused"),
            _make_ok_response(),
        ])
        with patch("transcriber.callback.requests.post", mock_post):
            with patch("transcriber.callback.time.sleep"):
                post_callback(TRANSCRIPTION_ID, PAYLOAD, BASE_URL, SECRET)
        assert mock_post.call_count == 2

    def test_all_three_attempts_fail_raises_request_exception(self):
        mock_post = MagicMock(side_effect=requests.ConnectionError("refused"))
        with patch("transcriber.callback.requests.post", mock_post):
            with patch("transcriber.callback.time.sleep"):
                with pytest.raises(requests.RequestException):
                    post_callback(TRANSCRIPTION_ID, PAYLOAD, BASE_URL, SECRET)
        assert mock_post.call_count == 3

    def test_correct_url_construction(self):
        with patch("transcriber.callback.requests.post", return_value=_make_ok_response()) as mock_post:
            post_callback(TRANSCRIPTION_ID, PAYLOAD, BASE_URL, SECRET)
        call_kwargs = mock_post.call_args
        assert call_kwargs[0][0] == EXPECTED_URL

    def test_x_internal_secret_header_present(self):
        with patch("transcriber.callback.requests.post", return_value=_make_ok_response()) as mock_post:
            post_callback(TRANSCRIPTION_ID, PAYLOAD, BASE_URL, SECRET)
        call_kwargs = mock_post.call_args
        headers = call_kwargs[1]["headers"]
        assert headers.get("X-Internal-Secret") == SECRET

    def test_backoff_sleeps_are_1_then_2(self):
        mock_post = MagicMock(side_effect=[
            requests.ConnectionError("fail 1"),
            requests.ConnectionError("fail 2"),
            _make_ok_response(),
        ])
        with patch("transcriber.callback.requests.post", mock_post):
            with patch("transcriber.callback.time.sleep") as mock_sleep:
                post_callback(TRANSCRIPTION_ID, PAYLOAD, BASE_URL, SECRET)

        assert mock_sleep.call_count == 2
        assert mock_sleep.call_args_list[0] == call(1)
        assert mock_sleep.call_args_list[1] == call(2)

    def test_no_sleep_on_success_on_first_attempt(self):
        with patch("transcriber.callback.requests.post", return_value=_make_ok_response()):
            with patch("transcriber.callback.time.sleep") as mock_sleep:
                post_callback(TRANSCRIPTION_ID, PAYLOAD, BASE_URL, SECRET)
        mock_sleep.assert_not_called()

    def test_no_sleep_after_final_failed_attempt(self):
        """After the third attempt fails, sleep must NOT be called again."""
        mock_post = MagicMock(side_effect=requests.ConnectionError("refused"))
        sleep_calls = []
        with patch("transcriber.callback.requests.post", mock_post):
            with patch("transcriber.callback.time.sleep", side_effect=lambda s: sleep_calls.append(s)):
                with pytest.raises(requests.RequestException):
                    post_callback(TRANSCRIPTION_ID, PAYLOAD, BASE_URL, SECRET)
        # Only 2 sleeps (after attempt 0 and 1); no sleep after final attempt 2
        assert sleep_calls == [1, 2]

    def test_http_error_on_raise_for_status_is_retried(self):
        """4xx/5xx responses that raise via raise_for_status() are also retried."""
        mock_post = MagicMock(side_effect=[
            _make_error_response(),
            _make_ok_response(),
        ])
        with patch("transcriber.callback.requests.post", mock_post):
            with patch("transcriber.callback.time.sleep"):
                post_callback(TRANSCRIPTION_ID, PAYLOAD, BASE_URL, SECRET)
        assert mock_post.call_count == 2

    def test_payload_sent_as_json(self):
        with patch("transcriber.callback.requests.post", return_value=_make_ok_response()) as mock_post:
            post_callback(TRANSCRIPTION_ID, PAYLOAD, BASE_URL, SECRET)
        call_kwargs = mock_post.call_args
        assert call_kwargs[1]["json"] == PAYLOAD
