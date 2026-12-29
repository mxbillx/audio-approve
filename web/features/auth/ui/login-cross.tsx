"use client";

import { useIsDesktop } from "@/shared/hooks/use-is-desktop";
import { DesktopLoginScreen } from "./desktop/login-screen";
import { MobileLoginScreen } from "./mobile/login-screen";

type Platform = "desktop" | "mobile";

// В LoginCross (src/features/auth/ui/login-cross.tsx)
export function LoginCross() {
  const isDesktop = useIsDesktop();
  if (isDesktop === null) return <div className="min-h-dvh bg-bg" />;

  return isDesktop ? <DesktopLoginScreen /> : <MobileLoginScreen />;
}

