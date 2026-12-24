import { ButtonLink } from "@/shared/components/button-link";
import { Container } from "@/shared/components/container";
import { links } from "../links";

// Hero — первый экран: обещание продукта и ссылка на живое демо
// (плеер живёт на отдельном экране /player, на главной карточки нет).
export function Hero() {
  return (
    <section className="relative overflow-hidden pb-20 pt-36 lg:pb-28 lg:pt-44">
      <div
        aria-hidden
        className="absolute -top-56 left-1/2 size-[640px] -translate-x-1/2 rounded-full bg-white/[0.04] blur-[160px]"
      />

      <Container className="relative">
        <p className="font-mono text-sm text-accent">Ревью и правки треков по одной ссылке</p>

        <h1 className="mt-6 max-w-3xl font-display text-[40px] font-semibold leading-[1.12] tracking-tight text-balance sm:text-[52px]">
          Точные правки по таймкодам
        </h1>

        <p className="mt-6 max-w-xl text-lg leading-relaxed text-muted">
          Загрузите трек и скиньте ссылку клиенту — регистрация не нужна. Сравнение версий,
          таймкоды и права доступа в одной комнате.
        </p>

        <div className="mt-9 flex flex-wrap items-center gap-3">
          <ButtonLink href={links.signup}>Создать комнату</ButtonLink>
          <ButtonLink href={links.player} variant="ghost">
            Открыть демо-плеер
          </ButtonLink>
          <ButtonLink href="#how" variant="ghost">
            Как это работает
          </ButtonLink>
        </div>

        <p className="mt-6 font-mono text-xs text-faint">
          Бесплатно · 1 комната и 2 версии трека
        </p>
      </Container>
    </section>
  );
}
