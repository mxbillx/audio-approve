import { Container } from "@/shared/components/container";
import { SectionHeading } from "@/shared/components/section-heading";

const STEPS = [
  {
    number: "01",
    title: "Загрузите версию трека",
    text: "Создайте комнату и залейте WAV или MP3. Мы автоматически нарежем поток, построим волну и посчитаем LUFS.",
  },
  {
    number: "02",
    title: "Отправьте защищённую ссылку",
    text: "Передайте ссылку артисту или заказчику. Плеер одинаково удобно работает на телефоне и на десктопе без установки приложений.",
  },
  {
    number: "03",
    title: "Пройдитесь по правкам и залейте V.02",
    text: "Кликайте по маркерам на волне, отмечайте решённые замечания и загружайте обновлённый микс в ту же комнату.",
  },
];

export function HowItWorks() {
  return (
    <section id="how" className="border-t border-line bg-bg py-20 lg:py-28">
      <Container>
        <SectionHeading
          eyebrow="Процесс"
          title="Три шага от чернового микса до релиза"
          text="Простой рабочий цикл, который экономит часы созвонов и переписок."
        />

        <ol className="mt-12 grid gap-5 md:grid-cols-3">
          {STEPS.map(({ number, title, text }) => (
            <li
              key={number}
              className="rounded-3xl border border-line bg-panel/50 p-7"
            >
              <span className="inline-flex rounded-md bg-bg px-2.5 py-1 font-mono text-[12px] font-bold tabular-nums text-terracotta">
                {number}
              </span>

              <h3 className="mt-7 font-sans text-[18px] font-bold tracking-tight text-ink">
                {title}
              </h3>
              <p className="mt-2.5 text-[14px] leading-relaxed text-faint">{text}</p>
            </li>
          ))}
        </ol>
      </Container>
    </section>
  );
}
