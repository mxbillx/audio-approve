import Link from "next/link";
import { Container } from "@/shared/components/container";
import { Wordmark } from "@/shared/components/wordmark";
import { NavActions } from "./nav-actions";

const ANCHORS = [
  { href: "#features", label: "Возможности" },
  { href: "#how", label: "Как это работает" },
  { href: "#security", label: "Безопасность" },
  { href: "#pricing", label: "Тарифы" },
];

export function Nav() {
  return (
    <header className="fixed inset-x-0 top-0 z-50 border-b border-line bg-bg/85 backdrop-blur-xl">
      <Container className="flex h-16 items-center justify-between gap-6">
        <Link
          href="/"
          aria-label="AudioApprove — на главную"
          className="transition-opacity hover:opacity-85"
        >
          <Wordmark />
        </Link>

        <nav className="hidden items-center gap-8 text-[13px] font-medium text-faint md:flex">
          {ANCHORS.map((anchor) => (
            <a
              key={anchor.href}
              href={anchor.href}
              className="transition-colors hover:text-ink"
            >
              {anchor.label}
            </a>
          ))}
        </nav>

        <NavActions />
      </Container>
    </header>
  );
}
