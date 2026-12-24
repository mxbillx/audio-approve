import { Fingerprint, KeyRound, ShieldCheck, Waves } from "lucide-react";
import { Container } from "@/shared/components/container";
import { SectionHeading } from "@/shared/components/section-heading";

const items = [
  {
    Icon: Fingerprint,
    title: "Криптостойкие ссылки",
    text: "Ссылка на комнату несёт 128 бит энтропии — как хороший ключ. Подобрать или перебрать чужую комнату невозможно.",
  },
  {
    Icon: KeyRound,
    title: "Комнаты под паролем",
    text: "Для конфиденциальных релизов и демо — PIN-код на вход. Пароль хранится только bcrypt-хешем, а гостевые доступы отзываются при его смене.",
  },
  {
    Icon: Waves,
    title: "Аудио-вотермарки",
    text: "В каждое прослушивание встраивается скрытая метка: если мастер утёк, по записи виден её источник.",
  },
  {
    Icon: ShieldCheck,
    title: "Изолированное хранилище",
    text: "Аудио лежит в приватном бакете Cloud.ru Evolution — доступа извне нет. Раздача идёт по короткоживущим подписанным ссылкам, доступ проверяется на каждый файл.",
  },
];

// Security — защита музыки: ссылки, пароли, вотермарки, хранилище.
export function Security() {
  return (
    <section id="security" className="border-t border-white/6 py-20 lg:py-28">
      <Container>
        <SectionHeading
          eyebrow="Безопасность"
          title="Ваш трек остаётся вашим"
          text="Незрелизный материал защищён на каждом уровне: от ссылки до файла в хранилище."
        />

        <ul className="mt-12 grid gap-5 sm:grid-cols-2">
          {items.map(({ Icon, title, text }, i) => (
            <li key={title} className="rounded-2xl border border-line bg-panel p-6">
              <div className="flex items-center justify-between">
                <span className="flex size-11 items-center justify-center rounded-xl bg-white/5 text-ink">
                  <Icon className="size-5" />
                </span>
                <span className="font-mono text-xs text-faint tabular-nums">
                  {String(i + 1).padStart(2, "0")}
                </span>
              </div>
              <h3 className="mt-6 font-display text-lg font-semibold">{title}</h3>
              <p className="mt-3 leading-relaxed text-muted">{text}</p>
            </li>
          ))}
        </ul>
      </Container>
    </section>
  );
}
