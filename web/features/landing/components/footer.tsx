import Link from "next/link";
import { Container } from "@/shared/components/container";
import { Wordmark } from "@/shared/components/wordmark";
import { links } from "../links";

// Footer — подвал.
export function Footer() {
  return (
    <footer className="border-t border-white/8 py-10">
      <Container className="flex flex-col items-start justify-between gap-6 text-sm text-muted sm:flex-row sm:items-center">
        <Link href="/" aria-label="AudioApprove — на главную">
          <Wordmark />
        </Link>
        <p>© AudioApprove</p>
        <nav className="flex gap-6">
          <Link href={links.login} className="transition-colors hover:text-ink">
            Войти
          </Link>
          <Link href="#pricing" className="transition-colors hover:text-ink">
            Тарифы
          </Link>
        </nav>
      </Container>
    </footer>
  );
}
