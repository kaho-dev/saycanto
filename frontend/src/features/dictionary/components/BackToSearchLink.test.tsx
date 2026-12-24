import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { rememberSearchAddress } from "../searchAddress";
import { BackToSearchLink } from "./BackToSearchLink";

const href = () => screen.getByRole("link", { name: /Back to search/ }).getAttribute("href");

describe("BackToSearchLink", () => {
  beforeEach(() => sessionStorage.clear());

  it("links to / when there has been no search", () => {
    render(<BackToSearchLink />);
    expect(href()).toBe("/");
  });

  it("links to the last search", () => {
    rememberSearchAddress("/?q=water");
    render(<BackToSearchLink />);
    expect(href()).toBe("/?q=water");
  });
});
