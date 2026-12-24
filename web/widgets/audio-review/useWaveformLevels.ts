"use client";

import { useEffect, useState } from 'react';
import { WaveformLevelsMap, WaveformUrls } from './waveformTypes';

async function fetchBin(url: string, signal: AbortSignal): Promise<Uint8Array> {
    const res = await fetch(url, { signal });
    if (!res.ok) throw new Error(`Failed to fetch waveform: ${res.status}`);
    const buf = await res.arrayBuffer();
    return new Uint8Array(buf);
}

export function useWaveformLevels(urls: WaveformUrls) {
    const [levels, setLevels] = useState<WaveformLevelsMap>({});
    const [isLoading, setIsLoading] = useState<boolean>(true);

    useEffect(() => {
        const controller = new AbortController();
        const { signal } = controller;
        setLevels({});
        setIsLoading(true);

        const load = async () => {
            try {
                // 1. Сначала мгновенно грузим Level 1 (стартовое окно 30с) и Level 0 (обзор)
                const initialTasks: Promise<void>[] = [];

                if (urls.level1) {
                    initialTasks.push(
                        fetchBin(urls.level1, signal).then((data) => {
                            if (!signal.aborted) {
                                setLevels((prev) => ({ ...prev, level1: { data, pps: 10 } }));
                            }
                        })
                    );
                }

                if (urls.level0) {
                    initialTasks.push(
                        fetchBin(urls.level0, signal).then((data) => {
                            if (!signal.aborted) {
                                setLevels((prev) => ({ ...prev, level0: { data, pps: 2 } }));
                            }
                        })
                    );
                }

                await Promise.allSettled(initialTasks);
                if (!signal.aborted) setIsLoading(false);

                // 2. Следом в фоне докачиваем детальный Level 2 (100 т/сек) для глубокого зума
                if (urls.level2 && !signal.aborted) {
                    const data = await fetchBin(urls.level2, signal);
                    if (!signal.aborted) {
                        setLevels((prev) => ({ ...prev, level2: { data, pps: 100 } }));
                    }
                }
            } catch {
                if (!signal.aborted) setIsLoading(false);
            }
        };

        load();
        return () => controller.abort();
    }, [urls.level0, urls.level1, urls.level2]);

    return { levels, isLoading };
}
