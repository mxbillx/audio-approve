import Hls from "hls.js";
import { api } from "@/shared/api/client";

export type EngineCallbacks = {
    onTick: (positionSec: number) => void;
    onDuration: (durationSec: number) => void;
    onPlayStateChange: (isPlaying: boolean) => void;
    onBufferingChange?: (isBuffering: boolean) => void;
    onError?: (message: string) => void;
    onEnded?: () => void;
};

export class AudioEngine {
    private audio: HTMLAudioElement | null = null;
    private hls: Hls | null = null;
    private raf: number | null = null;
    private currentSrc: string | null = null;
    private bearerToken: string | null = null;
    private callbacks: EngineCallbacks | null = null;
    private playbackRate = 1;
    private volume = 1;
    private pendingPlay = false;

    private ensureAudio(): HTMLAudioElement | null {
        if (typeof window === "undefined") return null;
        if (this.audio) return this.audio;

        const audio = new Audio();
        audio.preload = "auto";

        audio.addEventListener("play", () => {
            this.callbacks?.onPlayStateChange(true);
            this.startTick();
        });

        audio.addEventListener("pause", () => {
            this.callbacks?.onPlayStateChange(false);
            this.stopTick();
            this.callbacks?.onTick(audio.currentTime);
        });

        audio.addEventListener("waiting", () => {
            this.callbacks?.onBufferingChange?.(true);
        });

        audio.addEventListener("playing", () => {
            this.callbacks?.onBufferingChange?.(false);
        });

        audio.addEventListener("loadedmetadata", () => {
            if (Number.isFinite(audio.duration) && audio.duration > 0) {
                this.callbacks?.onDuration(audio.duration);
            }
        });

        audio.addEventListener("ended", () => {
            this.stopTick();
            this.callbacks?.onPlayStateChange(false);
            this.callbacks?.onTick(audio.duration || 0);
            this.callbacks?.onEnded?.();
        });

        audio.addEventListener("error", () => {
            console.error("[AudioEngine] HTMLAudioElement error:", audio.error);
            this.stopTick();
            this.callbacks?.onPlayStateChange(false);
            this.callbacks?.onError?.("Не удалось воспроизвести аудиопоток");
        });

        this.audio = audio;
        return audio;
    }

    setCallbacks(callbacks: EngineCallbacks | null) {
        this.callbacks = callbacks;
    }

    load(
        streamUrl: string,
        startOffsetSec = 0,
        autoPlay = false,
        bearerToken?: string | null
    ) {
        const audio = this.ensureAudio();
        if (!audio) return;

        if (this.currentSrc === streamUrl) {
            this.bearerToken = bearerToken ?? null;
            this.seek(startOffsetSec);
            if (autoPlay) void this.play();
            return;
        }

        this.destroyHls();
        this.currentSrc = streamUrl;
        this.bearerToken = bearerToken ?? null;
        this.pendingPlay = autoPlay;
        audio.playbackRate = this.playbackRate;
        audio.volume = this.volume;

        const applyInitialSeekAndPlay = () => {
            if (startOffsetSec > 0 && Number.isFinite(audio.duration)) {
                audio.currentTime = Math.min(startOffsetSec, audio.duration);
            } else if (startOffsetSec > 0) {
                audio.currentTime = startOffsetSec;
            }
            this.callbacks?.onTick(audio.currentTime);
            if (this.pendingPlay) {
                this.pendingPlay = false;
                void this.play();
            }
        };

        if (Hls.isSupported()) {
            const hls = new Hls({
                enableWorker: true,
                maxBufferHole: 0.5, // допускаем микрозазоры между аудиосегментами при перемотке
                xhrSetup: (xhr, url) => {
                    const token = this.bearerToken ?? api.getAccessToken();
                    const isApiRequest =
                        url.startsWith("/api/") ||
                        url.startsWith(window.location.origin + "/api/");
                    if (token && isApiRequest) {
                        xhr.setRequestHeader("Authorization", `Bearer ${token}`);
                    }
                },
            });

            hls.loadSource(streamUrl);
            hls.attachMedia(audio);

            hls.on(Hls.Events.MANIFEST_PARSED, () => {
                applyInitialSeekAndPlay();
            });

            hls.on(Hls.Events.ERROR, (_, data) => {
                // Нефатальные события (например, bufferSeekOverHole) Hls.js лечит сам
                if (!data.fatal) return;

                if (data.type === Hls.ErrorTypes.MEDIA_ERROR) {
                    hls.recoverMediaError();
                    return;
                }

                this.callbacks?.onError?.(`Ошибка потока: ${data.details}`);
                hls.destroy();
            });

            this.hls = hls;
            return;
        }
    }

    async play() {
        const audio = this.ensureAudio();
        if (!audio) return;
        if (!this.currentSrc) {
            console.warn("[AudioEngine] play() вызван до load()");
            return;
        }
        this.pendingPlay = true;
        try {
            await audio.play();
            this.pendingPlay = false;
        } catch (err) {
            console.error("[AudioEngine] play() rejected:", err);
            this.callbacks?.onPlayStateChange(false);
        }
    }

    pause() {
        this.pendingPlay = false;
        this.audio?.pause();
    }

    togglePlay() {
        if (!this.audio) return;
        if (this.audio.paused) {
            void this.play();
        } else {
            this.pause();
        }
    }

    seek(positionSec: number) {
        const audio = this.audio;
        if (!audio) return;
        const max = Number.isFinite(audio.duration) ? audio.duration : positionSec;
        const clamped = Math.max(0, Math.min(positionSec, max));
        audio.currentTime = clamped;
        this.callbacks?.onTick(clamped);
    }

    setRate(rate: number) {
        this.playbackRate = rate;
        if (this.audio) {
            this.audio.playbackRate = rate;
        }
    }

    setVolume(volume: number) {
        this.volume = Math.max(0, Math.min(1, volume));
        if (this.audio) {
            this.audio.volume = this.volume;
        }
    }

    position(): number {
        return this.audio?.currentTime ?? 0;
    }

    private startTick() {
        if (this.raf !== null) return;
        const loop = () => {
            if (this.audio && !this.audio.paused) {
                this.callbacks?.onTick(this.audio.currentTime);
                this.raf = requestAnimationFrame(loop);
            } else {
                this.raf = null;
            }
        };
        this.raf = requestAnimationFrame(loop);
    }

    private stopTick() {
        if (this.raf !== null) {
            cancelAnimationFrame(this.raf);
            this.raf = null;
        }
    }

    private destroyHls() {
        this.stopTick();
        if (this.hls) {
            this.hls.destroy();
            this.hls = null;
        }
        if (this.audio) {
            this.audio.pause();
            this.audio.removeAttribute("src");
            this.audio.load();
        }
        this.currentSrc = null;
        this.bearerToken = null;
        this.pendingPlay = false;
    }

    dispose() {
        this.destroyHls();
        this.callbacks = null;
    }
}

export const audioEngine = new AudioEngine();
