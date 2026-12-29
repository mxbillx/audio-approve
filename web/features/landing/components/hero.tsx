import { ButtonLink } from "@/shared/components/button-link";
import { Container } from "@/shared/components/container";
import { IconArrowRight } from "@/shared/components/studio-icons";
import { links } from "../links";

// Hero — первый экран лендинга: чистая типографика без лишних декораций.
export function Hero() {
  return (
    <section className="relative overflow-hidden bg-bg pb-20 pt-32 text-ink lg:pb-28 lg:pt-40">
      <div
        aria-hidden
        className="pointer-events-none absolute -top-48 left-1/2 h-[520px] w-[780px] -translate-x-1/2 rounded-full bg-[radial-gradient(ellipse_at_center,rgba(153,80,51,0.07),transparent_70%)]"
      />

      <Container className="relative">
        <div className="max-w-3xl">
          <span className="inline-flex items-center rounded-full bg-panel px-3 py-1 font-sans text-[11px] font-bold uppercase tracking-[0.08em] text-terracotta">
            Согласование аудио по одной ссылке
          </span>

          <h1 className="mt-6 font-sans text-[40px] font-bold leading-[1.06] tracking-tight text-ink sm:text-[56px]">
            Точные правки к каждой секунде трека
          </h1>

          <p className="mt-6 max-w-xl text-[16px] leading-relaxed text-faint sm:text-[18px]">
            Загрузите микс или мастер и отправьте ссылку артисту или заказчику.
            Регистрация гостю не нужна — версии, волна с LUFS и статусы правок работают в одной комнате.
          </p>

          <div className="mt-9 flex flex-wrap items-center gap-3">
            <ButtonLink href={links.login} variant="primary" size="md">
              <span>Создать комнату</span>
              <IconArrowRight />
            </ButtonLink>

            <ButtonLink href="#how" variant="ghost" size="md">
              Как это работает
            </ButtonLink>
          </div>

          <div className="mt-8 flex flex-wrap items-center gap-2 font-mono text-[11px] font-medium text-faint">
            <span className="rounded-md bg-panel px-2.5 py-1">Бесплатный старт</span>
            <span className="rounded-md bg-panel px-2.5 py-1">1 комната и 2 версии</span>
            <span className="rounded-md bg-panel px-2.5 py-1">Гостям аккаунт не нужен</span>
          </div>
        </div>
      </Container>
    </section>
  );
}
