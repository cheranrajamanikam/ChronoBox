import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { LandingPage } from "../pages/LandingPage";

describe("LandingPage flagship experience", () => {
  it("renders Hero headline, 3D comparison cards, and routes marquee click to exact crash step", () => {
    const nav = vi.fn();
    render(<LandingPage onNavigate={nav} />);

    expect(screen.getByText(/100% Deterministic/i)).toBeInTheDocument();
    expect(screen.getByText(/12% Repro/i)).toBeInTheDocument();
    expect(screen.getByText(/100% Repro/i)).toBeInTheDocument();
    expect(screen.getAllByText(/\$42/).length).toBeGreaterThanOrEqual(2);
    expect(screen.getAllByText(/\$0/).length).toBeGreaterThanOrEqual(2);

    const oomCards = screen.getAllByText(/Pandas ETL 512MB Cgroup OOM-Kill/i);
    expect(oomCards.length).toBeGreaterThan(0);
    fireEvent.click(oomCards[0]);
    expect(nav).toHaveBeenCalledWith("/studio?bundle=oom-kill-pandas-etl&step=42");
  });

  it("toggles FAQ accordion items interactively", () => {
    render(<LandingPage onNavigate={vi.fn()} />);
    const secondQ = screen.getByRole("button", { name: /chained SHA-256 Merkle chain/i });
    expect(secondQ).toHaveAttribute("aria-expanded", "false");
    fireEvent.click(secondQ);
    expect(secondQ).toHaveAttribute("aria-expanded", "true");
  });
});
