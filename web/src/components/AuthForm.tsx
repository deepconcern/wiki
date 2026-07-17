"use client";

import { useState, type FC, type FormEvent, type InputHTMLAttributes } from "react";
import { useRouter } from "next/navigation";
import { useMutation } from "@apollo/client/react";
import { graphql } from "@/gql";

export const SIGN_UP_MUTATION = graphql(`
  mutation SignUp($input: SignUpInput!) {
    user {
      signUp(input: $input) {
        id
        username
      }
    }
  }
`);

export const LOGIN_MUTATION = graphql(`
  mutation Login($input: LoginInput!) {
    user {
      login(input: $input) {
        id
        username
      }
    }
  }
`);

type Mode = "login" | "signup";

type AuthFieldProps = { label: string } & InputHTMLAttributes<HTMLInputElement>;

const AuthField: FC<AuthFieldProps> = ({ label, ...inputProps }) => {
  return (
    <label className="flex flex-col gap-1 text-sm text-zinc-700 dark:text-zinc-300">
      {label}
      <input
        {...inputProps}
        className="rounded-md border border-zinc-300 bg-transparent px-3 py-2 text-base text-zinc-950 outline-none focus:border-zinc-500 dark:border-zinc-700 dark:text-zinc-50 dark:focus:border-zinc-400"
      />
    </label>
  );
};

export const AuthForm: FC = () => {
  const router = useRouter();
  const [mode, setMode] = useState<Mode>("login");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  const [signUp, signUpState] = useMutation(SIGN_UP_MUTATION, {
    refetchQueries: ["GetCurrentUser"],
    awaitRefetchQueries: true,
  });
  const [login, loginState] = useMutation(LOGIN_MUTATION, {
    refetchQueries: ["GetCurrentUser"],
    awaitRefetchQueries: true,
  });

  const submitting = signUpState.loading || loginState.loading;
  const error = signUpState.error ?? loginState.error;

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    const input = { username, password };
    try {
      if (mode === "signup") {
        await signUp({ variables: { input } });
      } else {
        await login({ variables: { input } });
      }
    } catch {
      // Already surfaced via signUpState.error / loginState.error below.
      return;
    }
    router.push("/");
  };

  return (
    <div className="mx-auto flex w-full max-w-sm flex-col gap-6">
      <div className="flex gap-2 text-sm font-medium">
        <button
          type="button"
          onClick={() => setMode("login")}
          className={
            mode === "login"
              ? "text-zinc-950 dark:text-zinc-50"
              : "text-zinc-500 dark:text-zinc-500"
          }
        >
          Log in
        </button>
        <span className="text-zinc-300 dark:text-zinc-700">/</span>
        <button
          type="button"
          onClick={() => setMode("signup")}
          className={
            mode === "signup"
              ? "text-zinc-950 dark:text-zinc-50"
              : "text-zinc-500 dark:text-zinc-500"
          }
        >
          Sign up
        </button>
      </div>

      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <AuthField
          label="Username"
          required
          minLength={3}
          maxLength={32}
          autoComplete="username"
          value={username}
          onChange={(e) => setUsername(e.target.value)}
        />
        <AuthField
          label="Password"
          required
          minLength={8}
          type="password"
          autoComplete={mode === "signup" ? "new-password" : "current-password"}
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />

        {error && (
          <p className="text-sm text-red-600 dark:text-red-400">
            {error.message}
          </p>
        )}

        <button
          type="submit"
          disabled={submitting}
          className="rounded-md bg-zinc-950 px-4 py-2 text-sm font-medium text-zinc-50 disabled:opacity-50 dark:bg-zinc-50 dark:text-zinc-950"
        >
          {mode === "signup" ? "Sign up" : "Log in"}
        </button>
      </form>
    </div>
  );
};
