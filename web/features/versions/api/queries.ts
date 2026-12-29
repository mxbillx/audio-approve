import { useState } from "react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { roomKeys } from "@/features/rooms/api/queries";
import type { UpdateVersionRequest } from "./contracts";
import {
    confirmVersionUpload,
    deleteVersion,
    getVersionDownloadLink,
    requestVersionUploadUrl,
    updateVersion,
    uploadAudioToS3,
} from "./requests";

export type UploadVersionParams = {
    file: File;
    displayName?: string;
};

export function useUploadVersionMutation(roomId: string) {
    const queryClient = useQueryClient();
    const [progress, setProgress] = useState(0);

    const mutation = useMutation({
        mutationFn: async ({ file, displayName }: UploadVersionParams) => {
            setProgress(0);

            // 1. Получаем presigned URL и X-Transcode-Token
            const { upload_url, transcode_token } = await requestVersionUploadUrl(roomId, {
                file_name: file.name,
                file_size_bytes: file.size,
                ...(displayName?.trim() ? { display_name: displayName.trim() } : {}),
            });

            // 2. Грузим файл напрямую в S3
            await uploadAudioToS3(upload_url, file, setProgress);

            // 3. Подтверждаем загрузку и ставим задачу на транскодирование
            return confirmVersionUpload(roomId, transcode_token);
        },
        onSuccess: () => {
            setProgress(0);
            void queryClient.invalidateQueries({ queryKey: roomKeys.detail(roomId) });
            void queryClient.invalidateQueries({ queryKey: ["subscriptions"] });
        },
        onError: () => {
            setProgress(0);
        },
    });

    return { ...mutation, progress };
}

export function useUpdateVersionMutation(roomId: string) {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: ({
            versionId,
            body,
        }: {
            versionId: string;
            body: UpdateVersionRequest;
        }) => updateVersion(roomId, versionId, body),
        onSuccess: () => {
            void queryClient.invalidateQueries({ queryKey: roomKeys.detail(roomId) });
        },
    });
}

export function useDeleteVersionMutation(roomId: string) {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: (versionId: string) => deleteVersion(roomId, versionId),
        onSuccess: () => {
            void queryClient.invalidateQueries({ queryKey: roomKeys.detail(roomId) });
            void queryClient.invalidateQueries({ queryKey: ["subscriptions"] });
        },
    });
}

export function useDownloadVersionMutation() {
    return useMutation({
        mutationFn: (versionId: string) => getVersionDownloadLink(versionId),
    });
}

