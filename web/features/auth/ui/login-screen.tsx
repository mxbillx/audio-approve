"use client";

// LoginScreen — экран входа: email → код → авторизован. Сам экран тонкий:
// всю логику держит useLoginFlow, состояние сессии — useSession.

import { LogOut } from "lucide-react";
import { Button } from "@/shared/components/button";
import { logout } from "../api/requests";
import { useLoginFlow } from "../model/use-login-flow";
import { restoreSession, signOut, useSession } from "../model/session";
import { AuthCard } from "./auth-card";
import { CodeStep } from "./code-step";
import { EmailStep } from "./email-step";
import { useEffect } from "react";

export function LoginScreen() {
  const session = useSession();
  const flow = useLoginFlow();

  // Страница загрузилась: если есть refresh-cookie — тихо восстанавливаем сессию.
  useEffect(() => {
    void restoreSession();
  }, []);

  const handleLogout = async () => {
    try {
      await logout();
    } finally {
      signOut();
    }
  };

  if (session.status === "authenticated" && session.user) {
    return (
      <AuthCard title="Вы вошли" text="Сессия активна. Это базовое состояние — комнаты будут следующим этапом.">
        <div className="flex flex-col gap-5">
          <div className="rounded-[10px] border border-white/10 bg-bg px-4 py-3 font-mono text-sm tabular-nums">
            <p className="text-faint">id</p>
            <p className="text-ink">{session.user.id}</p>
            <p className="mt-2 text-faint">email</p>
            <p className="text-ink">{session.user.email}</p>
            <p className="mt-2 text-faint">role</p>
            <p className="text-ink">{session.user.role}</p>
          </div>
          <Button variant="ghost" onClick={handleLogout} className="w-full">
            <LogOut className="size-4" />
            Выйти
          </Button>
        </div>
      </AuthCard>
    );
  }

  return (
    <AuthCard
      title={flow.step === "email" ? "Вход в аккаунт" : "Введите код"}
      text={
        flow.step === "email"
          ? "Введите почту, чтобы получить код доступа"
          : `Мы отправили 6-значный код на ${flow.email}`
      }
      footer={
        flow.step === "email" && (
          <>
            Нажимая «Получить код», вы принимаете условия сервиса и политику
            конфиденциальности
          </>
        )
      }
    >
      {flow.step === "email" ? (
        <EmailStep
          email={flow.email}
          pending={flow.pending}
          serverError={flow.error}
          onChange={flow.setEmail}
          onSubmit={() => void flow.submitEmail()}
        />
      ) : (
        <CodeStep
          email={flow.email}
          code={flow.code}
          pending={flow.pending}
          error={flow.error}
          resendIn={flow.resendIn}
          onCode={flow.setCode}
          onResend={() => void flow.resend()}
          onBack={flow.back}
        />
      )}
    </AuthCard>
  );
}
