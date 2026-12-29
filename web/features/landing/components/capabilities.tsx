import { Container } from "@/shared/components/container";
import { SectionHeading } from "@/shared/components/section-heading";
import {
  IconGuestPass,
  IconLayers,
  IconLock,
  IconShieldStream,
  IconTimecodePin,
  IconWaveform,
} from "@/shared/components/studio-icons";

const CAPABILITIES = [
  {
    Icon: IconLayers,
    title: "История версий V.01 — V.12",
    text: "Загружайте новые итерации в ту же комнату и переключайтесь между ними на лету без потери текущей секунды воспроизведения.",
  },
  {
    Icon: IconWaveform,
    title: "Волна с Peaks / RMS и LUFS",
    text: "Для каждой версии автоматически строится двухслойная форма волны и рассчитывается интегральная громкость в LUFS.",
  },
  {
    Icon: IconTimecodePin,
    title: "Правки с привязкой к секунде",
    text: "Комментарий ставится прямо в нужную точку трека и проходит понятный цикл статусов: «Открыт», «В работе», «Исправлено».",
  },
  {
    Icon: IconLock,
    title: "Гибкие режимы доступа",
    text: "Открытая ссылка для команды, вход по паролю для закрытых демо или приватный режим только для автора.",
  },
  {
    Icon: IconShieldStream,
    title: "Защита исходников",
    text: "По умолчанию трек доступен только для прослушивания в потоке — скачивание оригинального файла включается владельцем.",
  },
  {
    Icon: IconGuestPass,
    title: "Клиенту не нужен аккаунт",
    text: "Заказчик открывает ссылку с телефона или компьютера, вводит имя и сразу оставляет комментарии без регистрации.",
  },
];

export function Capabilities() {
  return (
    <section id="features" className="border-t border-line bg-bg py-20 lg:py-28">
      <Container>
        <SectionHeading
          eyebrow="Возможности"
          title="Всё для согласования микса в одной комнате"
          text="Никаких длинных переписок с таймкодами вручную и десятков файлов «финал_финал_3.wav»."
        />

        <ul className="mt-12 grid gap-px overflow-hidden rounded-3xl border border-line bg-line sm:grid-cols-2 lg:grid-cols-3">
          {CAPABILITIES.map(({ Icon, title, text }) => (
            <li
              key={title}
              className="flex flex-col justify-between bg-bg p-7 transition-colors hover:bg-panel/45"
            >
              <span className="flex size-10 items-center justify-center rounded-xl bg-panel text-ink">
                <Icon />
              </span>

              <div className="mt-7">
                <h3 className="font-sans text-[17px] font-bold tracking-tight text-ink">
                  {title}
                </h3>
                <p className="mt-2 text-[14px] leading-relaxed text-faint">{text}</p>
              </div>
            </li>
          ))}
        </ul>
      </Container>
    </section>
  );
}
