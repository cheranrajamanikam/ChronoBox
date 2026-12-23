import { useEffect, useState } from "react";
import { motion } from "framer-motion";

export function usePrefersReducedMotion(): boolean {
  const [reduced, setReduced] = useState(false);
  useEffect(() => {
    if (typeof window === "undefined" || !window.matchMedia) return;
    const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
    setReduced(mq.matches);
    const handler = (e: MediaQueryListEvent) => setReduced(e.matches);
    mq.addEventListener("change", handler);
    return () => mq.removeEventListener("change", handler);
  }, []);
  return reduced;
}

export function CircuitPulsePath({
  d,
  delay = 0,
  duration = 2.4,
  stroke = "#FF0F5B",
}: {
  d: string;
  delay?: number;
  duration?: number;
  stroke?: string;
}) {
  const reduced = usePrefersReducedMotion();
  return (
    <g>
      <path d={d} stroke="rgba(255,255,255,0.08)" strokeWidth="1.5" fill="none" />
      <motion.path
        d={d}
        stroke={stroke}
        strokeWidth="2.2"
        strokeLinecap="round"
        fill="none"
        initial={{ pathLength: reduced ? 1 : 0.15, pathOffset: 0, opacity: reduced ? 0.65 : 0.95 }}
        animate={
          reduced
            ? { pathLength: 1, opacity: 0.65 }
            : { pathLength: [0.18, 0.3, 0.18], pathOffset: [0, 1] }
        }
        transition={
          reduced
            ? { duration: 0 }
            : { repeat: Infinity, duration, delay, ease: "linear" }
        }
        style={{ filter: "drop-shadow(0 0 6px rgba(255,15,91,0.75))" }}
      />
    </g>
  );
}

export function RollUpCounter({
  target,
  suffix = "+",
  className = "",
}: {
  target: number;
  suffix?: string;
  className?: string;
}) {
  const reduced = usePrefersReducedMotion();
  const [val, setVal] = useState(reduced ? target : 0);

  useEffect(() => {
    if (reduced) {
      setVal(target);
      return;
    }
    const start = performance.now();
    const dur = 1400;
    let raf = 0;
    const tick = (now: number) => {
      const t = Math.min(1, (now - start) / dur);
      const eased = 1 - Math.pow(1 - t, 3);
      setVal(Math.round(target * eased));
      if (t < 1) raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(raf);
  }, [target, reduced]);

  return (
    <span className={className}>
      {val.toLocaleString()}
      {suffix}
    </span>
  );
}
