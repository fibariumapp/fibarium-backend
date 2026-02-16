package workers

import (
	"context"
	"time"

	"fibarium/go-kit/log"

	"go.uber.org/zap"
)

type (
	Job func(ctx context.Context) error

	Jobs interface {
		start()
		stop()
		setLogger(logger *log.Logger)
		getName() string
	}

	Worker struct {
		ctx    context.Context //nolint:containedctx
		cancel context.CancelFunc
		Method Job
		logger *log.Logger
		Name   string
	}

	ScheduleWorker struct {
		*Worker
		time       time.Duration
		runOnStart bool
	}

	OnceWorker struct{ *Worker }

	ScheduleWorkerOption func(w *ScheduleWorker)
)

var WithRunOnStart = func(w *ScheduleWorker) { w.runOnStart = true }

func NewWorker(ctx context.Context, method Job, name string) *Worker {
	inner, cancel := context.WithCancel(ctx)

	return &Worker{
		ctx:    inner,
		cancel: cancel,
		Method: method,
		Name:   name,
	}
}

func (w *Worker) setLogger(logger *log.Logger) { w.logger = logger }
func (w *Worker) getName() string              { return w.Name }

func (w *Worker) start() {
	defer recovery(w, w.logger)

	for {
		select {
		case <-w.ctx.Done():
			return
		default:
			_ = w.Method(w.ctx)
		}
	}
}

func (w *Worker) stop() {
	if f := w.cancel; f != nil {
		f()
	}
}

func NewScheduleWorker(
	ctx context.Context,
	method Job,
	time time.Duration,
	name string,
	options ...ScheduleWorkerOption,
) *ScheduleWorker {
	s := &ScheduleWorker{Worker: NewWorker(ctx, method, name), time: time}

	for _, option := range options {
		option(s)
	}

	return s
}

func (w *ScheduleWorker) start() {
	defer recovery(w, w.logger)

	w.logger.Info("start worker", zap.String("worker_name", w.getName()))

	invoke := func() {
		err := w.Method(w.ctx)
		if err != nil {
			w.logger.Error("Error Job Execution", zap.String("worker_name", w.getName()), zap.Error(err))
		}
	}

	if w.runOnStart {
		invoke()
	}

	ticker := time.NewTicker(w.time)
	defer ticker.Stop()
	for {
		select {
		case <-w.ctx.Done():
			return
		case <-ticker.C:
			invoke()
		}
	}
}

func NewOnceWorker(ctx context.Context, method Job, name string) *OnceWorker {
	return &OnceWorker{Worker: NewWorker(ctx, method, name)}
}

func (w *OnceWorker) start() {
	defer recovery(w, w.logger)

	err := w.Method(w.ctx)
	if err != nil {
		w.logger.Error("Error Worker Job Execution", zap.String("worker_name", w.getName()))
	}
}
