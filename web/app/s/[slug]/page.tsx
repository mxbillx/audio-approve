import { Suspense } from "react";
import { SharedRoomScreen } from "@/features/shared-room/ui/shared-room-screen";

type PageProps = {
    params: Promise<{ slug: string }>;
};

async function SharedRoomContent({ params }: PageProps) {
    const { slug } = await params;
    return <SharedRoomScreen slug={slug} />;
}

export default function SharedRoomPage({ params }: PageProps) {
    return (
        <Suspense
            fallback={
                <div className="mx-auto flex min-h-[70vh] w-full max-w-2xl items-center justify-center px-4 text-sm text-faint">
                    Загружаем комнату...
                </div>
            }
        >
            <SharedRoomContent params={params} />
        </Suspense>
    );
}
