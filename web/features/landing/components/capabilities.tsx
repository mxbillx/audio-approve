import { AudioWaveform, Download, Layers, Lock, MessageSquareDot, UserCheck } from "lucide-react";
import { Container } from "@/shared/components/container";
import { SectionHeading } from "@/shared/components/section-heading";

const items = [
  {
    Icon: Layers,
    title: "Версии по слотам",
    text: "A, B, C… Каждая версия — отдельный слот: клиент слышит актуальный вариант и может сравнить с прошлым.",
  },
  {
    Icon: AudioWaveform,
    title: "Волна и громкость",
    text: "У каждой версии — форма звука и интегральная громкость в LUFS. Сразу видно, какая версия тише.",
  },
  {
    Icon: MessageSquareDot,
    title: "Комментарии к секунде",
    text: "Комментарий привязан к точке на волне. Решённые отмечаются галочкой и не мешают.",
  },
  {
    Icon: Lock,
    title: "Доступ под контролем",
    text: "Ссылка для всех, ссылка с паролем или закрытая комната — только для вас.",
  },
  {
    Icon: Download,
    title: "Скачивание — по желанию",
    text: "По умолчанию выключено. Включите, если клиенту нужен файл.",
  },
  {
    Icon: UserCheck,
    title: "Клиенту не нужен аккаунт",
    text: "Гость открывает ссылку, слушает и пишет комментарии под своим именем.",
  },
];

// Capabilities — что умеет комната.
export function Capabilities() {
  return (
    <section id="features" className="border-t border-white/6 py-20 lg:py-28">
      <Container>
        <SectionHeading
          eyebrow="Возможности"
          title="Что умеет комната"
          text="Комната — это один трек: все его версии, комментарии и настройки доступа."
        />

        <ul className="mt-12 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {items.map(({ Icon, title, text }) => (
            <li key={title} className="rounded-2xl border border-white/[0.08] bg-panel p-6 transition-colors hover:border-white/20">
              <span className="flex size-11 items-center justify-center rounded-xl bg-white/5 text-ink">
                <Icon className="size-5" />
              </span>
              <h3 className="mt-6 font-display text-lg font-semibold">{title}</h3>
              <p className="mt-3 leading-relaxed text-muted">{text}</p>
            </li>
          ))}
        </ul>
      </Container>
    </section>
  );
}
