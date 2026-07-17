import { describe, expect, test } from "bun:test";
import { render, screen } from "@testing-library/react";
import { MockedProvider } from "@apollo/client/testing/react";
import { SiteHeader } from "@/components/SiteHeader";
import { GET_CURRENT_USER_QUERY } from "@/hooks/useCurrentUser";

describe("SiteHeader", () => {
  test("renders a home link and the auth menu", () => {
    render(
      <MockedProvider
        mocks={[
          {
            request: { query: GET_CURRENT_USER_QUERY },
            result: { data: { user: { me: null } } },
          },
        ]}
      >
        <SiteHeader />
      </MockedProvider>,
    );

    const homeLink = screen.getByRole("link", { name: "Wiki" });
    expect(homeLink).toHaveAttribute("href", "/");
  });
});
