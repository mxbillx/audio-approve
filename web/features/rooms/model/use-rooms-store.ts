import { create } from "zustand";
import type { CreateRoomRequest, Room, RoomDetail } from "../api/contracts";
import { createRoom, getRoom, listRooms } from "../api/requests";
import { mapRoomError } from "./errors";

export type RoomsView =
    | { name: "list" }
    | { name: "create" }
    | { name: "detail"; roomId: string };

interface RoomsState {
    view: RoomsView;
    rooms: Room[];
    isLoadingList: boolean;
    activeRoom: RoomDetail | null;
    isLoadingDetail: boolean;
    isSubmitting: boolean;
    error: string | null;

    fetchRooms: () => Promise<void>;
    openList: () => void;
    openCreate: () => void;
    openRoom: (roomId: string) => Promise<void>;
    submitCreate: (payload: CreateRoomRequest) => Promise<void>;
    clearError: () => void;
}

export const useRoomsStore = create<RoomsState>((set, get) => ({
    view: { name: "list" },
    rooms: [],
    isLoadingList: true,
    activeRoom: null,
    isLoadingDetail: false,
    isSubmitting: false,
    error: null,

    fetchRooms: async () => {
        set({ isLoadingList: true, error: null });
        try {
            const data = await listRooms();
            set({ rooms: data ?? [] });
        } catch (err) {
            set({ error: mapRoomError(err) });
        } finally {
            set({ isLoadingList: false });
        }
    },

    openList: () => {
        set({
            error: null,
            activeRoom: null,
            view: { name: "list" },
        });
        void get().fetchRooms();
    },

    openCreate: () => {
        set({
            error: null,
            view: { name: "create" },
        });
    },

    openRoom: async (roomId: string) => {
        set({
            error: null,
            activeRoom: null,
            view: { name: "detail", roomId },
            isLoadingDetail: true,
        });
        try {
            const detail = await getRoom(roomId);
            // Игнорируем ответ, если пользователь уже перешёл на другой экран или комнату
            const currentView = get().view;
            if (currentView.name === "detail" && currentView.roomId === roomId) {
                set({ activeRoom: detail });
            }
        } catch (err) {
            set({ error: mapRoomError(err) });
        } finally {
            set({ isLoadingDetail: false });
        }
    },

    submitCreate: async (payload: CreateRoomRequest) => {
        set({ error: null, isSubmitting: true });
        try {
            const created = await createRoom(payload);
            set((state) => ({ rooms: [created, ...state.rooms] }));
            await get().openRoom(created.id);
        } catch (err) {
            set({ error: mapRoomError(err) });
        } finally {
            set({ isSubmitting: false });
        }
    },

    clearError: () => set({ error: null }),
}));
