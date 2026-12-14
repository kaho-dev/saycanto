import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { CommonOnlyToggle } from "./CommonOnlyToggle";

describe("CommonOnlyToggle", () => {
  it("renders a labelled checkbox and calls onChange when toggled", () => {
    const onChange = vi.fn();
    const { rerender } = render(
      <CommonOnlyToggle active={false} onChange={onChange} />
    );

    const checkbox = screen.getByLabelText("Common only");
    expect(checkbox).toHaveAttribute("type", "checkbox");
    expect(checkbox).not.toBeChecked();

    fireEvent.click(checkbox);
    expect(onChange).toHaveBeenCalledWith(true);

    rerender(<CommonOnlyToggle active={true} onChange={onChange} />);
    expect(screen.getByLabelText("Common only")).toBeChecked();
  });
});
