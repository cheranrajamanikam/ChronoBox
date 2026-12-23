import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

from chronobox_sdk import (
    build_sandbox_env,
    canonical_fingerprint,
    encode_baggage,
    new_trace_context,
    parse_baggage,
    parse_traceparent,
    record_subprocess,
)


class TestChronoBoxPythonSDK(unittest.TestCase):
    def test_traceparent_roundtrip_and_child(self) -> None:
        ctx = new_trace_context()
        parsed = parse_traceparent(ctx.format())
        self.assertEqual(parsed, ctx)
        child = ctx.child()
        self.assertEqual(child.trace_id, ctx.trace_id)
        self.assertNotEqual(child.span_id, ctx.span_id)

    def test_invalid_traceparent(self) -> None:
        for bad in ["", "ff-00-00-01", "00-" + "0" * 32 + "-1111111111111111-01"]:
            with self.assertRaises(ValueError):
                parse_traceparent(bad)

    def test_baggage_and_env_dedupe(self) -> None:
        bag = {"chronobox.bundle": "oom-kill-pandas-etl", "chronobox.step": "42"}
        encoded = encode_baggage(bag)
        self.assertEqual(parse_baggage(encoded + ";prop=x"), bag)

        ctx = new_trace_context()
        env = build_sandbox_env(ctx, bag, {"traceparent": "old", "PATH": "/bin"})
        self.assertEqual(env["TRACEPARENT"], ctx.format())
        self.assertNotIn("traceparent", env)
        self.assertEqual(parse_baggage(env["BAGGAGE"]), bag)

    def test_canonical_fingerprint_order_independent(self) -> None:
        a = canonical_fingerprint("openai", "/v1/chat/completions", {"b": 2, "a": 1}, "call_1")
        b = canonical_fingerprint("openai", "/v1/chat/completions", {"a": 1, "b": 2}, "call_1")
        self.assertEqual(a, b)

    def test_record_subprocess_decorator(self) -> None:
        ctx = new_trace_context()
        with tempfile.TemporaryDirectory() as tmp:
            log_path = Path(tmp) / "exec.jsonl"

            @record_subprocess(log_path, step_index=7, trace_ctx=ctx)
            def run_py(env=None):
                return subprocess.run(
                    [sys.executable, "-c", "import os; print(os.environ['TRACEPARENT'])"],
                    capture_output=True,
                    text=True,
                    env=env,
                    check=True,
                )

            res = run_py()
            self.assertEqual(res.stdout.strip(), ctx.format())
            rows = [json.loads(line) for line in log_path.read_text(encoding="utf-8").splitlines()]
            self.assertEqual(len(rows), 1)
            self.assertEqual(rows[0]["step_index"], 7)
            self.assertEqual(rows[0]["span_id"], ctx.span_id)


if __name__ == "__main__":
    unittest.main()
