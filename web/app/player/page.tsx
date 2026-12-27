import Link from "next/link";
import AudioReviewPlayer from "@/widgets/audio-review/ui/AudioReviewPlayer";

export const metadata = {
  title: "Демо-плеер · AudioApprove",
};

export default function PlayerPage() {
  return (
    <div className="flex h-dvh flex-col overflow-hidden overscroll-none bg-bg">
      {/* Скроллируемая область с шапкой и лентой комментариев */}
      <main className="mx-auto flex w-full max-w-[768px] flex-1 flex-col overflow-y-auto overscroll-contain px-4 pt-5 pb-6 sm:px-6">
        <header className="mb-6 flex items-center justify-between py-1">
          <Link
            href="/"
            className="group inline-flex items-center gap-3 rounded-xl focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-600"
            aria-label="AudioApprove — на главную"
          >
            {/* Сочный студийный знак с градиентом индиго и мятным акцентом */}
            <span className="relative flex h-10 w-10 items-center justify-center rounded-2xl bg-gradient-to-br from-indigo-600 via-indigo-500 to-violet-600 text-white shadow-[0_6px_18px_-4px_rgba(79,70,229,0.5)] ring-1 ring-white/20 transition-transform duration-200 group-hover:scale-105">
              <svg className="h-5 w-5" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                <rect x="3" y="10" width="2.4" height="4" rx="1.2" fill="currentColor" fillOpacity="0.75" />
                <rect x="7" y="6" width="2.4" height="12" rx="1.2" fill="currentColor" />
                <rect x="11" y="3.5" width="2.4" height="17" rx="1.2" fill="#6EE7B7" />
                <rect x="15" y="7.5" width="2.4" height="9" rx="1.2" fill="currentColor" />
                <rect x="19" y="9.5" width="2.4" height="5" rx="1.2" fill="currentColor" fillOpacity="0.75" />
              </svg>
            </span>

            {/* Контрастный брендинг */}
            <span className="flex items-baseline text-lg font-extrabold tracking-tight sm:text-xl">
              <span className="text-zinc-900">Audio</span>
              <span className="bg-gradient-to-r from-indigo-600 to-emerald-500 bg-clip-text font-bold text-transparent">
                Approve
              </span>
            </span>
          </Link>
        </header>

        {/* Секция ленты комментариев (пустое состояние) */}
        <section
          aria-label="Комментарии к треку"
          className="relative overflow-hidden rounded-3xl bg-white p-8 text-center shadow-[0_8px_30px_-8px_rgba(15,23,42,0.06)] ring-1 ring-zinc-900/[0.06] sm:p-11"
        >
          {/* Мягкое фоновое свечение */}
          <div
            aria-hidden="true"
            className="pointer-events-none absolute -top-16 left-1/2 h-32 w-64 -translate-x-1/2 rounded-full bg-indigo-500/10 blur-2xl"
          />

          <div
            aria-hidden="true"
            className="relative mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-indigo-50 to-emerald-50 text-indigo-600 shadow-xs ring-1 ring-indigo-600/10"
          >
            <svg
              className="h-7 w-7"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.8"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
              <path d="M9 9h.01" strokeWidth="2.5" />
              <path d="M12 8v4" />
              <path d="M15 9v2" />
            </svg>
          </div>

          <h2 className="text-base font-bold tracking-tight text-zinc-900 sm:text-lg">
            Пока нет ни одной правки
          </h2>

          <p className="mx-auto mt-1.5 max-w-sm text-xs leading-relaxed text-zinc-500 sm:text-sm">
            Остановите волну в нужном месте или нажмите{" "}
            <span className="inline-flex items-center rounded-md bg-indigo-50 px-1.5 py-0.5 font-semibold text-indigo-600">
              + Точка 1
            </span>
            , чтобы привязать комментарий к таймкоду
          </p>
        </section>
      </main>

      {/* Нижняя зона управления плеером (в нормальном flex-потоке внизу экрана) */}
      <footer className="z-20 w-full shrink-0">
        <AudioReviewPlayer />
      </footer>
    </div>
  );
}
