import { describe, expect, test } from "bun:test";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MockedProvider } from "@apollo/client/testing/react";
import { AuthMenu, LOGOUT_MUTATION } from "@/components/AuthMenu";
import { GET_CURRENT_USER_QUERY } from "@/hooks/useCurrentUser";

describe("AuthMenu", () => {
  test("renders nothing while the session check is loading", () => {
    render(
      <MockedProvider
        mocks={[
          {
            request: { query: GET_CURRENT_USER_QUERY },
            // Never resolves within the test, so it stays in the loading
            // state for this assertion instead of erroring on an unmatched
            // request once the component eventually re-queries.
            delay: 1_000_000,
            result: { data: { user: { me: null } } },
          },
        ]}
      >
        <AuthMenu />
      </MockedProvider>,
    );

    expect(screen.queryByText("Log in")).not.toBeInTheDocument();
    expect(screen.queryByText("Log out")).not.toBeInTheDocument();
  });

  test("shows a log in link when logged out", async () => {
    render(
      <MockedProvider
        mocks={[
          {
            request: { query: GET_CURRENT_USER_QUERY },
            result: { data: { user: { me: null } } },
          },
        ]}
      >
        <AuthMenu />
      </MockedProvider>,
    );

    const link = await screen.findByRole("link", { name: "Log in" });
    expect(link).toHaveAttribute("href", "/login");
  });

  test("shows the username and a log out button when logged in", async () => {
    render(
      <MockedProvider
        mocks={[
          {
            request: { query: GET_CURRENT_USER_QUERY },
            result: {
              data: {
                user: { me: { id: "1", username: "alice", kind: "HUMAN" } },
              },
            },
          },
        ]}
      >
        <AuthMenu />
      </MockedProvider>,
    );

    expect(await screen.findByText("alice")).toBeInTheDocument();
    expect(
      screen.getByRole("button", { name: "Log out" }),
    ).toBeInTheDocument();
  });

  test("logging out switches the menu back to the log in link", async () => {
    const user = userEvent.setup();

    render(
      <MockedProvider
        mocks={[
          {
            request: { query: GET_CURRENT_USER_QUERY },
            result: {
              data: {
                user: { me: { id: "1", username: "alice", kind: "HUMAN" } },
              },
            },
          },
          {
            request: { query: LOGOUT_MUTATION },
            result: { data: { user: { logout: true } } },
          },
          {
            request: { query: GET_CURRENT_USER_QUERY },
            result: { data: { user: { me: null } } },
          },
        ]}
      >
        <AuthMenu />
      </MockedProvider>,
    );

    await user.click(await screen.findByRole("button", { name: "Log out" }));

    await waitFor(() => {
      expect(screen.getByRole("link", { name: "Log in" })).toBeInTheDocument();
    });
  });
});
