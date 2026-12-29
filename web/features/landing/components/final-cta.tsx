import { ButtonLink } from "@/shared/components/button-link";
import { Container } from "@/shared/components/container";
import { IconArrowRight } from "@/shared/components/studio-icons";
import { links } from "../links";

export function FinalCta() {
  return (
    <section className="bg-bg pb-20 lg:pb-28">
      <Container>
        <div className="relative overflow-hidden rounded-3xl border border-player-stroke/40 bg-player px-6 py-16 text-center sm:px-16">
          <div
            aria-hidden
            className="pointer-events-none absolute inset-x-0 top-0 h-48 bg-[radial-gradient(ellipse_60%_100%_at_50%_0%,rgba(255,167,122,0.14),transparent)]"
          />

          <div className="relative mx-auto max-w-xl">
            <p className="font-sans text-[11px] font-bold uppercase tracking-[0.08em] text-accent">
              Готово к работе
            </p>
            <h2 className="mt-2.5 font-sans text-[30px] font-bold leading-tight tracking-tight text-player-text sm:text-[38px]">
              Создайте первую комнату за пару минут
            </h2>
            <p className="mt-4 text-[15px] leading-relaxed text-player-muted">
              Загрузите трек, отправьте одну защищённую ссылку заказчику и собирайте точные правки по таймкоду без лишних переписок.
            </p>
            <div className="mt-8 flex justify-center">
              <ButtonLink href={links.login} variant="accent" size="md">
                <span>Начать бесплатно</span>
                <IconArrowRight />
              </ButtonLink>
            </div>
          </div>
        </div>
      </Container>
    </section>
  );
}
