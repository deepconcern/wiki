import { describe, expect, test } from "bun:test";
import { renderHook, waitFor } from "@testing-library/react";
import { MockedProvider } from "@apollo/client/testing/react";
import { GET_CURRENT_USER_QUERY, useCurrentUser } from "@/hooks/useCurrentUser";

describe("useCurrentUser", () => {
  test("starts loading with no user, then resolves to the current user", async () => {
    const { result } = renderHook(() => useCurrentUser(), {
      wrapper: ({ children }) => (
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
          {children}
        </MockedProvider>
      ),
    });

    expect(result.current.loading).toBe(true);
    expect(result.current.user).toBeNull();

    await waitFor(() => expect(result.current.loading).toBe(false));

    expect(result.current.user).toEqual({
      id: "1",
      username: "alice",
      kind: "HUMAN",
    });
  });

  test("resolves to null when there is no session", async () => {
    const { result } = renderHook(() => useCurrentUser(), {
      wrapper: ({ children }) => (
        <MockedProvider
          mocks={[
            {
              request: { query: GET_CURRENT_USER_QUERY },
              result: { data: { user: { me: null } } },
            },
          ]}
        >
          {children}
        </MockedProvider>
      ),
    });

    await waitFor(() => expect(result.current.loading).toBe(false));
    expect(result.current.user).toBeNull();
  });
});
