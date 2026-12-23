import { Area, AreaChart, ReferenceLine, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import type { TelemetrySample } from "../../types/chronobox";

interface MemoryCurveChartProps {
  samples: TelemetrySample[];
  currentStep: number;
  limitMB: number;
  onSelectStep?: (step: number) => void;
}

export function MemoryCurveChart({ samples, currentStep, limitMB, onSelectStep }: MemoryCurveChartProps) {
  if (samples.length === 0) return null;

  return (
    <div className="h-28 w-full rounded-xl border border-white/[0.06] bg-[#050507] px-2 pt-2">
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart
          data={samples}
          onClick={(state) => {
            const raw = state?.activeLabel;
            if (onSelectStep && raw !== undefined && raw !== null) {
              const idx = Number(raw);
              if (!Number.isNaN(idx)) onSelectStep(idx);
            }
          }}
        >
          <defs>
            <linearGradient id="cbMemGrad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="5%" stopColor="#FF0F5B" stopOpacity={0.48} />
              <stop offset="95%" stopColor="#FF0F5B" stopOpacity={0.02} />
            </linearGradient>
          </defs>
          <XAxis dataKey="step_index" hide />
          <YAxis hide domain={[0, Math.max(limitMB * 1.05, 100)]} />
          <Tooltip
            contentStyle={{
              backgroundColor: "#0B0B10",
              borderColor: "rgba(255,15,91,0.35)",
              borderRadius: "10px",
              fontSize: "11px",
              color: "#fff",
              fontFamily: "JetBrains Mono, monospace",
            }}
            formatter={(val) => [`${val} MB`, "cgroup RSS"]}
            labelFormatter={(lbl) => `Step ${lbl}`}
          />
          {limitMB > 0 && (
            <ReferenceLine y={limitMB} stroke="rgba(255,15,91,0.55)" strokeDasharray="4 4" />
          )}
          <ReferenceLine x={currentStep} stroke="#FFFFFF" strokeOpacity={0.6} />
          <Area
            type="monotone"
            dataKey="cgroup_current_mb"
            stroke="#FF0F5B"
            strokeWidth={2}
            fill="url(#cbMemGrad)"
            isAnimationActive={false}
          />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  );
}
