import { cn } from "@/shared/lib/cn";

type SectionHeadingProps = {
  eyebrow: string;
  title: string;
  text?: string;
  className?: string;
};

// SectionHeading — шапка секции: надзаголовок моноширинным, заголовок, пояснение.
export function SectionHeading({ eyebrow, title, text, className }: SectionHeadingProps) {
  return (
    <div className={cn("max-w-2xl", className)}>
      <p className="font-mono text-sm text-accent">{eyebrow}</p>
      <h2 className="mt-4 font-display text-3xl font-semibold leading-tight tracking-tight text-balance sm:text-[40px]">
        {title}
      </h2>
      {text && <p className="mt-5 text-lg leading-relaxed text-muted">{text}</p>}
    </div>
  );
}
