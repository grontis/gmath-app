"""S3 image fetching and validation for the transcriber-image Lambda."""

from urllib.parse import urlparse

ACCEPTED_CONTENT_TYPES = {"image/jpeg", "image/png", "image/webp"}


class PermanentImageError(Exception):
    """Raised for image conditions that must be reported as permanent failures.

    These errors are never retried by SQS — the Lambda calls back with an
    ``error`` field and consumes the message.
    """


def fetch_image(
    s3_client,
    image_url: str,
    expected_bucket: str,
    max_bytes: int,
) -> tuple[bytes, str]:
    """Fetch and validate an image from S3.

    Args:
        s3_client: A boto3 S3 client (or compatible fake).
        image_url: An ``s3://bucket/key`` URI.
        expected_bucket: The bucket name that the URI must match.
        max_bytes: Maximum allowed image size in bytes.

    Returns:
        A ``(raw_bytes, content_type)`` tuple.  The caller is responsible for
        base64-encoding ``raw_bytes`` before sending to the Anthropic API.

    Raises:
        PermanentImageError: For bucket mismatch, size exceeded, or unsupported
            content type.  These are permanent failures — do not retry.
        botocore.exceptions.ClientError: For transient S3 errors (network,
            permissions, etc.).  These propagate to the caller so SQS can retry.
    """
    parsed = urlparse(image_url)
    bucket = parsed.netloc
    key = parsed.path.lstrip("/")

    if bucket != expected_bucket:
        raise PermanentImageError("invalid image url")

    head = s3_client.head_object(Bucket=bucket, Key=key)
    if head["ContentLength"] > max_bytes:
        raise PermanentImageError("image too large")

    obj = s3_client.get_object(Bucket=bucket, Key=key)
    content_type = obj["ContentType"]

    if content_type not in ACCEPTED_CONTENT_TYPES:
        raise PermanentImageError("unsupported image format")

    raw_bytes = obj["Body"].read()
    return raw_bytes, content_type
