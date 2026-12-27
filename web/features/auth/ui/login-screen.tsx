"use client";

import { useEffect } from "react";
import { RoomsScreen } from "@/features/rooms/ui/rooms-screen";
import { logout } from "../api/requests";
import { restoreSession, signOut, useSession } from "../model/session";
import { useLoginFlow } from "../model/use-login-flow";
import { AuthCard } from "./auth-card";
import { CodeStep } from "./code-step";
import { EmailStep } from "./email-step";

export function LoginScreen() {
  const session = useSession();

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
    return <RoomsScreen user={session.user} onLogout={handleLogout} />;
  }

  // Монтируется только для неавторизованного пользователя:
  // при входе размонтируется, при выходе создаётся заново с чистым state.
  return <LoginForm />;
}

function LoginForm() {
  const flow = useLoginFlow();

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
