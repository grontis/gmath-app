"""HTTP callback with retry logic for the transcriber-image Lambda."""

import time

import requests


def post_callback(
    transcription_id: str,
    payload: dict,
    base_url: str,
    secret: str,
) -> None:
    """POST the transcription result to the Go API callback endpoint.

    Retries up to 3 times with exponential backoff (1 s, then 2 s).  After
    three failures the original ``requests.RequestException`` is re-raised so
    that the Lambda runtime signals SQS to redeliver the message.

    Args:
        transcription_id: The transcription ID used to construct the URL path.
        payload: The ``TranscriptionResult`` dict to send as JSON.
        base_url: Go API base URL, e.g. ``https://api.gmath.io``.
        secret: Shared secret for the ``X-Internal-Secret`` header.
    """
    url = f"{base_url}/internal/transcriptions/{transcription_id}/result"
    for attempt in range(3):
        try:
            resp = requests.post(
                url,
                json=payload,
                headers={"X-Internal-Secret": secret},
                timeout=10,
            )
            resp.raise_for_status()
            return
        except requests.RequestException:
            if attempt == 2:
                raise  # exhausted retries — re-raise to trigger SQS retry
            time.sleep(2**attempt)
