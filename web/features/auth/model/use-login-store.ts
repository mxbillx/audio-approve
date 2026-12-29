"use client";

import { create } from "zustand";

export type LoginStep = "email" | "code";

interface LoginStore {
  step: LoginStep;
  email: string;
  code: string;
  error: string | null;
  resendAt: number;
  resendIn: number;

  setEmail: (value: string) => void;
  setCode: (value: string) => void;
  setError: (error: string | null) => void;
  goToCodeStep: (resendAfterSec: number) => void;
  startCooldown: (resendAfterSec: number) => void;
  backToEmail: () => void;
  reset: () => void;
}

let timerId: ReturnType<typeof setInterval> | null = null;

function stopTimer() {
  if (timerId !== null) {
    clearInterval(timerId);
    timerId = null;
  }
}

export const useLoginStore = create<LoginStore>((set, get) => {
  const startTimer = (seconds: number) => {
    stopTimer();
    const target = Date.now() + seconds * 1000;
    set({ resendAt: target, resendIn: seconds });

    if (seconds <= 0) return;

    timerId = setInterval(() => {
      const left = Math.max(0, Math.ceil((get().resendAt - Date.now()) / 1000));
      if (left !== get().resendIn) {
        set({ resendIn: left });
      }
      if (left <= 0) {
        stopTimer();
      }
    }, 250);
  };

  return {
    step: "email",
    email: "",
    code: "",
    error: null,
    resendAt: 0,
    resendIn: 0,

    setEmail: (value) => set({ email: value, error: null }),
    setCode: (value) => set({ code: value, error: null }),
    setError: (error) => set({ error }),

    goToCodeStep: (resendAfterSec) => {
      set({ step: "code", code: "", error: null });
      startTimer(resendAfterSec);
    },

    startCooldown: (resendAfterSec) => {
      startTimer(resendAfterSec);
    },

    backToEmail: () =>
      set({
        step: "email",
        code: "",
        error: null,
      }),

    reset: () => {
      stopTimer();
      set({
        step: "email",
        email: "",
        code: "",
        error: null,
        resendAt: 0,
        resendIn: 0,
      });
    },
  };
});
