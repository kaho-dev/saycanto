import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { FrequencyBadge } from "./FrequencyBadge";

describe("FrequencyBadge", () => {
  it("renders the label for each frequency band", () => {
    const { rerender } = render(<FrequencyBadge band="common" />);
    expect(screen.getByText("Common")).toBeInTheDocument();

    rerender(<FrequencyBadge band="uncommon" />);
    expect(screen.getByText("Uncommon")).toBeInTheDocument();

    rerender(<FrequencyBadge band="rare" />);
    expect(screen.getByText("Rare")).toBeInTheDocument();

    rerender(<FrequencyBadge band="unknown" />);
    expect(screen.getByText("Unknown")).toBeInTheDocument();
  });

  it("renders nothing when the band is undefined", () => {
    const { container } = render(<FrequencyBadge />);
    expect(container.firstChild).toBeNull();
  });
});
