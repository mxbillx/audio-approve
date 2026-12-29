import { AppTheme } from "@/features/settings/model/use-settings-store";
import {
    Sun,
    Feather,
    Disc,
    Leaf,
    Moon,
    Sparkles,
    Flame,
    Radio,
    type LucideIcon,
} from "lucide-react";

export type ThemeMeta = {
    id: AppTheme;
    group: "light" | "dark";
    title: string;
    subtitle: string;
    icon: LucideIcon;
    bg: string;
    accent: string;
};

export const THEMES_META: Record<AppTheme, ThemeMeta> = {
    light: {
        id: "light",
        group: "light",
        title: "Светлая",
        subtitle: "Чистый белый",
        icon: Sun,
        bg: "#FFFFFF",
        accent: "#2349D8",
    },
    warm: {
        id: "warm",
        group: "light",
        title: "Тёплая",
        subtitle: "Тёплая бумага",
        icon: Feather,
        bg: "#FAF7F2",
        accent: "#FFA77A",
    },
    silver: {
        id: "silver",
        group: "light",
        title: "Серебряная",
        subtitle: "Холодный металл",
        icon: Disc,
        bg: "#C2C8D1",
        accent: "#00645C",
    },
    olive: {
        id: "olive",
        group: "light",
        title: "Оливковая",
        subtitle: "Спокойный шалфей",
        icon: Leaf,
        bg: "#EEF1EC",
        accent: "#2F5D3A",
    },
    dark: {
        id: "dark",
        group: "dark",
        title: "Тёмная",
        subtitle: "Ночная студия",
        icon: Moon,
        bg: "#0D0F12",
        accent: "#DDFC74",
    },
    midnight: {
        id: "midnight",
        group: "dark",
        title: "Полночь",
        subtitle: "Студийный индиго",
        icon: Sparkles,
        bg: "#0B1120",
        accent: "#38BDF8",
    },
    noir: {
        id: "noir",
        group: "dark",
        title: "Аналог",
        subtitle: "Ламповый уголь",
        icon: Flame,
        bg: "#12100E",
        accent: "#F59E0B",
    },
    crimson: {
        id: "crimson",
        group: "dark",
        title: "Эфир",
        subtitle: "Ночной рубин",
        icon: Radio,
        bg: "#110F12",
        accent: "#F43F5E",
    },
};

export const LIGHT_THEMES: AppTheme[] = ["light", "warm", "silver", "olive"];
export const DARK_THEMES: AppTheme[] = ["dark", "midnight", "noir", "crimson"];
