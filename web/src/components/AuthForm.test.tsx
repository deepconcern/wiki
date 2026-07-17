import { describe, expect, mock, test } from "bun:test";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MockedProvider } from "@apollo/client/testing/react";
import { GraphQLError } from "graphql";

const push = mock();
mock.module("next/navigation", () => ({
  useRouter: () => ({ push }),
}));

const { AuthForm, SIGN_UP_MUTATION, LOGIN_MUTATION } = await import(
  "@/components/AuthForm"
);

function submitButton() {
  return screen
    .getAllByRole("button")
    .find((b) => b.getAttribute("type") === "submit")!;
}

describe("AuthForm", () => {
  test("defaults to login mode and toggles to signup", async () => {
    const user = userEvent.setup();
    render(
      <MockedProvider mocks={[]}>
        <AuthForm />
      </MockedProvider>,
    );

    expect(submitButton()).toHaveTextContent("Log in");

    await user.click(screen.getByRole("button", { name: "Sign up" }));

    expect(submitButton()).toHaveTextContent("Sign up");
  });

  test("submits login with the entered credentials and redirects", async () => {
    push.mockClear();
    const user = userEvent.setup();

    render(
      <MockedProvider
        mocks={[
          {
            request: {
              query: LOGIN_MUTATION,
              variables: { input: { username: "alice", password: "hunter2hunter2" } },
            },
            result: { data: { user: { login: { id: "1", username: "alice" } } } },
          },
        ]}
      >
        <AuthForm />
      </MockedProvider>,
    );

    await user.type(screen.getByLabelText("Username"), "alice");
    await user.type(screen.getByLabelText("Password"), "hunter2hunter2");
    await user.click(submitButton());

    await waitFor(() => expect(push).toHaveBeenCalled());
    expect(push).toHaveBeenCalledWith("/");
  });

  test("submits signup with the entered credentials", async () => {
    push.mockClear();
    const user = userEvent.setup();

    render(
      <MockedProvider
        mocks={[
          {
            request: {
              query: SIGN_UP_MUTATION,
              variables: { input: { username: "bob", password: "hunter2hunter2" } },
            },
            result: { data: { user: { signUp: { id: "2", username: "bob" } } } },
          },
        ]}
      >
        <AuthForm />
      </MockedProvider>,
    );

    await user.click(screen.getByRole("button", { name: "Sign up" }));
    await user.type(screen.getByLabelText("Username"), "bob");
    await user.type(screen.getByLabelText("Password"), "hunter2hunter2");
    await user.click(submitButton());

    await waitFor(() => expect(push).toHaveBeenCalled());
    expect(push).toHaveBeenCalledWith("/");
  });

  test("shows the server's error message on failure", async () => {
    const user = userEvent.setup();

    render(
      <MockedProvider
        mocks={[
          {
            request: {
              query: LOGIN_MUTATION,
              variables: { input: { username: "alice", password: "wrongpassword" } },
            },
            result: {
              errors: [new GraphQLError("invalid username or password")],
            },
          },
        ]}
      >
        <AuthForm />
      </MockedProvider>,
    );

    await user.type(screen.getByLabelText("Username"), "alice");
    await user.type(screen.getByLabelText("Password"), "wrongpassword");
    await user.click(submitButton());

    expect(
      await screen.findByText("invalid username or password"),
    ).toBeInTheDocument();
  });
});
