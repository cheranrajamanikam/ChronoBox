import { describe, expect, it } from "vitest";
import { OFFLINE_BUNDLES, getOfflineBundleDetail } from "../offline/catalog";
import { generateOfflinePostmortem, runOfflineFork, runOfflineReplay } from "../offline/engine";

describe("ChronoBox offline replay & fork engine", () => {
  it("contains all 10 verified crash bundles", () => {
    expect(OFFLINE_BUNDLES).toHaveLength(10);
    for (const b of OFFLINE_BUNDLES) {
      const detail = getOfflineBundleDetail(b.id);
      expect(detail).toBeDefined();
      expect(detail!.verify.valid).toBe(true);
      expect(detail!.steps.length).toBe(b.step_count);
    }
  });

  it("replays oom-kill-pandas-etl deterministically at $0 cost", () => {
    const res = runOfflineReplay("oom-kill-pandas-etl", "instant");
    expect(res.success).toBe(true);
    expect(res.merkle_verified).toBe(true);
    expect(res.replay_cost_usd).toBe(0);
    expect(res.cost_saved_usd).toBeGreaterThan(0);
    expect(res.steps_replayed).toBe(42);
  });

  it("forks from Step 34 and resolves OOM crash with new Merkle head", () => {
    const detail = getOfflineBundleDetail("oom-kill-pandas-etl")!;
    const forkRes = runOfflineFork({
      bundle_id: "oom-kill-pandas-etl",
      fork_step: 34,
      patches: [{ type: "prompt", message_append: "Use chunksize=50000" }],
    });
    expect(forkRes.outcome).toBe("resolved");
    expect(forkRes.forked_head_hash).not.toBe(forkRes.original_head_hash);
    expect(forkRes.forked_steps[41].oom_killed).toBe(false);
    expect(forkRes.forked_steps[41].exit_code).toBe(0);
    expect(forkRes.cost_delta.replay_cost_usd).toBe(0);

    const md = generateOfflinePostmortem(detail, forkRes);
    expect(md).toContain("SHA-256 VERIFIED");
    expect(md).toContain("Verified Time-Travel Fork Fix");
  });
});
