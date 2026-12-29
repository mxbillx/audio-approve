type Props = {
  eyebrow: string;
  title: string;
  text: string;
};

export function SectionHeading({ eyebrow, title, text }: Props) {
  return (
    <div className="max-w-2xl">
      <p className="font-sans text-[11px] font-bold uppercase tracking-[0.08em] text-terracotta">
        {eyebrow}
      </p>
      <h2 className="mt-2 font-sans text-[28px] font-bold leading-[1.12] tracking-tight text-ink sm:text-[36px]">
        {title}
      </h2>
      <p className="mt-3 text-[15px] leading-relaxed text-faint sm:text-[16px]">
        {text}
      </p>
    </div>
  );
}
