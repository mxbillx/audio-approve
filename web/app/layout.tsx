import type { Metadata, Viewport } from "next";
import { Inter, Manrope } from "next/font/google";
import { QueryProvider } from "@/shared/api/query-provider";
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
  themeColor: "#FFFFFF",
};

const THEME_INIT_SCRIPT = `
try {
  var t = localStorage.getItem('aa-theme') || 'light';
  var colors = {
    light: '#FFFFFF',
    warm: '#FAF7F2',
    silver: '#C2C8D1',
    olive: '#EEF1EC',
    dark: '#0D0F12',
    midnight: '#0B1120',
    noir: '#12100E',
    crimson: '#110F12'
  };
  if (t !== 'light' && colors[t]) {
    document.documentElement.setAttribute('data-theme', t);
  }
  var meta = document.querySelector('meta[name="theme-color"]');
  if (meta && colors[t]) {
    meta.setAttribute('content', colors[t]);
  }
} catch (e) {}
`;

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="ru" suppressHydrationWarning className={`${manrope.variable} ${inter.variable}`}>
      <head>
        <script dangerouslySetInnerHTML={{ __html: THEME_INIT_SCRIPT }} />
      </head>
      <body>
        <QueryProvider>{children}</QueryProvider>
      </body>
    </html>
  );
}
