import type { FC } from "react";
import { AuthForm } from "@/components/AuthForm";

const LoginPage: FC = () => {
  return (
    <main className="flex flex-1 flex-col items-center justify-center px-6 py-24">
      <AuthForm />
    </main>
  );
};

export default LoginPage;
