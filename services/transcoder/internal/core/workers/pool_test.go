package workers

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/mxbillx/audio-approve/pkg/nats/audio"
)

// fakeStream — минимальная реализация jetstream.Stream для проверки
// reconcileMaxDeliveries и handleMaxDeliveriesPayload без живого NATS.
type fakeStream struct {
	jetstream.Stream
	mu      sync.Mutex
	msgs    map[uint64]*jetstream.RawStreamMsg
	state   jetstream.StreamState
	getErr  map[uint64]error
	deleted []uint64
}

func (f *fakeStream) Info(_ context.Context, _ ...jetstream.StreamInfoOpt) (*jetstream.StreamInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	st := f.state
	return &jetstream.StreamInfo{State: st}, nil
}

func (f *fakeStream) GetMsg(_ context.Context, seq uint64, _ ...jetstream.GetMsgOpt) (*jetstream.RawStreamMsg, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err, ok := f.getErr[seq]; ok {
		return nil, err
	}
	msg, ok := f.msgs[seq]
	if !ok {
		return nil, jetstream.ErrMsgNotFound
	}
	return msg, nil
}

func (f *fakeStream) DeleteMsg(_ context.Context, seq uint64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.msgs[seq]; !ok {
		return jetstream.ErrMsgNotFound
	}
	delete(f.msgs, seq)
	f.deleted = append(f.deleted, seq)
	return nil
}

func mustJobPayload(t *testing.T, audioID string) []byte {
	t.Helper()
	data, err := json.Marshal(audio.TranscodeJob{
		JobID:          "job-" + audioID,
		UserID:         "user-1",
		RoomID:         "room-1",
		AudioID:        audioID,
		S3OriginalKey:  "audio-original/" + audioID + ".wav",
		S3StreamPrefix: "audio-stream/" + audioID,
		MaxUploadBytes: 50 << 20,
		MaxDurationSec: 300,
	})
	if err != nil {
		t.Fatalf("marshal job: %v", err)
	}
	return data
}

func mustDeleteJobPayload(t *testing.T) []byte {
	t.Helper()
	data, err := json.Marshal(audio.FileDeleteJob{
		JobID: "delete-1",
		Files: []audio.File{{S3OriginalKey: "audio-original/a-1.wav", S3StreamPrefix: "audio-stream/a-1"}},
	})
	if err != nil {
		t.Fatalf("marshal delete job: %v", err)
	}
	return data
}

func mustAdvisoryPayload(t *testing.T, streamSeq uint64) []byte {
	t.Helper()
	data, err := json.Marshal(maxDeliveriesAdvisory{
		Stream:    audio.JobsStream,
		Consumer:  jobsDurable,
		StreamSeq: streamSeq,
	})
	if err != nil {
		t.Fatalf("marshal advisory: %v", err)
	}
	return data
}

func TestReconcileMaxDeliveries(t *testing.T) {
	t.Run("дочитывает пропущенный advisory, шлёт fail и чистит оба стрима", func(t *testing.T) {
		jobs := &fakeStream{
			msgs: map[uint64]*jetstream.RawStreamMsg{
				42: {Subject: audio.TranscodeJobsSubject, Data: mustJobPayload(t, "audio-42")},
			},
		}
		advs := &fakeStream{
			msgs: map[uint64]*jetstream.RawStreamMsg{
				7: {Data: mustAdvisoryPayload(t, 42)},
			},
			state: jetstream.StreamState{Msgs: 1, FirstSeq: 7, LastSeq: 7},
		}

		var failed []string
		err := reconcileMaxDeliveries(context.Background(), advs, jobs, func(job audio.TranscodeJob) {
			failed = append(failed, job.AudioID)
		})
		if err != nil {
			t.Fatalf("reconcileMaxDeliveries: %v", err)
		}
		if len(failed) != 1 || failed[0] != "audio-42" {
			t.Fatalf("failed = %v, want [audio-42]", failed)
		}
		if len(jobs.deleted) != 1 || jobs.deleted[0] != 42 {
			t.Errorf("jobs.deleted = %v, want [42]", jobs.deleted)
		}
		if len(advs.deleted) != 1 || advs.deleted[0] != 7 {
			t.Errorf("advs.deleted = %v, want [7]", advs.deleted)
		}
	})

	t.Run("уже удалённое задание не шлёт дубль audio.failed, но чистит advisory", func(t *testing.T) {
		jobs := &fakeStream{msgs: map[uint64]*jetstream.RawStreamMsg{}}
		advs := &fakeStream{
			msgs: map[uint64]*jetstream.RawStreamMsg{
				8: {Data: mustAdvisoryPayload(t, 42)},
			},
			state: jetstream.StreamState{Msgs: 1, FirstSeq: 8, LastSeq: 8},
		}

		called := 0
		err := reconcileMaxDeliveries(context.Background(), advs, jobs, func(audio.TranscodeJob) {
			called++
		})
		if err != nil {
			t.Fatalf("reconcileMaxDeliveries: %v", err)
		}
		if called != 0 {
			t.Errorf("onExhausted called %d times, want 0", called)
		}
		if len(advs.deleted) != 1 || advs.deleted[0] != 8 {
			t.Errorf("advs.deleted = %v, want [8]", advs.deleted)
		}
	})

	t.Run("при временной ошибке чтения AUDIO_JOBS не удаляет advisory", func(t *testing.T) {
		jobs := &fakeStream{
			msgs:   map[uint64]*jetstream.RawStreamMsg{},
			getErr: map[uint64]error{42: errors.New("temporary timeout")},
		}
		advs := &fakeStream{
			msgs: map[uint64]*jetstream.RawStreamMsg{
				9: {Data: mustAdvisoryPayload(t, 42)},
			},
			state: jetstream.StreamState{Msgs: 1, FirstSeq: 9, LastSeq: 9},
		}

		err := reconcileMaxDeliveries(context.Background(), advs, jobs, func(audio.TranscodeJob) {
			t.Error("onExhausted should not be called on transient error")
		})
		if err != nil {
			t.Fatalf("reconcileMaxDeliveries: %v", err)
		}
		if len(advs.deleted) != 0 {
			t.Errorf("advs.deleted = %v, want empty", advs.deleted)
		}
	})

	t.Run("исчерпанная задача на удаление чистит оба стрима без audio.failed", func(t *testing.T) {
		jobs := &fakeStream{
			msgs: map[uint64]*jetstream.RawStreamMsg{
				43: {Subject: audio.FileDeleteJobsSubject, Data: mustDeleteJobPayload(t)},
			},
		}
		advs := &fakeStream{
			msgs: map[uint64]*jetstream.RawStreamMsg{
				10: {Data: mustAdvisoryPayload(t, 43)},
			},
			state: jetstream.StreamState{Msgs: 1, FirstSeq: 10, LastSeq: 10},
		}

		err := reconcileMaxDeliveries(context.Background(), advs, jobs, func(audio.TranscodeJob) {
			t.Error("a file delete job must not publish audio.failed")
		})
		if err != nil {
			t.Fatalf("reconcileMaxDeliveries: %v", err)
		}
		if len(jobs.deleted) != 1 || jobs.deleted[0] != 43 {
			t.Errorf("jobs.deleted = %v, want [43]", jobs.deleted)
		}
		if len(advs.deleted) != 1 || advs.deleted[0] != 10 {
			t.Errorf("advs.deleted = %v, want [10]", advs.deleted)
		}
	})
}

// fakeMsg — заглушка jetstream.Msg для проверки Nak/DoubleAck при Stop.
type fakeMsg struct {
	jetstream.Msg
	mu     sync.Mutex
	data   []byte
	acked  bool
	nakked bool
	termed bool
}

func (m *fakeMsg) Data() []byte { return m.data }

func (m *fakeMsg) DoubleAck(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.acked = true
	return nil
}

func (m *fakeMsg) Nak() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nakked = true
	return nil
}

func TestPoolStopGracefulDrainVsAbortNak(t *testing.T) {
	t.Run("задача успевает завершиться за drainWait — DoubleAck без отмены контекста", func(t *testing.T) {
		baseCtx, cancel := context.WithCancel(context.Background())
		defer cancel()

		p := &Pool{
			baseCtx:   baseCtx,
			cancelFn:  cancel,
			drainWait: 250 * time.Millisecond,
			abortWait: 200 * time.Millisecond,
			stopCh:    make(chan struct{}),
		}

		msg := &fakeMsg{data: mustJobPayload(t, "fast-audio")}
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			// Имитируем работу, укладывающуюся в drainWait.
			select {
			case <-time.After(30 * time.Millisecond):
				if p.baseCtx.Err() != nil {
					_ = msg.Nak()
					return
				}
				_ = msg.DoubleAck(context.Background())
			case <-p.baseCtx.Done():
				_ = msg.Nak()
			}
		}()

		p.Stop()

		msg.mu.Lock()
		defer msg.mu.Unlock()
		if !msg.acked || msg.nakked {
			t.Errorf("msg acked=%v nakked=%v, want acked=true nakked=false", msg.acked, msg.nakked)
		}
	})

	t.Run("зависшая задача прерывается по drainWait и получает Nak", func(t *testing.T) {
		baseCtx, cancel := context.WithCancel(context.Background())
		defer cancel()

		p := &Pool{
			baseCtx:   baseCtx,
			cancelFn:  cancel,
			drainWait: 40 * time.Millisecond,
			abortWait: 300 * time.Millisecond,
			stopCh:    make(chan struct{}),
		}

		msg := &fakeMsg{data: mustJobPayload(t, "slow-audio")}
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			select {
			case <-time.After(5 * time.Second):
				_ = msg.DoubleAck(context.Background())
			case <-p.baseCtx.Done():
				_ = msg.Nak()
			}
		}()

		start := time.Now()
		p.Stop()
		elapsed := time.Since(start)

		if elapsed > 250*time.Millisecond {
			t.Errorf("Stop() took %v, expected prompt abort", elapsed)
		}

		msg.mu.Lock()
		defer msg.mu.Unlock()
		if msg.acked || !msg.nakked {
			t.Errorf("msg acked=%v nakked=%v, want acked=false nakked=true", msg.acked, msg.nakked)
		}
	})
}
