import { Check } from "lucide-react";
import { ButtonLink } from "@/shared/components/button-link";
import { Container } from "@/shared/components/container";
import { cn } from "@/shared/lib/cn";
import { links } from "../links";
import { SectionHeading } from "@/shared/components/section-heading";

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

const plans: Plan[] = [
  {
    name: "Free",
    price: "0 ₽",
    note: "чтобы попробовать",
    items: [
      "1 комната",
      "2 версии в комнате",
      "6 загрузок за всё время",
      "100 МБ места",
      "файл до 50 МБ и 5 минут",
    ],
    cta: "Начать бесплатно",
    href: links.signup,
  },
  {
    name: "Pro",
    price: "790 ₽ / мес",
    note: "если комната нужна постоянно",
    items: [
      "50 комнат",
      "12 версий в комнате",
      "без лимита загрузок",
      "50 ГБ места",
      "файл до 500 МБ и 30 минут",
    ],
    cta: "Перейти на Pro",
    href: links.signup,
    highlight: true,
    badge: "Early Access",
  },
];

// Pricing — два тарифа.
export function Pricing() {
  return (
    <section id="pricing" className="border-t border-white/6 py-20 lg:py-28">
      <Container>
        <SectionHeading
          eyebrow="Тарифы"
          title="Начните бесплатно"
          text="Для первого трека хватит Free. Pro — если комнаты нужны постоянно."
        />

        <div className="mt-12 grid gap-6 lg:mx-auto lg:max-w-4xl lg:grid-cols-2">
          {plans.map((plan) => (
            <article
              key={plan.name}
              className={cn(
                "relative flex flex-col rounded-2xl border p-7",
                plan.highlight ? "overflow-hidden border-white/20 bg-panel" : "border-white/[0.08] bg-panel",
              )}
            >
              {/* Лёгкое свечение сверху выделяет Pro без цветной обводки. */}
              {plan.highlight && (
                <div
                  aria-hidden
                  className="pointer-events-none absolute inset-x-0 top-0 h-40 bg-[radial-gradient(ellipse_60%_100%_at_50%_0%,rgba(255,255,255,0.05),transparent)]"
                />
              )}

              <div className="relative flex items-center justify-between gap-3">
                <h3 className="font-display text-2xl font-semibold">{plan.name}</h3>
                {plan.badge && (
                  <span className="rounded-full border border-white/15 bg-white/5 px-2.5 py-1 font-mono text-[11px] uppercase tracking-wide text-muted">
                    {plan.badge}
                  </span>
                )}
              </div>
              <p className="relative mt-4 font-display text-4xl font-semibold tracking-tight tabular-nums">
                {plan.price}
              </p>
              <p className="relative mt-2 text-sm text-muted">{plan.note}</p>

              <ul className="relative my-7 flex-1 space-y-3 text-sm">
                {plan.items.map((item) => (
                  <li key={item} className="flex items-start gap-3">
                    <Check className="mt-0.5 size-4 shrink-0 text-muted" />
                    {item}
                  </li>
                ))}
              </ul>

              <ButtonLink
                href={plan.href}
                variant={plan.highlight ? "primary" : "ghost"}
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
