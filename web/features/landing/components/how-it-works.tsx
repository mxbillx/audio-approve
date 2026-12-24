import { CloudUpload, Link2, MessageSquareDot } from "lucide-react";
import { Container } from "@/shared/components/container";
import { SectionHeading } from "@/shared/components/section-heading";

const steps = [
  {
    number: "01",
    Icon: CloudUpload,
    title: "Загрузите трек",
    text: "Создайте комнату и загрузите версию. Волна и громкость в LUFS появятся сами.",
  },
  {
    number: "02",
    Icon: Link2,
    title: "Отправьте ссылку",
    text: "Открытую или с паролем. Гость откроет её в браузере, без регистрации.",
  },
  {
    number: "03",
    Icon: MessageSquareDot,
    title: "Правки по секундам",
    text: "Комментарий привязан к моменту трека. Решённые отметьте галочкой, новую версию грузите в следующий слот.",
  },
];

// HowItWorks — три шага от загрузки до правок.
export function HowItWorks() {
  return (
    <section id="how" className="border-t border-white/6 py-20 lg:py-28">
      <Container>
        <SectionHeading
          eyebrow="Как это работает"
          title="Три шага до согласования"
          text="Клиенту не нужен аккаунт — только ссылка."
        />

        <ol className="mt-12 grid gap-5 md:grid-cols-3">
          {steps.map(({ number, Icon, title, text }) => (
            <li key={number} className="rounded-2xl border border-white/[0.08] bg-panel p-6 transition-colors hover:border-white/20">
              <div className="flex items-center justify-between">
                <span className="font-mono text-sm text-muted">{number}</span>
                <Icon className="size-5 text-muted" />
              </div>
              <h3 className="mt-8 font-display text-xl font-semibold">{title}</h3>
              <p className="mt-3 leading-relaxed text-muted">{text}</p>
            </li>
          ))}
        </ol>
      </Container>
    </section>
  );
}
