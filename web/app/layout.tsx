import type { Metadata, Viewport } from "next";
import { Inter, Manrope } from "next/font/google";
import "./globals.css";

const manrope = Manrope({ variable: "--font-manrope", subsets: ["cyrillic", "latin"] });
// Inter в роли «моно»-стека: у его нуля нет точки (у JetBrains Mono — есть),
// а tabular-nums держит цифры времени одинаковой ширины.
const inter = Inter({ variable: "--font-inter", subsets: ["cyrillic", "latin"] });

export const metadata: Metadata = {
  title: "AudioApprove — согласование треков по одной ссылке",
  description:
    "Загрузите версию трека, отправьте ссылку и получайте комментарии к нужной секунде. Все версии, волна и громкость — в одной комнате.",
};

export const viewport: Viewport = {
  themeColor: "#0b0d10",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="ru" className={`${manrope.variable} ${inter.variable}`}>
      <body>{children}</body>
    </html>
  );
}
