"""Integration test — calls the real Anthropic API.

Auto-skipped when ANTHROPIC_API_KEY is not set in the environment.
Excluded from CI: run with ``pytest -m integration`` or by setting the key.
"""

import base64
import io
import os
import struct

import anthropic
import pytest

from transcriber.prompt import SYSTEM_PROMPT, build_user_message
from transcriber.tool import REPORT_TRANSCRIPTION_TOOL, parse_tool_response

pytestmark = pytest.mark.skipif(
    not os.environ.get("ANTHROPIC_API_KEY"),
    reason="ANTHROPIC_API_KEY not set",
)


def _minimal_jpeg_bytes() -> bytes:
    """Return a minimal valid 1x1 white JPEG as raw bytes."""
    # Smallest valid JPEG with a single white pixel.
    # Constructed from raw bytes to avoid any image library dependency.
    return (
        b"\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00"
        b"\xff\xdb\x00C\x00\x08\x06\x06\x07\x06\x05\x08\x07\x07\x07\t\t"
        b"\x08\n\x0c\x14\r\x0c\x0b\x0b\x0c\x19\x12\x13\x0f\x14\x1d\x1a"
        b"\x1f\x1e\x1d\x1a\x1c\x1c $.' \",#\x1c\x1c(7),01444\x1f'9=82<.342\x1e"
        b"\x1e\xff\xc0\x00\x0b\x08\x00\x01\x00\x01\x01\x01\x11\x00"
        b"\xff\xc4\x00\x1f\x00\x00\x01\x05\x01\x01\x01\x01\x01\x01\x00"
        b"\x00\x00\x00\x00\x00\x00\x00\x01\x02\x03\x04\x05\x06\x07\x08\t\n\x0b"
        b"\xff\xc4\x00\xb5\x10\x00\x02\x01\x03\x03\x02\x04\x03\x05\x05"
        b"\x04\x04\x00\x00\x01}\x01\x02\x03\x00\x04\x11\x05\x12!1A\x06\x13Qa"
        b"\x07\"q\x142\x81\x91\xa1\x08#B\xb1\xc1\x15R\xd1\xf0$3br"
        b"\x82\t\n\x16\x17\x18\x19\x1a%&'()*456789:CDEFGHIJSTUVWXYZ"
        b"cdefghijstuvwxyz\x83\x84\x85\x86\x87\x88\x89\x8a\x92\x93\x94"
        b"\x95\x96\x97\x98\x99\x9a\xa2\xa3\xa4\xa5\xa6\xa7\xa8\xa9\xaa"
        b"\xb2\xb3\xb4\xb5\xb6\xb7\xb8\xb9\xba\xc2\xc3\xc4\xc5\xc6\xc7"
        b"\xc8\xc9\xca\xd2\xd3\xd4\xd5\xd6\xd7\xd8\xd9\xda\xe1\xe2\xe3"
        b"\xe4\xe5\xe6\xe7\xe8\xe9\xea\xf1\xf2\xf3\xf4\xf5\xf6\xf7\xf8"
        b"\xf9\xfa\xff\xda\x00\x08\x01\x01\x00\x00?\x00\xfb\xd4P\x00\x00"
        b"\x00\x1f\xff\xd9"
    )


class TestIntegration:
    def test_tool_use_block_returned_for_minimal_image(self):
        """The Anthropic API returns a tool_use block with required fields."""
        client = anthropic.Anthropic()

        jpeg_bytes = _minimal_jpeg_bytes()
        b64_data = base64.b64encode(jpeg_bytes).decode("utf-8")
        user_msg = build_user_message("$x^2$", extract_steps=False)

        response = client.messages.create(
            model="claude-sonnet-4-6",
            max_tokens=512,
            system=[
                {
                    "type": "text",
                    "text": SYSTEM_PROMPT,
                    "cache_control": {"type": "ephemeral"},
                }
            ],
            messages=[
                {
                    "role": "user",
                    "content": [
                        {"type": "text", "text": user_msg},
                        {
                            "type": "image",
                            "source": {
                                "type": "base64",
                                "media_type": "image/jpeg",
                                "data": b64_data,
                            },
                        },
                    ],
                }
            ],
            tools=[REPORT_TRANSCRIPTION_TOOL],
            tool_choice={"type": "tool", "name": "report_transcription"},
        )

        # Assert tool_use block is present
        tool_input = parse_tool_response(response)
        assert "final_answer_latex" in tool_input
        assert "confidence" in tool_input
        assert "steps" in tool_input
        assert isinstance(tool_input["final_answer_latex"], str)
        assert isinstance(tool_input["confidence"], float)
        assert isinstance(tool_input["steps"], list)

        # Assert usage fields are present
        assert hasattr(response.usage, "input_tokens")
        assert hasattr(response.usage, "output_tokens")
        assert response.usage.input_tokens > 0
        assert response.usage.output_tokens > 0
