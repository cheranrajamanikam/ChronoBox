import React, { useRef, useState } from "react";
import { motion } from "framer-motion";

interface TiltGlassCardProps {
  children: React.ReactNode;
  className?: string;
  crimson?: boolean;
  maxTilt?: number;
  onClick?: () => void;
}

export function TiltGlassCard({
  children,
  className = "",
  crimson = false,
  maxTilt = 8,
  onClick,
}: TiltGlassCardProps) {
  const ref = useRef<HTMLDivElement>(null);
  const [tilt, setTilt] = useState({ rx: 0, ry: 0, sx: 50, sy: 50 });

  const handleMove = (e: React.MouseEvent<HTMLDivElement>) => {
    const el = ref.current;
    if (!el) return;
    const rect = el.getBoundingClientRect();
    const px = (e.clientX - rect.left) / rect.width;
    const py = (e.clientY - rect.top) / rect.height;
    setTilt({
      rx: (0.5 - py) * maxTilt * 2,
      ry: (px - 0.5) * maxTilt * 2,
      sx: px * 100,
      sy: py * 100,
    });
  };

  const reset = () => setTilt({ rx: 0, ry: 0, sx: 50, sy: 50 });

  return (
    <div style={{ perspective: "1100px" }} className="h-full">
      <motion.div
        ref={ref}
        onMouseMove={handleMove}
        onMouseLeave={reset}
        onClick={onClick}
        animate={{ rotateX: tilt.rx, rotateY: tilt.ry }}
        transition={{ type: "spring", stiffness: 220, damping: 26 }}
        style={{ transformStyle: "preserve-3d" }}
        className={`relative overflow-hidden rounded-2xl ${
          crimson ? "glass-crimson" : "glass-obsidian"
        } ${className}`}
      >
        {/* Specular crimson rim sheen tracking pointer */}
        <div
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 transition-opacity duration-300"
          style={{
            background: `radial-gradient(360px circle at ${tilt.sx}% ${tilt.sy}%, ${
              crimson ? "rgba(255, 15, 91, 0.22)" : "rgba(255, 255, 255, 0.08)"
            }, transparent 60%)`,
          }}
        />
        <div className="relative z-10 h-full">{children}</div>
      </motion.div>
    </div>
  );
}
