import { api } from "@/shared/api/client";
import type {
    UpdateVersionRequest,
    UploadVersionUrlRequest,
    UploadVersionUrlResponse,
    Version,
    VersionDownloadLinkResponse,
} from "./contracts";

export function requestVersionUploadUrl(roomId: string, body: UploadVersionUrlRequest) {
    return api.request<UploadVersionUrlResponse>(
        `/rooms/${encodeURIComponent(roomId)}/versions/upload-url`,
        { method: "POST", body }
    );
}

export function uploadAudioToS3(
    uploadUrl: string,
    file: File,
    onProgress?: (percent: number) => void
): Promise<void> {
    return new Promise((resolve, reject) => {
        const xhr = new XMLHttpRequest();
        xhr.open("PUT", uploadUrl);

        if (file.type) {
            xhr.setRequestHeader("Content-Type", file.type);
        }

        xhr.upload.onprogress = (event) => {
            if (event.lengthComputable && onProgress) {
                onProgress(Math.round((event.loaded / event.total) * 100));
            }
        };

        xhr.onload = () => {
            if (xhr.status >= 200 && xhr.status < 300) {
                resolve();
            } else {
                reject(new Error(`S3 upload failed with status ${xhr.status}`));
            }
        };

        xhr.onerror = () => reject(new Error("network_error"));
        xhr.send(file);
    });
}

export function confirmVersionUpload(roomId: string, transcodeToken: string) {
    return api.request<Version>(`/rooms/${encodeURIComponent(roomId)}/versions`, {
        method: "POST",
        headers: {
            "X-Transcode-Token": transcodeToken,
        },
    });
}

export function updateVersion(
    roomId: string,
    versionId: string,
    body: UpdateVersionRequest
) {
    return api.request<Version>(
        `/rooms/${encodeURIComponent(roomId)}/versions/${encodeURIComponent(versionId)}`,
        { method: "PATCH", body }
    );
}

export function deleteVersion(roomId: string, versionId: string) {
    return api.request<void>(
        `/rooms/${encodeURIComponent(roomId)}/versions/${encodeURIComponent(versionId)}`,
        { method: "DELETE" }
    );
}

export function getVersionDownloadLink(versionId: string) {
    return api.request<VersionDownloadLinkResponse>(
        `/versions/${encodeURIComponent(versionId)}/download`,
        { method: "GET" }
    );
}
