import type { Metadata } from "next";
import { LoginCross } from "@/features/auth/ui/login-cross";

export const metadata: Metadata = {
  title: "Вход — AudioApprove",
};

export default function LoginPage() {
  return <LoginCross />;
}
