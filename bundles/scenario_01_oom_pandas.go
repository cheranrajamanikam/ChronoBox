package bundles

import (
	"fmt"

	"github.com/cheranrajamanikam/ChronoBox/internal/otel"
)

// Scenario01OOMPandas defines the 42-step cgroup 512MB OOM-kill Pandas ETL crash.
func Scenario01OOMPandas() ScenarioSpec {
	return ScenarioSpec{
		ID:              "oom-kill-pandas-etl",
		Title:           "Pandas ETL 512MB Cgroup OOM-Kill",
		Description:     "An autonomous data-engineering agent loads a 1.8GB CSV export into memory without chunksize inside a 512MB Docker cgroup, climbing steadily until the Linux OOM killer sends SIGKILL (exit 137) at Step 42.",
		AgentName:       "etl-pipeline-agent",
		Model:           "gpt-4.1",
		Provider:        "openai",
		FailureCategory: "oom",
		Severity:        "critical",
		StepCount:       42,
		CrashStep:       42,
		DivergenceStep:  34,
		MemoryLimitMB:   512,
		PeakMemoryMB:    512.0,
		ExitStatus:      "OOMKilled (exit 137)",
		RecommendedFix:  "Patch `etl/ingest.py` to stream CSV rows with `pd.read_csv(path, chunksize=50_000)` and flush intermediate Parquet partitions per batch. Peak RSS drops from 512 MB to 214 MB.",
		Tags:            []string{"oom", "cgroup-v2", "pandas", "docker", "exit-137"},
		FilePath:        "etl/ingest.py",
		BaseFile:        "import pandas as pd\n\ndef load_events(path):\n    return pd.read_csv(path)\n",
		MutatedFile:     "import pandas as pd\n\ndef load_events(path):\n    df = pd.read_csv(path, low_memory=False)\n    return df.merge(df, on='event_id')\n",
		MutateAtStep:    34,
		CrashCommand:    "python",
		CrashArgs:       []string{"etl/ingest.py", "--input", "events_2026.csv"},
		CrashStdout:     "\x1b[33m[etl]\x1b[0m Reading 4,820,100 rows into DataFrame...\n\x1b[33m[etl]\x1b[0m RSS reached 508.4 MB / 512.0 MB limit\n",
		CrashStderr:     "\x1b[31mKilled\x1b[0m\nmemory.events: oom=1 oom_kill=1 (exit 137)\n",
		CrashExitCode:   137,
		OOMAtCrash:      true,
		ExceptionType:   "CgroupOOMKillError",
		ExceptionMsg:    "kernel OOM killer terminated pid 1942 at 512.0 MB cgroup memory.max",
		SystemPrompt:    "You are an ETL automation agent running inside a 512MB container.",
		StepSummaryFn: func(step int) (string, string, string, string, int, int, float64, float64) {
			mem := 112.0 + float64(step)*9.52
			if mem > 512.0 {
				mem = 512.0
			}
			if step == 42 {
				return otel.OpExecuteTool, "run_python", "Execute full CSV merge on events_2026.csv", "SIGKILL (exit 137): cgroup 512MB memory limit exceeded", 1420, 180, 512.0, 0.045
			}
			if step%2 == 0 {
				return otel.OpExecuteTool, "run_python", fmt.Sprintf("Transform partition batch %d", step), fmt.Sprintf("Partition %d complete (RSS %.1f MB)", step, mem), 620, 210, mem, 0.018
			}
			return otel.OpChat, "planner", fmt.Sprintf("Plan ETL stage %d", step), fmt.Sprintf("Approved batch %d execution plan", step), 980, 340, mem, 0.024
		},
	}
}
