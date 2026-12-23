import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { StudioPage } from "../pages/StudioPage";

describe("StudioPage forensic workbench", () => {
  it("loads offline bundle, scrubs timeline, shows Span DAG & FS diff, and runs a Time-Travel Fork", async () => {
    render(<StudioPage initialBundleId="oom-kill-pandas-etl" initialStep={42} onNavigate={vi.fn()} />);

    await waitFor(() => {
      expect(screen.getByText(/SHA-256 VERIFIED/i)).toBeInTheDocument();
    });
    expect(screen.getByText(/OTel gen_ai\.\* Span DAG/i)).toBeInTheDocument();
    expect(screen.getByText(/Changed Files/i)).toBeInTheDocument();
    expect(screen.getByText(/exec\.jsonl Playback/i)).toBeInTheDocument();

    // Keyboard K scrubs backward to Step 41.
    fireEvent.keyDown(window, { key: "k" });
    await waitFor(() => {
      expect(screen.getByText(/Step 41 Transcript/i)).toBeInTheDocument();
    });

    // Open Fork drawer and execute parallel branch.
    fireEvent.click(screen.getByRole("button", { name: /Fork Step-K/i }));
    await waitFor(() => {
      expect(screen.getByText(/Time-Travel Fork/i)).toBeInTheDocument();
    });
    fireEvent.click(screen.getByRole("button", { name: /Run Forked Branch/i }));
    await waitFor(() => {
      expect(screen.getByText(/Original vs\. Forked/i)).toBeInTheDocument();
    });
  });
});
