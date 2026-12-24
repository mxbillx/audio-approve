import Link from "next/link";
import { ButtonLink } from "@/shared/components/button-link";
import { Container } from "@/shared/components/container";
import { Wordmark } from "@/shared/components/wordmark";
import { links } from "../links";

const anchors = [
  { href: "#features", label: "Возможности" },
  { href: "#how", label: "Как это работает" },
  { href: "#security", label: "Безопасность" },
  { href: "#pricing", label: "Тарифы" },
];

// Nav — закреплённая сверху навигация.
export function Nav() {
  return (
    <header className="fixed inset-x-0 top-0 z-50 border-b border-white/8 bg-bg/70 backdrop-blur-xl">
      <Container className="flex h-16 items-center justify-between gap-6">
        <Link href="/" aria-label="AudioApprove — на главную">
          <Wordmark />
        </Link>

        <nav className="hidden items-center gap-8 text-sm text-muted md:flex">
          {anchors.map((anchor) => (
            <a key={anchor.href} href={anchor.href} className="transition-colors hover:text-ink">
              {anchor.label}
            </a>
          ))}
        </nav>

        <div className="flex items-center gap-3">
          <ButtonLink href={links.login} variant="ghost" size="sm" className="hidden sm:inline-flex">
            Войти
          </ButtonLink>
          <ButtonLink href={links.signup} size="sm">
            Создать комнату
          </ButtonLink>
        </div>
      </Container>
    </header>
  );
}
