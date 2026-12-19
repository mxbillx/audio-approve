package room

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"path"

	"github.com/mxbillx/audio-approve/pkg/nats"
	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	"github.com/mxbillx/audio-approve/pkg/router"
	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
	transcodetoken "github.com/mxbillx/audio-approve/pkg/token/transcode_token"
	"github.com/mxbillx/audio-approve/pkg/uuid"
	"github.com/mxbillx/audio-approve/services/rooms/internal/core/httputil"
	"github.com/mxbillx/audio-approve/services/rooms/internal/subscription"
)

// VersionHandler — эндпоинты версий аудио. Загрузка и слоты — владельца
// (защищены access-токеном); stream и download — «Public / Auth»: владельцу
// и гостям комнаты, доступ проверяет Access.
type VersionHandler struct {
	rooms    *Repository
	versions *VersionRepository
	subs     *subscription.Repository
	access   *Access
	s3       *pkgstorage.Client
	// transcodeSecret — HMAC-ключ transcode-токенов (TRANSCODE_TOKEN).
	transcodeSecret string
	pub             *nats.Publisher
}

func NewVersionHandler(rooms *Repository, versions *VersionRepository, subs *subscription.Repository, access *Access,
	s3 *pkgstorage.Client, transcodeSecret string, pub *nats.Publisher) *VersionHandler {
	return &VersionHandler{
		rooms:           rooms,
		versions:        versions,
		subs:            subs,
		access:          access,
		s3:              s3,
		transcodeSecret: transcodeSecret,
		pub:             pub,
	}
}

// Register добавляет маршруты фичи в группу API.
func (h *VersionHandler) Register(api *router.Group) {
	api.HandleFunc("POST", "/rooms/{room_id}/versions/upload-url", h.uploadURL)
	api.HandleFunc("POST", "/rooms/{room_id}/versions", h.confirm)
	api.HandleFunc("PATCH", "/rooms/{room_id}/versions/{version_id}", h.update)
	api.HandleFunc("DELETE", "/rooms/{room_id}/versions/{version_id}", h.delete)
	api.Optional("GET", "/versions/{version_id}/stream", h.stream)
	// {file} — то, что плеер запрашивает из плейлиста: сам плейлист, init.mp4, сегмент.
	api.Optional("GET", "/versions/{version_id}/stream/{file}", h.streamFile)
	api.Optional("GET", "/versions/{version_id}/download", h.download)
}

// uploadURLRequest — тело POST /api/v1/rooms/{room_id}/versions/upload-url.
type uploadURLRequest struct {
	// FileName — имя файла клиента: из него берутся расширение ключа в S3 и,
	// если display_name не задан, имя версии.
	FileName      string `json:"file_name"`
	FileSizeBytes int64  `json:"file_size_bytes"`
	DisplayName   string `json:"display_name"`
}

// uploadURLResponse — тело ответа upload-url.
type uploadURLResponse struct {
	AudioID string `json:"audio_id"`
	// UploadURL — куда клиент кладёт файл (presigned PUT URL).
	UploadURL string `json:"upload_url"`
	// TranscodeToken — чем он подтвердит загрузку (заголовок X-Transcode-Token).
	TranscodeToken string `json:"transcode_token"`
	ExpiresIn      int    `json:"expires_in"`
}

// uploadURL проверяет лимиты тарифа и выдаёт клиенту ссылку на загрузку
// оригинала в S3 и transcode-токен. Лимиты здесь — предварительная проверка
// (файла ещё нет); обязательная проходит в Confirm, где версия создаётся.
func (h *VersionHandler) uploadURL(w http.ResponseWriter, r *http.Request) {
	userID, ok := ownerID(w, r)
	if !ok {
		return
	}
	rm, ok := Owned(w, r, h.rooms, userID)
	if !ok {
		return
	}
	if rm.AccessStatus == StatusFrozen {
		httputil.Error(w, http.StatusForbidden, "room_frozen")
		return
	}

	var req uploadURLRequest
	if !httputil.Decode(w, r, &req) {
		return
	}
	ext, ok := fileExt(req.FileName)
	if !ok || req.FileSizeBytes <= 0 {
		httputil.Error(w, http.StatusBadRequest, "invalid_file")
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = req.FileName[:len(req.FileName)-len(ext)]
	}
	displayName, err := NormalizeName(req.DisplayName, MaxDisplayNameLen)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid_display_name")
		return
	}

	sub, err := h.subs.Ensure(r.Context(), userID)
	if err != nil {
		fail(w, r, err)
		return
	}
	switch {
	case sub.PlanTier == subscription.TierFree && sub.TotalUploadsUsed >= subscription.MaxUploads:
		httputil.Error(w, http.StatusForbidden, "upload_limit_reached")
		return
	case req.FileSizeBytes > sub.MaxFileSizeBytes:
		httputil.Error(w, http.StatusRequestEntityTooLarge, "file_too_large")
		return
	}
	used, err := subscription.StorageUsed(r.Context(), h.rooms.pool, userID)
	if err != nil {
		fail(w, r, err)
		return
	}
	switch {
	case used+req.FileSizeBytes > sub.MaxStorageBytes:
		httputil.Error(w, http.StatusForbidden, "storage_limit_reached")
		return
	}
	live, err := h.versions.CountLive(r.Context(), rm.ID)
	if err != nil {
		fail(w, r, err)
		return
	}
	if live >= versionLimit(sub) {
		httputil.Error(w, http.StatusForbidden, "version_limit_reached")
		return
	}

	audioID := uuid.NewV7()
	originalKey := audio.OriginalKey(audioID, ext)
	uploadURL, err := presignPutURL(r.Context(), h.s3, originalKey)
	if err != nil {
		fail(w, r, err)
		return
	}
	// Токен связывает подтверждение загрузки с этой ссылкой: id версии, ключ
	// файла и лимиты, действовавшие при проверке.
	token, err := transcodetoken.Generate(h.transcodeSecret, transcodetoken.Claims{
		UserID:         userID,
		RoomID:         rm.ID,
		AudioID:        audioID,
		S3OriginalKey:  originalKey,
		DisplayName:    displayName,
		MaxUploadBytes: sub.MaxFileSizeBytes,
		MaxDurationSec: float64(sub.MaxAudioDurationMS) / 1000,
	})
	if err != nil {
		fail(w, r, err)
		return
	}

	httputil.JSON(w, http.StatusOK, uploadURLResponse{
		AudioID:        audioID,
		UploadURL:      uploadURL,
		TranscodeToken: token,
		ExpiresIn:      int(transcodetoken.TTL.Seconds()),
	})
}

// confirm: проверка transcode-токена -> файл в S3 и его размер -> создание
// версии -> задача на нарезку. Повтор запроса с тем же токеном (клиент
// ретраит после сбоя) версию не дублирует и загрузку не списывает.
func (h *VersionHandler) confirm(w http.ResponseWriter, r *http.Request) {
	userID, ok := ownerID(w, r)
	if !ok {
		return
	}
	roomID, ok := httputil.UUIDParam(w, r, "room_id")
	if !ok {
		return
	}

	raw := r.Header.Get(transcodetoken.Header)
	if raw == "" {
		httputil.Error(w, http.StatusBadRequest, "transcode_token_required")
		return
	}
	tc, err := transcodetoken.Parse(raw, h.transcodeSecret)
	if err != nil {
		httputil.Error(w, http.StatusUnauthorized, "invalid_transcode_token")
		return
	}
	if tc.UserID != userID || tc.RoomID != roomID {
		httputil.Error(w, http.StatusForbidden, "forbidden")
		return
	}

	existing, err := h.versions.Get(r.Context(), tc.AudioID)
	switch {
	case err == nil:
		// Версия уже создана. Задача ставится только пока версия ждёт воркера:
		// первая попытка могла не донести её до NATS.
		if existing.ProcessingStatus == StatusPending {
			if err := h.enqueueTranscode(r.Context(), existing, tc); err != nil {
				fail(w, r, err)
				return
			}
		}
		httputil.JSON(w, http.StatusOK, NewVersionResponse(existing))
		return
	case !errors.Is(err, ErrNotFoundVersion):
		fail(w, r, err)
		return
	}

	size, err := objectSize(r.Context(), h.s3, tc.S3OriginalKey)
	switch {
	case errors.Is(err, errObjectMissing):
		httputil.Error(w, http.StatusBadRequest, "file_not_uploaded")
		return
	case err != nil:
		fail(w, r, err)
		return
	case size > tc.MaxUploadBytes:
		// Клиент заявил меньше, чем положил в хранилище. Файл отвергнут — убираем.
		publishFileDelete(r.Context(), h.pub, audio.FileDeleteJob{
			UserID: tc.UserID, RoomID: tc.RoomID,
			Files: []audio.File{{S3OriginalKey: tc.S3OriginalKey}},
		})
		httputil.Error(w, http.StatusRequestEntityTooLarge, "file_too_large")
		return
	}

	v, err := h.versions.Confirm(r.Context(), ConfirmInput{
		UserID:        tc.UserID,
		RoomID:        tc.RoomID,
		AudioID:       tc.AudioID,
		S3OriginalKey: tc.S3OriginalKey,
		DisplayName:   tc.DisplayName,
		FileSizeBytes: size,
	})
	if err != nil {
		h.confirmError(w, r, err, tc)
		return
	}
	if err := h.enqueueTranscode(r.Context(), v, tc); err != nil {
		fail(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusCreated, NewVersionResponse(v))
}

// enqueueTranscode ставит задачу на нарезку: воркер проверит файл по лимитам
// токена и пришлёт событие audio.events, по нему версия станет ready или failed.
func (h *VersionHandler) enqueueTranscode(ctx context.Context, v Version, tc *transcodetoken.Claims) error {
	job := audio.TranscodeJob{
		JobID:          uuid.NewV7(),
		UserID:         tc.UserID,
		RoomID:         v.RoomID,
		AudioID:        v.ID,
		S3OriginalKey:  v.S3OriginalKey,
		S3StreamPrefix: audio.StreamPrefix(v.ID),
		MaxUploadBytes: tc.MaxUploadBytes,
		MaxDurationSec: tc.MaxDurationSec,
	}
	if err := audio.PublishTranscode(ctx, h.pub, job); err != nil {
		return fmt.Errorf("publish transcode job for %s: %w", v.ID, err)
	}
	return nil
}

// confirmError переводит отказ Confirm в ответ клиенту. Файл к этому моменту
// уже лежит в S3: если версия не создана, он никому не нужен — ставим задачу
// на удаление. Кроме внутреннего сбоя: клиент повторит запрос, файл ещё нужен.
func (h *VersionHandler) confirmError(w http.ResponseWriter, r *http.Request, err error, tc *transcodetoken.Claims) {
	var status int
	code := ""
	switch {
	case errors.Is(err, ErrNotFound):
		status, code = http.StatusNotFound, "room_not_found"
	case errors.Is(err, ErrFrozen):
		status, code = http.StatusForbidden, "room_frozen"
	case errors.Is(err, ErrUploadLimit):
		status, code = http.StatusForbidden, "upload_limit_reached"
	case errors.Is(err, ErrStorageLimit):
		status, code = http.StatusForbidden, "storage_limit_reached"
	case errors.Is(err, ErrVersionLimit):
		status, code = http.StatusForbidden, "version_limit_reached"
	case errors.Is(err, ErrFileSize):
		status, code = http.StatusRequestEntityTooLarge, "file_too_large"
	case errors.Is(err, ErrAlreadyExists):
		status, code = http.StatusConflict, "version_exists"
	default:
		fail(w, r, err)
		return
	}
	if status != http.StatusConflict {
		publishFileDelete(r.Context(), h.pub, audio.FileDeleteJob{
			UserID: tc.UserID, RoomID: tc.RoomID,
			Files: []audio.File{{S3OriginalKey: tc.S3OriginalKey}},
		})
	}
	httputil.Error(w, status, code)
}

// versionUpdateRequest — тело PATCH /api/v1/rooms/{room_id}/versions/{version_id}.
type versionUpdateRequest struct {
	DisplayName *string `json:"display_name"`
	SlotLabel   *string `json:"slot_label"` // новый слот ("B"); если занят, версии меняются местами
	// AllowDownload — разрешить гостям скачивать оригинал (по умолчанию запрещено).
	AllowDownload *bool `json:"allow_download"`
}

// update меняет настройки версии: имя, слот и разрешение на скачивание.
func (h *VersionHandler) update(w http.ResponseWriter, r *http.Request) {
	userID, ok := ownerID(w, r)
	if !ok {
		return
	}
	rm, ok := Owned(w, r, h.rooms, userID)
	if !ok {
		return
	}
	versionID, ok := httputil.UUIDParam(w, r, "version_id")
	if !ok {
		return
	}

	var req versionUpdateRequest
	if !httputil.Decode(w, r, &req) {
		return
	}
	if req.DisplayName == nil && req.SlotLabel == nil && req.AllowDownload == nil {
		httputil.Error(w, http.StatusBadRequest, "empty_patch")
		return
	}
	patch := VersionPatch{AllowDownload: req.AllowDownload}
	if req.DisplayName != nil {
		name, err := NormalizeName(*req.DisplayName, MaxDisplayNameLen)
		if err != nil {
			httputil.Error(w, http.StatusBadRequest, "invalid_display_name")
			return
		}
		patch.DisplayName = &name
	}
	if req.SlotLabel != nil {
		sub, err := h.subs.Ensure(r.Context(), userID)
		if err != nil {
			fail(w, r, err)
			return
		}
		// Слот за пределами лимита тарифа не выдаём: на Free только A и B.
		if SlotPosition(*req.SlotLabel) == 0 || SlotPosition(*req.SlotLabel) > versionLimit(sub) {
			httputil.Error(w, http.StatusBadRequest, "invalid_slot")
			return
		}
		patch.SlotLabel = req.SlotLabel
	}

	v, err := h.versions.Update(r.Context(), rm.ID, versionID, patch)
	if err != nil {
		if errors.Is(err, ErrNotFoundVersion) {
			httputil.Error(w, http.StatusNotFound, "version_not_found")
			return
		}
		fail(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, NewVersionResponse(v))
}

// delete мягко удаляет версию и ставит transcoder-у задачу убрать её файлы
// из S3. На Free освободившееся место может хватить на замороженную версию —
// пересчитываем заморозку.
func (h *VersionHandler) delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := ownerID(w, r)
	if !ok {
		return
	}
	rm, ok := Owned(w, r, h.rooms, userID)
	if !ok {
		return
	}
	versionID, ok := httputil.UUIDParam(w, r, "version_id")
	if !ok {
		return
	}

	v, err := h.versions.SoftDelete(r.Context(), rm.ID, versionID)
	if err != nil {
		if errors.Is(err, ErrNotFoundVersion) {
			httputil.Error(w, http.StatusNotFound, "version_not_found")
			return
		}
		fail(w, r, err)
		return
	}
	publishFileDelete(r.Context(), h.pub, audio.FileDeleteJob{
		UserID: userID, RoomID: rm.ID,
		Files: []audio.File{{S3OriginalKey: v.S3OriginalKey, S3StreamPrefix: audio.StreamPrefix(v.ID)}},
	})

	sub, err := h.subs.Ensure(r.Context(), userID)
	if err != nil {
		fail(w, r, err)
		return
	}
	if sub.PlanTier == subscription.TierFree {
		if err := h.subs.RefitFree(r.Context(), userID); err != nil {
			log.Printf("rooms: refit free versions for user %s: %v", userID, err)
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// linkResponse — тело ответа download: временная ссылка на файл.
type linkResponse struct {
	URL       string `json:"url"`
	ExpiresIn int    `json:"expires_in"`
}

// streamResponse — тело ответа stream.
type streamResponse struct {
	// URL — адрес плейлиста на стороне сервиса, путь от корня API. Файлы
	// нарезки в плейлисте — относительные адреса, плеер разрешает их
	// относительно плейлиста, то есть на stream/{file}: сервис проверяет
	// доступ к каждому файлу и перенаправляет на подписанную ссылку S3
	// (см. streamFile).
	URL string `json:"url"`
}

// stream отвечает адресом, который отдаётся плееру: плейлист, ведущий за
// каждым файлом нарезки в сервис. Напрямую из S3 файлы без подписи не получить.
func (h *VersionHandler) stream(w http.ResponseWriter, r *http.Request) {
	v, _, ok := h.playable(w, r)
	if !ok {
		return
	}
	// Адрес плейлиста — путь этого же маршрута плюс имя файла из S3.
	httputil.JSON(w, http.StatusOK, streamResponse{URL: r.URL.Path + "/" + path.Base(*v.S3StreamKey)})
}

// streamFile отдаёт то, что плеер запрашивает по адресам из плейлиста: сам
// плейлист — как он лежит в S3, init.mp4 и сегменты — редиректом на
// подписанную ссылку S3. Так доступ проверяется перед каждым файлом (смена
// пароля и заморозка действуют сразу), а подписи сегментов заранее не раздаются.
func (h *VersionHandler) streamFile(w http.ResponseWriter, r *http.Request) {
	v, _, ok := h.playable(w, r)
	if !ok {
		return
	}
	name := r.PathValue("file")
	if !fileName.MatchString(name) {
		httputil.Error(w, http.StatusBadRequest, "invalid_file")
		return
	}
	if name == path.Base(*v.S3StreamKey) {
		manifest, err := streamManifest(r.Context(), h.s3, v)
		if err != nil {
			fail(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		_, _ = w.Write(manifest)
		return
	}
	// Файлы нарезки лежат рядом с плейлистом — так на них ссылаются адреса в нём.
	url, err := presignGetURL(r.Context(), h.s3, path.Join(path.Dir(*v.S3StreamKey), name), "")
	if err != nil {
		fail(w, r, err)
		return
	}
	http.Redirect(w, r, url, http.StatusFound)
}

// download выдаёт presigned GET URL на оригинал. Скачивание по умолчанию
// закрыто: оригинал отдаётся владельцу всегда, гостям — только тех версий,
// где он это разрешил (allow_download).
func (h *VersionHandler) download(w http.ResponseWriter, r *http.Request) {
	v, rm, ok := h.viewable(w, r)
	if !ok {
		return
	}
	if versionFrozen(w, v) {
		return
	}
	if !v.AllowDownload && !h.access.IsOwner(r, rm) {
		httputil.Error(w, http.StatusForbidden, "download_disabled")
		return
	}

	url, err := presignGetURL(r.Context(), h.s3, v.S3OriginalKey, downloadName(v))
	if err != nil {
		fail(w, r, err)
		return
	}
	httputil.JSON(w, http.StatusOK, linkResponse{URL: url, ExpiresIn: int(presignGetTTL.Seconds())})
}

// viewable находит версию из {version_id}, проверяет право запроса на её
// комнату (гость проходит только в открытую ему комнату) и что комната не
// заморожена. При отказе сам отвечает и возвращает false.
func (h *VersionHandler) viewable(w http.ResponseWriter, r *http.Request) (Version, Room, bool) {
	versionID, ok := httputil.UUIDParam(w, r, "version_id")
	if !ok {
		return Version{}, Room{}, false
	}
	v, err := h.versions.Get(r.Context(), versionID)
	if err != nil {
		if errors.Is(err, ErrNotFoundVersion) {
			httputil.Error(w, http.StatusNotFound, "version_not_found")
			return Version{}, Room{}, false
		}
		fail(w, r, err)
		return Version{}, Room{}, false
	}
	rm, err := h.rooms.Get(r.Context(), v.RoomID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.Error(w, http.StatusNotFound, "version_not_found")
			return Version{}, Room{}, false
		}
		fail(w, r, err)
		return Version{}, Room{}, false
	}
	if rm.AccessStatus == StatusFrozen {
		frozen(w, "room_frozen")
		return Version{}, Room{}, false
	}
	if !h.access.RequireView(w, r, rm) {
		return Version{}, Room{}, false
	}
	return v, rm, true
}

// playable — версия, которую можно слушать: доступная (viewable), не
// замороженная тарифом и с готовой нарезкой.
func (h *VersionHandler) playable(w http.ResponseWriter, r *http.Request) (Version, Room, bool) {
	v, rm, ok := h.viewable(w, r)
	if !ok {
		return Version{}, Room{}, false
	}
	if versionFrozen(w, v) {
		return Version{}, Room{}, false
	}
	if v.ProcessingStatus != StatusReady || v.S3StreamKey == nil {
		httputil.Error(w, http.StatusConflict, "version_not_ready")
		return Version{}, Room{}, false
	}
	return v, rm, true
}

// versionFrozen отвечает 402 Payment Required, если версия заморожена тарифом:
// файл на месте, но закрыт.
func versionFrozen(w http.ResponseWriter, v Version) bool {
	if v.AccessStatus != StatusFrozen {
		return false
	}
	frozen(w, "version_frozen")
	return true
}

// frozen отвечает 402 Payment Required: файл на месте, но закрыт тарифом.
func frozen(w http.ResponseWriter, code string) {
	httputil.Error(w, http.StatusPaymentRequired, code)
}
