"use client";

import { useState } from "react";
import { RoomScreen } from "@/features/room/components/room-screen";
import { mockComments, mockRoom, mockVersions } from "@/features/room/mock/room";
import { Container } from "@/shared/components/container";
import { cn } from "@/shared/lib/cn";

// Шкалы волны для сравнения: честная — продукт, остальные — чтобы видеть разницу.
const SCALES = [
  { id: "honest", label: "Честная шкала", exponent: 1, normalize: false },
  { id: "sqrt", label: "Корень — сжатая", exponent: 0.5, normalize: false },
  { id: "normalized", label: "Нормализованная", exponent: 1, normalize: true },
];

// Дизайн-макет экрана комнаты: комната и комментарии выдуманные, пики и
// громкость — настоящие, из t1.mp3. Данных из API здесь нет; после согласования
// дизайна маршрут уйдёт, а экран переедет на настоящий адрес комнаты.
export default function DesignRoomPage() {
  const [scaleId, setScaleId] = useState(SCALES[0].id);
  const scale = SCALES.find((candidate) => candidate.id === scaleId) ?? SCALES[0];

  return (
    <>
      <div className="border-b border-white/8 bg-panel-2">
        <Container className="flex flex-wrap items-center gap-x-4 gap-y-2 py-3 text-xs">
          <span className="font-mono text-accent">Макет</span>
          <span className="text-muted">Шкала волны:</span>
          <div className="flex flex-wrap gap-2">
            {SCALES.map((candidate) => (
              <button
                key={candidate.id}
                type="button"
                onClick={() => setScaleId(candidate.id)}
                className={cn(
                  "rounded-full border px-3 py-1 transition-colors",
                  candidate.id === scaleId
                    ? "border-accent/60 bg-accent/10 text-ink"
                    : "border-white/10 text-muted hover:text-ink",
                )}
              >
                {candidate.label}
              </button>
            ))}
          </div>
          <span className="text-faint">Версии — один трек с разным усилением · Tab — смена деки</span>
        </Container>
      </div>

      <RoomScreen
        room={mockRoom}
        versions={mockVersions}
        initialComments={mockComments}
        exponent={scale.exponent}
        normalize={scale.normalize}
      />
    </>
  );
}
