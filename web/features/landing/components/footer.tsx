import Link from "next/link";
import { Container } from "@/shared/components/container";
import { Wordmark } from "@/shared/components/wordmark";
import { links } from "../links";

// Footer — подвал лендинга в тёплой студийной палитре.
export function Footer() {
  return (
    <footer className="border-t border-line bg-bg py-10 text-faint">
      <Container className="flex flex-col items-start justify-between gap-6 text-[13px] sm:flex-row sm:items-center">
        <Link
          href="/"
          aria-label="AudioApprove — на главную"
          className="transition-opacity hover:opacity-85"
        >
          <Wordmark />
        </Link>

        <nav className="flex flex-wrap items-center gap-6 font-medium">
          <Link href="#features" className="transition-colors hover:text-ink">
            Возможности
          </Link>
          <Link href="#pricing" className="transition-colors hover:text-ink">
            Тарифы
          </Link>
          <Link href={links.login} className="font-semibold text-ink transition-colors hover:text-terracotta">
            Войти
          </Link>
        </nav>

        <p className="text-[12px] text-faint/80">© 2026 AudioApprove</p>
      </Container>
    </footer>
  );
}
