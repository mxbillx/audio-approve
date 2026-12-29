"use client";

import { useRouter } from "next/navigation";
import { ApiError } from "@/shared/api/api-error";
import { routes } from "@/shared/config/routes";
import { useSendCodeMutation, useVerifyCodeMutation } from "../../api/queries";
import { errorMessage } from "../../model/errors";
import { signIn, useSession } from "../../model/session";
import { useLoginStore } from "../../model/use-login-store";
import { AuthCard } from "./component/auth-card";
import { CodeStep } from "./component/code-step";
import { EmailStep } from "./component/email-step";

export function DesktopLoginScreen() {
    const router = useRouter();
    const session = useSession();

    if (session.status === "restoring") {
        return (
            <div className="flex min-h-dvh items-center justify-center bg-bg text-[13px] text-faint">
                Загружаем...
            </div>
        );
    }

    if (session.status === "authenticated" && session.user) {
        if (typeof window !== "undefined") {
            queueMicrotask(() => router.replace(routes.rooms()));
        }
        return (
            <div className="flex min-h-dvh items-center justify-center bg-bg text-[13px] text-faint">
                Переходим в проекты...
            </div>
        );
    }

    return <DesktopLoginForm />;
}

function DesktopLoginForm() {
    const router = useRouter();
    const {
        step,
        email,
        code,
        error,
        resendIn,
        setEmail,
        setCode,
        setError,
        goToCodeStep,
        startCooldown,
        backToEmail,
        reset,
    } = useLoginStore();

    const sendCodeMutation = useSendCodeMutation();
    const verifyCodeMutation = useVerifyCodeMutation();

    const pending = sendCodeMutation.isPending || verifyCodeMutation.isPending;

    const requestCode = async (address: string) => {
        setError(null);
        try {
            return await sendCodeMutation.mutateAsync({ email: address });
        } catch (err) {
            if (err instanceof ApiError && err.code === "cooldown" && err.retryAfter) {
                startCooldown(err.retryAfter);
            }
            setError(errorMessage(err));
            return null;
        }
    };

    const handleSubmitEmail = async () => {
        const normalized = email.trim().toLowerCase();
        setEmail(normalized);
        const res = await requestCode(normalized);
        if (res) {
            goToCodeStep(res.resend_after);
        }
    };

    const handleResend = async () => {
        const res = await requestCode(email);
        if (res) {
            startCooldown(res.resend_after);
        }
    };

    const handleCodeChange = async (next: string) => {
        setCode(next);
        if (next.length !== 6) return;

        try {
            const tokens = await verifyCodeMutation.mutateAsync({ email, code: next });
            await signIn(tokens);
            reset();
            router.replace(routes.rooms());
        } catch (err) {
            setError(errorMessage(err));
            if (err instanceof ApiError && err.code === "code_exhausted") {
                setCode("");
            }
        }
    };

    return (
        <AuthCard
            title={step === "email" ? "Вход в аккаунт" : "Введите код"}
            text={
                step === "email"
                    ? "Введите почту, чтобы получить код доступа"
                    : `Мы отправили 6-значный код на ${email}`
            }
            footer={
                step === "email" && (
                    <>
                        Нажимая «Получить код», вы принимаете условия сервиса и политику
                        конфиденциальности
                    </>
                )
            }
        >
            {step === "email" ? (
                <EmailStep
                    email={email}
                    pending={pending}
                    serverError={error}
                    onChange={setEmail}
                    onSubmit={() => void handleSubmitEmail()}
                />
            ) : (
                <CodeStep
                    email={email}
                    code={code}
                    pending={pending}
                    error={error}
                    resendIn={resendIn}
                    onCode={(next) => void handleCodeChange(next)}
                    onResend={() => void handleResend()}
                    onBack={backToEmail}
                />
            )}
        </AuthCard>
    );
}
