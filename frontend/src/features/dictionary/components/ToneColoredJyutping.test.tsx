import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { TONE_CLASSES } from "../jyutpingTones";
import { ToneColoredJyutping } from "./ToneColoredJyutping";

describe("ToneColoredJyutping", () => {
  it("colours tone syllables and leaves tone-less text plain", () => {
    const { container } = render(<ToneColoredJyutping text="m4 goi1" />);
    const hidden = container.querySelector('[aria-hidden="true"]');
    const spans = Array.from(hidden!.children) as HTMLElement[];
    expect(spans.map((s) => s.textContent)).toEqual(["m4", " ", "goi1"]);
    expect(spans[0].className).toContain(TONE_CLASSES[4]);
    expect(spans[2].className).toContain(TONE_CLASSES[1]);
    expect(spans[1].className).toBe("");
  });

  it("keeps the tone digit visible inside the coloured span", () => {
    const { container } = render(<ToneColoredJyutping text="goi1" />);
    const span = container.querySelector('[aria-hidden="true"] span');
    expect(span!.textContent).toBe("goi1");
    expect(span!.className).toContain(TONE_CLASSES[1]);
  });

  it("gives screen readers the plain full text via a visually hidden span", () => {
    render(<ToneColoredJyutping text="m4 goi1, maai4 daan1." />);
    const srOnly = screen.getByText("m4 goi1, maai4 daan1.");
    expect(srOnly.className).toContain("sr-only");
  });

  it("hides the coloured spans from screen readers", () => {
    const { container } = render(<ToneColoredJyutping text="goi1" />);
    const hidden = container.querySelector('[aria-hidden="true"]');
    expect(hidden).not.toBeNull();
    expect(hidden!.querySelectorAll("span").length).toBe(1);
  });

  it("applies an optional className to the wrapper", () => {
    const { container } = render(
      <ToneColoredJyutping text="goi1" className="text-sm" />
    );
    expect(container.firstElementChild!.className).toContain("text-sm");
  });
});
