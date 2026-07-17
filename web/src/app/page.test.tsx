import { describe, expect, test } from "bun:test";
import { render, screen } from "@testing-library/react";
import Home from "@/app/page";

describe("Home", () => {
  test("renders the wiki heading and tagline", () => {
    render(<Home />);

    expect(screen.getByRole("heading", { name: "Wiki" })).toBeInTheDocument();
    expect(screen.getByText(/self-hostable wiki/i)).toBeInTheDocument();
  });
});
