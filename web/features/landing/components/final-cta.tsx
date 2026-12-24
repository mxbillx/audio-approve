import { ButtonLink } from "@/shared/components/button-link";
import { Container } from "@/shared/components/container";
import { links } from "../links";

// FinalCta — последний экран с повтором главного действия.
export function FinalCta() {
  return (
    <section className="pb-20 lg:pb-28">
      <Container>
        <div className="relative overflow-hidden rounded-3xl border border-white/10 bg-panel px-8 py-16 text-center sm:px-16">
          <div
            aria-hidden
            className="absolute inset-x-0 top-0 h-56 bg-[radial-gradient(ellipse_60%_100%_at_50%_0%,rgb(129_140_248/0.07),transparent)]"
          />

          <div className="relative">
            <h2 className="font-display text-3xl font-semibold leading-tight tracking-tight text-balance sm:text-4xl">
              Создайте первую комнату
            </h2>
            <p className="mt-4 text-lg text-muted">
              Это пара минут, а клиенту хватит одной ссылки.
            </p>
            <ButtonLink href={links.signup} className="mt-8">
              Начать бесплатно
            </ButtonLink>
          </div>
        </div>
      </Container>
    </section>
  );
}
