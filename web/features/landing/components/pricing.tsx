import { Check } from "lucide-react";
import { ButtonLink } from "@/shared/components/button-link";
import { Container } from "@/shared/components/container";
import { SectionHeading } from "@/shared/components/section-heading";
import { cn } from "@/shared/lib/cn";
import { links } from "../links";

// Лимиты — из subscription.Plan в rooms, чтобы страница не расходилась с сервисом.
type Plan = {
  name: string;
  price: string;
  note: string;
  items: string[];
  cta: string;
  href: string;
  highlight?: boolean;
  badge?: string;
};

const PLANS: Plan[] = [
  {
    name: "Free",
    price: "0 ₽",
    note: "Для знакомства и первого релиза",
    items: [
      "1 активная комната",
      "До 2 версий трека в комнате",
      "6 загрузок за всё время",
      "100 МБ облачного хранилища",
      "Файл до 50 МБ и 5 минут",
    ],
    cta: "Начать бесплатно",
    href: links.login,
  },
  {
    name: "Pro",
    price: "790 ₽ / мес",
    note: "Для регулярной студийной работы",
    items: [
      "До 50 комнат одновременно",
      "До 12 версий в каждой комнате",
      "Без ограничений по числу загрузок",
      "50 ГБ облачного хранилища",
      "Файл до 500 МБ и 30 минут",
    ],
    cta: "Перейти на Pro",
    href: links.login,
    highlight: true,
    badge: "Early Access",
  },
];

// Pricing — два тарифа в контрастной студийной палитре.
export function Pricing() {
  return (
    <section id="pricing" className="border-t border-line bg-bg py-20 lg:py-28">
      <Container>
        <SectionHeading
          eyebrow="Тарифы"
          title="Прозрачные условия без скрытых лимитов"
          text="Для первого трека хватит бесплатного тарифа. Переходите на Pro, когда проектов станет больше."
        />

        <div className="mt-12 grid gap-6 lg:mx-auto lg:max-w-4xl lg:grid-cols-2">
          {PLANS.map((plan) => (
            <article
              key={plan.name}
              className={cn(
                "relative flex flex-col overflow-hidden rounded-3xl border p-7 sm:p-8",
                plan.highlight
                  ? "border-player-stroke/40 bg-player text-player-text shadow-sm"
                  : "border-line bg-panel/65 text-ink",
              )}
            >
              {plan.highlight && (
                <div
                  aria-hidden
                  className="pointer-events-none absolute inset-x-0 top-0 h-44 bg-[radial-gradient(ellipse_60%_100%_at_50%_0%,rgba(255,167,122,0.14),transparent)]"
                />
              )}

              <div className="relative flex items-center justify-between gap-3">
                <h3
                  className={cn(
                    "font-sans text-[22px] font-bold tracking-tight",
                    plan.highlight ? "text-player-text" : "text-ink",
                  )}
                >
                  {plan.name}
                </h3>
                {plan.badge && (
                  <span className="rounded-full bg-player-badge px-3 py-1 font-sans text-[11px] font-bold uppercase tracking-wider text-accent">
                    {plan.badge}
                  </span>
                )}
              </div>

              <p
                className={cn(
                  "relative mt-4 font-sans text-[36px] font-bold tracking-tight tabular-nums sm:text-[40px]",
                  plan.highlight ? "text-player-text" : "text-ink",
                )}
              >
                {plan.price}
              </p>
              <p
                className={cn(
                  "relative mt-1.5 text-[13px] font-medium",
                  plan.highlight ? "text-player-muted" : "text-faint",
                )}
              >
                {plan.note}
              </p>

              <ul
                className={cn(
                  "relative my-7 flex-1 space-y-3 border-t pt-6 text-[14px]",
                  plan.highlight
                    ? "border-player-stroke/40 text-player-text/90"
                    : "border-line text-ink/90",
                )}
              >
                {plan.items.map((item) => (
                  <li key={item} className="flex items-start gap-3">
                    <Check
                      className={cn(
                        "mt-0.5 size-4 shrink-0",
                        plan.highlight ? "text-accent" : "text-status-resolved-ink",
                      )}
                    />
                    <span>{item}</span>
                  </li>
                ))}
              </ul>

              <ButtonLink
                href={plan.href}
                variant={plan.highlight ? "accent" : "primary"}
                size="md"
                className="relative mt-auto w-full"
              >
                {plan.cta}
              </ButtonLink>
            </article>
          ))}
        </div>
      </Container>
    </section>
  );
}
