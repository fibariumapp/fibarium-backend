package worker

import (
	"context"
	"time"

	"fibarium/go-kit/log"
	"tma-backend/pkg/worker/workers"
)

type (
	Worker struct {
		lg     *log.Logger
		runner *workers.Runner
		ctx    context.Context //nolint:containedctx
		stopCb func()
	}

	JobI interface {
		GetName() string
		Execute(ctx context.Context) error
		Interval() time.Duration
		RunOnStart() bool
	}
)

type JobConfig struct {
	Interval   time.Duration `env:"INTERVAL"` // ticker.Timeout
	Timeout    time.Duration `env:"TIMEOUT"`  // ctx timeout
	Enabled    bool          `env:"ENABLED" envDefault:"true"`
	RunOnStart bool
}

type Job struct {
	Cb   func(ctx context.Context) error
	Name string
	Conf JobConfig
}

func (j *Job) RunOnStart() bool {
	return j.Conf.RunOnStart
}

func (j *Job) GetName() string {
	return j.Name
}

func (j *Job) Execute(ctx context.Context) error {
	if !j.Conf.Enabled {
		return nil
	}
	if j.Conf.Timeout == 0 {
		return j.Cb(ctx)
	}

	tmCtx, cancel := context.WithTimeout(ctx, j.Conf.Timeout)
	defer cancel()
	return j.Cb(tmCtx)
}

func (j *Job) Interval() time.Duration {
	return j.Conf.Interval
}

func NewJob(name string, config JobConfig, cb func(ctx context.Context) error) *Job {
	return &Job{
		Name: name,
		Conf: config,
		Cb:   cb,
	}
}

func New(lg *log.Logger) *Worker {
	ctx, stop := context.WithCancel(context.Background())

	app := &Worker{
		lg:     lg,
		runner: workers.NewRunner(ctx, lg), // FIXME: remove dependency
		stopCb: stop,
		ctx:    ctx,
	}

	return app
}

func (w *Worker) Start(jobs []JobI) error {
	w.lg.Info("start worker")

	kitJobs := make([]workers.Jobs, 0, len(jobs))
	for _, e := range jobs {
		if e.Interval() == 0 {
			kitJobs = append(kitJobs, workers.NewWorker(w.ctx, e.Execute, e.GetName()))
		} else {
			var options []workers.ScheduleWorkerOption
			if e.RunOnStart() {
				options = append(options, workers.WithRunOnStart)
			}
			kitJobs = append(kitJobs, workers.NewScheduleWorker(w.ctx, e.Execute, e.Interval(), e.GetName(), options...))
		}
	}

	w.runner.Append(kitJobs...)
	go w.runner.Run()

	return nil
}

func (w *Worker) Stop(_ context.Context) error {
	w.stopCb()
	w.runner.Stop()

	return nil
}
