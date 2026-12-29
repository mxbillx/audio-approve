"use client";

import type { ReactNode } from "react";
import { AuthGuard } from "@/features/auth/ui/auth-guard";
import { StudioHeader } from "@/shared/components/cross/studio-header";
import { useIsDesktop } from "@/shared/hooks/use-is-desktop";

export default function StudioLayout({ children }: { children: ReactNode }) {
    const isDesktop = useIsDesktop();

    if (isDesktop === null) {
        return <div className="min-h-dvh bg-bg" />;
    }

    return (
        <AuthGuard>
            {() => (
                <div className="min-h-dvh bg-bg text-ink">
                    <StudioHeader />

                    <main
                        className={
                            isDesktop
                                ? "mx-auto flex w-full max-w-4xl flex-col gap-8 px-8 pt-7 pb-12"
                                : "mx-auto flex w-full max-w-lg flex-col gap-5 px-5 pt-3.5 pb-10"
                        }
                    >
                        {children}
                    </main>
                </div>
            )}
        </AuthGuard>
    );
}
