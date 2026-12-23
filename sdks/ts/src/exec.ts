import { execFile } from "node:child_process";
import { appendFileSync, mkdirSync } from "node:fs";
import { dirname } from "node:path";
import { buildSandboxEnv, formatTraceParent, newTraceContext, type TraceContext } from "./index.js";

export interface ExecRecord {
  step_index: number;
  command: string;
  args: string[];
  cwd: string;
  stdout: string;
  stderr: string;
  exit_code: number;
  duration_ms: number;
  trace_id: string;
  span_id: string;
  traceparent: string;
}

export async function runWithExecLog(
  command: string,
  args: string[],
  options: {
    execLogPath: string;
    stepIndex: number;
    cwd?: string;
    traceContext?: TraceContext;
    baggage?: Record<string, string>;
  }
): Promise<ExecRecord> {
  const ctx = options.traceContext ?? newTraceContext();
  const cwd = options.cwd ?? process.cwd();
  const env = buildSandboxEnv(ctx, {
    "chronobox.step": String(options.stepIndex),
    ...(options.baggage ?? {}),
  });
  const start = Date.now();

  return new Promise<ExecRecord>((resolve) => {
    execFile(command, args, { cwd, env }, (err, stdout, stderr) => {
      const exitCode =
        err && typeof (err as NodeJS.ErrnoException & { code?: number | string }).code === "number"
          ? ((err as { code: number }).code)
          : err
            ? 1
            : 0;
      const rec: ExecRecord = {
        step_index: options.stepIndex,
        command,
        args,
        cwd,
        stdout: String(stdout ?? ""),
        stderr: String(stderr ?? ""),
        exit_code: exitCode,
        duration_ms: Date.now() - start,
        trace_id: ctx.traceId,
        span_id: ctx.spanId,
        traceparent: formatTraceParent(ctx),
      };
      mkdirSync(dirname(options.execLogPath), { recursive: true });
      appendFileSync(options.execLogPath, JSON.stringify(rec) + "\n", "utf8");
      resolve(rec);
    });
  });
}
