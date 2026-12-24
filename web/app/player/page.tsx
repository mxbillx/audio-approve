// Отдельный экран демо-плеера: волна и транспорт прямо на фоне, без
// карточки-обводки (максимум 768px по центру, минимума по ширине нет).

import AudioReviewPlayer from "@/widgets/audio-review/ui/AudioReviewPlayer";

export const metadata = {
  title: "Демо-плеер · AudioApprove",
};

export default function PlayerPage() {
  return (
    <div className="flex h-dvh flex-col overflow-hidden overscroll-none bg-bg">
      {/* Скроллится только зона комментариев сверху, а не весь экран */}
      <div className="mx-auto w-full max-w-[768px] flex-1 overflow-y-auto overscroll-contain px-4 pt-6 sm:px-6">
        {/* Здесь список комментариев или шапка */}
      </div>

      {/* Жёстко зафиксированный внизу плеер без sticky-прыжков */}
      <div className="shrink-0 z-10 bg-bg/90 backdrop-blur-md pb-[env(safe-area-inset-bottom)]">
        <div className="mx-auto w-full max-w-[768px] py-3">
          <AudioReviewPlayer />
        </div>
      </div>
    </div>
  );
}
