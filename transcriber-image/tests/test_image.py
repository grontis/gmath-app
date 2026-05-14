"""Unit tests for transcriber.image — uses a FakeS3 client, no moto."""

import io

import pytest
from botocore.exceptions import ClientError

from transcriber.image import PermanentImageError, fetch_image

EXPECTED_BUCKET = "my-test-bucket"
VALID_KEY = "uploads/test.jpg"
VALID_URL = f"s3://{EXPECTED_BUCKET}/{VALID_KEY}"
MAX_BYTES = 5 * 1024 * 1024  # 5 MB

_TINY_JPEG = b"\xff\xd8\xff\xe0" + b"\x00" * 10 + b"\xff\xd9"  # minimal JPEG-like bytes


# ---------------------------------------------------------------------------
# Fake S3 client
# ---------------------------------------------------------------------------


class FakeS3:
    """Minimal S3 client fake for image.py tests."""

    def __init__(
        self,
        content_length: int = 100,
        content_type: str = "image/jpeg",
        body: bytes = _TINY_JPEG,
        head_error: Exception | None = None,
    ):
        self._content_length = content_length
        self._content_type = content_type
        self._body = body
        self._head_error = head_error

    def head_object(self, Bucket, Key):
        if self._head_error is not None:
            raise self._head_error
        return {"ContentLength": self._content_length}

    def get_object(self, Bucket, Key):
        return {
            "ContentType": self._content_type,
            "Body": io.BytesIO(self._body),
        }


def _make_client_error(code: str = "NoSuchKey") -> ClientError:
    return ClientError(
        {"Error": {"Code": code, "Message": "test error"}},
        "HeadObject",
    )


# ---------------------------------------------------------------------------
# Tests
# ---------------------------------------------------------------------------


class TestFetchImage:
    def test_bucket_mismatch_raises_permanent_error(self):
        s3 = FakeS3()
        with pytest.raises(PermanentImageError, match="invalid image url"):
            fetch_image(s3, "s3://wrong-bucket/key.jpg", EXPECTED_BUCKET, MAX_BYTES)

    def test_size_exceeded_raises_permanent_error(self):
        s3 = FakeS3(content_length=MAX_BYTES + 1)
        with pytest.raises(PermanentImageError, match="image too large"):
            fetch_image(s3, VALID_URL, EXPECTED_BUCKET, MAX_BYTES)

    def test_size_equal_to_max_is_accepted(self):
        body = b"x" * MAX_BYTES
        s3 = FakeS3(content_length=MAX_BYTES, body=body)
        raw, ct = fetch_image(s3, VALID_URL, EXPECTED_BUCKET, MAX_BYTES)
        assert len(raw) == MAX_BYTES

    def test_unsupported_content_type_raises_permanent_error(self):
        s3 = FakeS3(content_type="image/heic")
        with pytest.raises(PermanentImageError, match="unsupported image format"):
            fetch_image(s3, VALID_URL, EXPECTED_BUCKET, MAX_BYTES)

    def test_octet_stream_raises_permanent_error(self):
        s3 = FakeS3(content_type="application/octet-stream")
        with pytest.raises(PermanentImageError, match="unsupported image format"):
            fetch_image(s3, VALID_URL, EXPECTED_BUCKET, MAX_BYTES)

    def test_happy_path_jpeg(self):
        s3 = FakeS3(body=_TINY_JPEG, content_type="image/jpeg")
        raw, ct = fetch_image(s3, VALID_URL, EXPECTED_BUCKET, MAX_BYTES)
        assert raw == _TINY_JPEG
        assert ct == "image/jpeg"

    def test_happy_path_png(self):
        png_bytes = b"\x89PNG\r\n\x1a\n" + b"\x00" * 8
        s3 = FakeS3(body=png_bytes, content_type="image/png")
        raw, ct = fetch_image(
            s3,
            f"s3://{EXPECTED_BUCKET}/photo.png",
            EXPECTED_BUCKET,
            MAX_BYTES,
        )
        assert raw == png_bytes
        assert ct == "image/png"

    def test_happy_path_webp(self):
        webp_bytes = b"RIFF" + b"\x00" * 4 + b"WEBP"
        s3 = FakeS3(body=webp_bytes, content_type="image/webp")
        raw, ct = fetch_image(
            s3,
            f"s3://{EXPECTED_BUCKET}/photo.webp",
            EXPECTED_BUCKET,
            MAX_BYTES,
        )
        assert raw == webp_bytes
        assert ct == "image/webp"

    def test_s3_client_error_on_head_object_propagates(self):
        error = _make_client_error("AccessDenied")
        s3 = FakeS3(head_error=error)
        with pytest.raises(ClientError):
            fetch_image(s3, VALID_URL, EXPECTED_BUCKET, MAX_BYTES)

    def test_url_with_nested_key_path(self):
        s3 = FakeS3()
        raw, ct = fetch_image(
            s3,
            f"s3://{EXPECTED_BUCKET}/uploads/2026/05/sub_abc123.jpg",
            EXPECTED_BUCKET,
            MAX_BYTES,
        )
        assert ct == "image/jpeg"

    def test_no_base64_encoding_in_return_value(self):
        """fetch_image must return raw bytes, not base64-encoded bytes."""
        s3 = FakeS3(body=_TINY_JPEG)
        raw, _ = fetch_image(s3, VALID_URL, EXPECTED_BUCKET, MAX_BYTES)
        # If the result were base64-encoded, it would only contain ASCII chars.
        # The _TINY_JPEG fixture contains 0xff bytes which are not valid base64 ASCII.
        assert b"\xff" in raw
