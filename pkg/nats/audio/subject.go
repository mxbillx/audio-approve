// Package audio — контракт NATS-домена аудио: сабжекты и имена
// JetStream-стримов, payload-ы событий и задач, функции публикации. Все
// имена собраны здесь, чтобы продюсер и консьюмеры не расходились
// строковыми литералами.
package audio

// Сабжекты очереди задач: transcoder публикует задачи на нарезку,
// воркеры разбирают их pull-консьюмером.
const (
	// JobsSubject — subject очереди задач на нарезку.
	JobsSubject = "audio.jobs"
	// JobsStream — JetStream-стрим очереди задач.
	JobsStream = "AUDIO_JOBS"
)

// Сабжекты событий жизненного цикла аудио: transcoder публикует,
// консьюмеры (например, Notification Service) читают.
const (
	// EventsSubject — subject событий жизненного цикла аудио.
	EventsSubject = "audio.events"
	// EventsStream — JetStream-стрим событий.
	EventsStream = "AUDIO_EVENTS"
)
