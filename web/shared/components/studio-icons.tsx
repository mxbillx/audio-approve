import type { SVGProps } from "react";

type IconProps = SVGProps<SVGSVGElement>;

export function IconArrowRight(props: IconProps) {
    return (
        <svg width="16" height="16" viewBox="0 0 16 16" fill="none" aria-hidden="true" {...props}>
            <path
                d="M3.5 8H12.5M12.5 8L8.5 4M12.5 8L8.5 12"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

export function IconPlay(props: IconProps) {
    return (
        <svg width="14" height="14" viewBox="0 0 14 14" fill="none" aria-hidden="true" {...props}>
            <path d="M4 2.75L11.25 7L4 11.25V2.75Z" fill="currentColor" />
        </svg>
    );
}

export function IconLayers(props: IconProps) {
    return (
        <svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true" {...props}>
            <path
                d="M10 3.25L17 7L10 10.75L3 7L10 3.25Z"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinejoin="round"
            />
            <path
                d="M3 10.25L10 14L17 10.25"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
            <path
                d="M3 13.5L10 17.25L17 13.5"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

export function IconWaveform(props: IconProps) {
    return (
        <svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true" {...props}>
            <path
                d="M2.5 10H4.5M15.5 10H17.5M6.5 6.5V13.5M10 3.5V16.5M13.5 7.5V12.5"
                stroke="currentColor"
                strokeWidth="1.6"
                strokeLinecap="round"
            />
        </svg>
    );
}

export function IconTimecodePin(props: IconProps) {
    return (
        <svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true" {...props}>
            <rect
                x="3"
                y="4"
                width="14"
                height="10"
                rx="3"
                stroke="currentColor"
                strokeWidth="1.5"
            />
            <path
                d="M7.5 14L10 16.75L12.5 14"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
            <circle cx="7.5" cy="9" r="1.1" fill="currentColor" />
            <path
                d="M10.5 9H13.5"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
            />
        </svg>
    );
}

export function IconLock(props: IconProps) {
    return (
        <svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true" {...props}>
            <rect
                x="4.25"
                y="8.75"
                width="11.5"
                height="8"
                rx="2.5"
                stroke="currentColor"
                strokeWidth="1.5"
            />
            <path
                d="M7 8.75V6.5C7 4.84315 8.34315 3.5 10 3.5C11.6569 3.5 13 4.84315 13 6.5V8.75"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
            />
            <circle cx="10" cy="12.75" r="1.1" fill="currentColor" />
        </svg>
    );
}

export function IconShieldStream(props: IconProps) {
    return (
        <svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true" {...props}>
            <path
                d="M10 2.75L16 5.25V9.75C16 13.55 13.44 16.85 10 17.75C6.56 16.85 4 13.55 4 9.75V5.25L10 2.75Z"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinejoin="round"
            />
            <path
                d="M8.5 8.25L12.25 10.25L8.5 12.25V8.25Z"
                fill="currentColor"
            />
        </svg>
    );
}

export function IconGuestPass(props: IconProps) {
    return (
        <svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true" {...props}>
            <circle cx="8.25" cy="7" r="2.75" stroke="currentColor" strokeWidth="1.5" />
            <path
                d="M3.5 15.75C3.5 13.4 5.6 11.75 8.25 11.75C10.9 11.75 13 13.4 13 15.75"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
            />
            <path
                d="M13.5 8.5L15 10L17.5 7.25"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

export function IconKeyHash(props: IconProps) {
    return (
        <svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true" {...props}>
            <circle cx="7" cy="10" r="3.25" stroke="currentColor" strokeWidth="1.5" />
            <path
                d="M10.25 10H17M14.5 10V12.5M17 10V12"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
            />
        </svg>
    );
}

export function IconWatermark(props: IconProps) {
    return (
        <svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true" {...props}>
            <path
                d="M3 10C4.5 7 6.5 7 8 10C9.5 13 11.5 13 13 10C14.5 7 16 7 17 10"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
            />
            <circle cx="10" cy="5" r="1" fill="currentColor" />
            <circle cx="10" cy="15" r="1" fill="currentColor" />
        </svg>
    );
}
