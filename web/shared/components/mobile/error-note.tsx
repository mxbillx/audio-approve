import { TriangleAlert } from "lucide-react";

export function ErrorNote({ text }: { text: string }) {
    return (
        <p
            role="alert"
            className="flex items-start gap-2 rounded-[10px] border border-status-rejected-ink/20 bg-status-rejected-bg px-3 py-2.5 text-[12px] font-medium leading-relaxed text-status-rejected-ink"
        >
            <TriangleAlert className="mt-0.5 size-3.5 shrink-0" />
            <span>{text}</span>
        </p>
    );
}
