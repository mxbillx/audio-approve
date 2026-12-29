import { Container } from "@/shared/components/container";
import { SectionHeading } from "@/shared/components/section-heading";
import {
  IconKeyHash,
  IconLock,
  IconShieldStream,
  IconWatermark,
} from "@/shared/components/studio-icons";

const SECURITY_ITEMS = [
  {
    Icon: IconKeyHash,
    title: "Криптостойкие ссылки",
    text: "Адрес каждой комнаты содержит 128 бит энтропии — подобрать или перебрать ссылку невозможно.",
  },
  {
    Icon: IconLock,
    title: "Комнаты под паролем",
    text: "Для закрытых пререлизов задаётся пароль. Он хранится только в виде bcrypt-хеша, а при его смене все гостевые сессии мгновенно сбрасываются.",
  },
  {
    Icon: IconWatermark,
    title: "Персональные аудио-вотермарки",
    text: "В поток прослушивания незаметно встраивается цифровая метка сессии — при утечке материала виден его источник.",
  },
  {
    Icon: IconShieldStream,
    title: "Изолированное хранилище",
    text: "Оригиналы и сегменты лежат в приватном бакете без прямого доступа извне. Раздача идёт по короткоживущим подписанным ссылкам.",
  },
];

export function Security() {
  return (
    <section id="security" className="border-t border-line bg-bg py-20 lg:py-28">
      <Container>
        <SectionHeading
          eyebrow="Безопасность"
          title="Невышедший материал под защитой"
          text="Контроль доступа на каждом уровне — от приватной ссылки до выдачи каждого аудиосегмента."
        />

        <ul className="mt-12 grid gap-5 sm:grid-cols-2">
          {SECURITY_ITEMS.map(({ Icon, title, text }, i) => (
            <li
              key={title}
              className="rounded-3xl border border-line bg-panel/50 p-7"
            >
              <div className="flex items-center justify-between">
                <span className="flex size-10 items-center justify-center rounded-xl bg-player text-accent">
                  <Icon />
                </span>
                <span className="font-mono text-[11px] font-bold tabular-nums text-faint">
                  0{i + 1}
                </span>
              </div>

              <h3 className="mt-6 font-sans text-[17px] font-bold tracking-tight text-ink">
                {title}
              </h3>
              <p className="mt-2 text-[14px] leading-relaxed text-faint">{text}</p>
            </li>
          ))}
        </ul>
      </Container>
    </section>
  );
}
