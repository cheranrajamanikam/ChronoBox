export type ReplayPace = "instant" | "realtime" | "step-gated";

export interface BundleMeta {
  id: string;
  title: string;
  description: string;
  agent_name: string;
  model: string;
  provider: string;
  failure_category: string;
  severity: "critical" | "high" | "medium" | "info" | string;
  step_count: number;
  crash_step: number;
  peak_memory_mb: number;
  memory_limit_mb: number;
  total_tokens: number;
  input_tokens: number;
  output_tokens: number;
  estimated_cost_usd: number;
  duration_ms: number;
  exit_status: string;
  genesis_hash: string;
  head_hash: string;
  recommended_fix: string;
  tags?: string[];
  created_at: string;
}

export interface Step {
  index: number;
  timestamp: string;
  operation: string;
  agent_name: string;
  model: string;
  prompt_hash: string;
  system_prompt?: string;
  input_summary: string;
  output_summary: string;
  tool_name?: string;
  tool_call_id?: string;
  tool_args_json?: string;
  tool_result_json?: string;
  exit_code: number;
  status: string;
  error_message?: string;
  input_tokens: number;
  output_tokens: number;
  duration_ms: number;
  memory_mb: number;
  cpu_percent: number;
  oom_killed: boolean;
  span_hash: string;
  fs_root: string;
  exec_hash: string;
  prev_hash: string;
  merkle_hash: string;
  trace_id: string;
  span_id: string;
  is_divergence?: boolean;
  divergence_note?: string;
  finish_reason?: string;
  cost_usd: number;
}

export interface SpanEvent {
  name: string;
  timestamp: string;
  attributes?: Record<string, unknown>;
}

export interface Span {
  trace_id: string;
  span_id: string;
  parent_span_id?: string;
  step_index: number;
  name: string;
  operation_name: string;
  kind: string;
  start_time: string;
  end_time: string;
  duration_ms: number;
  status_code: string;
  status_message?: string;
  attributes?: Record<string, unknown>;
  events?: SpanEvent[];
}

export interface ExecRecord {
  step_index: number;
  timestamp: string;
  command: string;
  args?: string[];
  cwd: string;
  stdout: string;
  stderr: string;
  exit_code: number;
  duration_ms: number;
  trace_id: string;
  span_id: string;
  traceparent?: string;
  oom_killed?: boolean;
  rss_peak_mb?: number;
}

export interface DiffLine {
  type: "context" | "add" | "del";
  old_line?: number;
  new_line?: number;
  content: string;
}

export interface DiffHunk {
  old_start: number;
  old_lines: number;
  new_start: number;
  new_lines: number;
  header: string;
  lines: DiffLine[];
}

export interface FileDiff {
  step_index: number;
  path: string;
  change_type: "added" | "modified" | "deleted";
  old_hash?: string;
  new_hash?: string;
  additions: number;
  deletions: number;
  hunks?: DiffHunk[];
  unified_text?: string;
}

export interface TelemetrySample {
  step_index: number;
  timestamp: string;
  rss_mb: number;
  cgroup_current_mb: number;
  cgroup_limit_mb: number;
  cpu_percent: number;
  oom_events: number;
  oom_kills: number;
}

export interface VerifyReport {
  bundle_id: string;
  valid: boolean;
  steps_checked: number;
  genesis_hash: string;
  head_hash: string;
  first_tampered_step: number;
  duration_ms: number;
  checked_at: string;
}

export interface ForkPatch {
  type: "prompt" | "file" | "tool_mock";
  system_prompt?: string;
  message_append?: string;
  file_path?: string;
  file_content?: string;
  tool_name?: string;
  mock_result_json?: string;
  note?: string;
}

export interface ForkRequest {
  bundle_id: string;
  fork_step: number;
  label?: string;
  patches: ForkPatch[];
}

export interface StepComparison {
  step_index: number;
  status: "identical" | "patched" | "diverged" | "resolved" | "added" | "removed";
  original_summary: string;
  forked_summary: string;
  original_exit: number;
  forked_exit: number;
  original_mem_mb: number;
  forked_mem_mb: number;
  original_tokens: number;
  forked_tokens: number;
  original_hash: string;
  forked_hash: string;
  delta_note?: string;
}

export interface CostDelta {
  original_tokens: number;
  forked_tokens: number;
  tokens_saved: number;
  original_cost_usd: number;
  forked_cost_usd: number;
  replay_cost_usd: number;
  cost_saved_usd: number;
  savings_percent: number;
}

export interface ForkResult {
  fork_id: string;
  bundle_id: string;
  label: string;
  fork_step: number;
  outcome: "resolved" | "improved" | "failed";
  outcome_note: string;
  patches: ForkPatch[];
  forked_steps: Step[];
  comparisons: StepComparison[];
  cost_delta: CostDelta;
  original_head_hash: string;
  forked_head_hash: string;
  diff_summary: string;
  created_at: string;
}

export interface ReplayResult {
  bundle_id: string;
  success: boolean;
  steps_replayed: number;
  total_steps: number;
  pace: ReplayPace;
  cost_saved_usd: number;
  replay_cost_usd: number;
  duration_ms: number;
  merkle_verified: boolean;
  completed_at: string;
}

export interface LoopReport {
  inference_calls: number;
  tool_calls: number;
  deliberation_ratio: number;
  max_consecutive_errors: number;
  loop_detected: boolean;
  wasted_calls_estimate: number;
  classification: string;
}

export interface BundleDetail {
  meta: BundleMeta;
  steps: Step[];
  spans: Span[];
  exec: ExecRecord[];
  diffs: FileDiff[];
  telemetry: TelemetrySample[];
  verify: VerifyReport;
  loop: LoopReport;
}
