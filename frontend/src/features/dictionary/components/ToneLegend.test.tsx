import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { TONE_CLASSES } from "../jyutpingTones";
import { ToneLegend } from "./ToneLegend";

describe("ToneLegend", () => {
  it("shows all six tones with their contour names", () => {
    render(<ToneLegend />);

    expect(
      screen.getByRole("group", { name: "Jyutping tone colours" })
    ).toBeInTheDocument();

    for (const tone of ["1", "2", "3", "4", "5", "6"]) {
      expect(screen.getByText(tone)).toBeInTheDocument();
    }
    for (const name of [
      "High level",
      "High rising",
      "Mid level",
      "Low falling",
      "Low rising",
      "Low level",
    ]) {
      expect(screen.getByText(name)).toBeInTheDocument();
    }
  });

  it("renders each digit in its tone colour", () => {
    const { container } = render(<ToneLegend />);
    const digits = Array.from(container.querySelectorAll("span span")).filter(
      (el) => el.textContent === "1"
    );
    expect(digits[0].className).toContain(TONE_CLASSES[1]);
  });
});
