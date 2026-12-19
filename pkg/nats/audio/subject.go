// Package audio — контракт NATS-домена аудио: сабжекты и имена
// JetStream-стримов, payload-ы событий и задач, функции публикации, раскладка
// файлов аудио в S3. Все имена собраны здесь, чтобы продюсеры и консьюмеры
// не расходились строковыми литералами.
package audio

// Сабжекты очереди задач: rooms публикует задачи, воркеры transcoder-а
// разбирают их pull-консьюмером. Обе задачи лежат в одном стриме — воркер
// разводит их по subject.
const (
	// TranscodeJobsSubject — задача на нарезку исходника: rooms ставит её
	// после подтверждения загрузки.
	TranscodeJobsSubject = "audio.jobs.transcode"
	// FileDeleteJobsSubject — задача удалить файлы версий из S3.
	FileDeleteJobsSubject = "audio.jobs.file.delete"
	// JobsSubject — шаблон, на который подписан стрим очереди. Задачи лежат
	// на разной глубине (audio.jobs.transcode и audio.jobs.file.delete),
	// поэтому «>», а не «*», который покрывает только один уровень.
	JobsSubject = "audio.jobs.>"
	// JobsStream — JetStream-стрим очереди задач.
	JobsStream = "AUDIO_JOBS"
)

// Сабжекты событий жизненного цикла аудио: transcoder публикует,
// консьюмеры (rooms, в будущем Notification Service) читают.
const (
	// EventsSubject — subject событий жизненного цикла аудио.
	EventsSubject = "audio.events"
	// EventsStream — JetStream-стрим событий.
	EventsStream = "AUDIO_EVENTS"
)
