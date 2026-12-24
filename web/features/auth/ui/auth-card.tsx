import type { ReactNode } from "react";
import { Wordmark } from "@/shared/components/wordmark";

type AuthCardProps = {
  title: string;
  text: string;
  children: ReactNode;
  // footer — тихая подпись под карточкой (юридическая мелочь и т.п.).
  footer?: ReactNode;
};

// AuthCard — рамка экрана входа: студийное свечение за карточкой, логотип,
// заголовок и сама карточка (панель 380px, граница 1px, лёгкая тень).
export function AuthCard({ title, text, children, footer }: AuthCardProps) {
  return (
    <div className="relative flex min-h-dvh flex-col items-center justify-center px-4 py-10">
      {/* Радиальное свечение за формой: убирает пустоту на широких экранах. */}
      <div
        aria-hidden
        className="pointer-events-none absolute inset-x-0 top-0 h-[440px] bg-[radial-gradient(ellipse_55%_55%_at_50%_0%,rgba(255,255,255,0.04),transparent)]"
      />

      <div className="relative w-full max-w-[380px]">
        <div className="mb-7 flex flex-col items-center gap-4 text-center">
          <Wordmark />
          <div>
            <h1 className="font-display text-2xl font-semibold tracking-tight">{title}</h1>
            <p className="mt-2 text-sm leading-relaxed text-muted">{text}</p>
          </div>
        </div>

        <div className="rounded-2xl border border-white/[0.08] bg-panel p-6 shadow-2xl shadow-black/40">
          {children}
        </div>

        {footer && <div className="mt-5 text-center text-[11px] leading-relaxed text-zinc-500">{footer}</div>}
      </div>
    </div>
  );
}
