package workers

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"runtime"
	"sync"

	"fibarium/go-kit/log"

	"go.uber.org/zap"
)

type (
	Workers []Jobs

	Runner struct {
		ctx       context.Context //nolint:containedctx
		cancel    context.CancelFunc
		logger    *log.Logger
		Workers   Workers
		isRunning bool
		sync.RWMutex
	}
)

const (
	defaultStacktrace = 3
)

var (
	dunno     = []byte("???")
	centerDot = []byte("·")
	dot       = []byte(".")
	slash     = []byte("/")
)

func NewRunner(ctx context.Context, logger *log.Logger, workers ...Jobs) *Runner {
	inner, cancel := context.WithCancel(ctx)

	return &Runner{
		ctx:     inner,
		cancel:  cancel,
		Workers: workers,
		logger:  logger,
	}
}

func (r *Runner) Append(j ...Jobs) {
	r.Lock()

	for _, w := range j {
		w.setLogger(r.logger)
		r.Workers = append(r.Workers, w)
	}

	isRunning := r.isRunning
	r.Unlock()

	if isRunning {
		for _, w := range j {
			go w.start()
		}
	}
}

func (r *Runner) Remove(j Jobs) {
	r.Lock()
	defer r.Unlock()

	workers := make(Workers, 0, len(r.Workers))

	for _, w := range r.Workers {
		if w == j {
			go w.stop()
		} else {
			workers = append(workers, w)
		}
	}

	r.Workers = workers
}

func (r *Runner) Run() {
	r.Lock()
	r.isRunning = true
	r.Unlock()

	r.RLock()
	if len(r.Workers) == 0 {
		return
	}

	for _, w := range r.Workers {
		if w == nil {
			continue
		}

		go w.start()
	}

	r.RUnlock()
	<-r.ctx.Done()
}

func (r *Runner) Stop() {
	r.Lock()
	r.isRunning = false
	r.Unlock()

	r.RLock()
	for _, w := range r.Workers {
		if w == nil {
			continue
		}

		go w.stop()
	}

	if f := r.cancel; f != nil {
		f()
	}

	r.RUnlock()
}

func recovery(worker Jobs, logger *log.Logger) {
	if err := recover(); err != nil {
		stacktrace := stack(defaultStacktrace)
		logger.Error("panic",
			zap.Any("error", err),
			zap.ByteString("panic_stacktrace", stacktrace),
			zap.String("worker_name", worker.getName()),
		)

		go worker.start()
	}
}

func stack(skip int) []byte {
	var (
		buf      = new(bytes.Buffer)
		lines    [][]byte
		lastFile string
	)

	for i := skip; ; i++ {
		pc, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}

		_, _ = fmt.Fprintf(buf, "%s:%d (0x%x)\n", file, line, pc)

		if file != lastFile {
			data, err := os.ReadFile(file)
			if err != nil {
				continue
			}

			lines = bytes.Split(data, []byte{'\n'})
			lastFile = file
		}

		_, _ = fmt.Fprintf(buf, "\t%s: %s\n", function(pc), source(lines, line))
	}

	return buf.Bytes()
}

func source(lines [][]byte, n int) []byte {
	if n--; n < 0 || n >= len(lines) {
		return dunno
	}

	return bytes.TrimSpace(lines[n])
}

func function(pc uintptr) []byte {
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return dunno
	}

	name := []byte(fn.Name())
	if lastSlash := bytes.LastIndex(name, slash); lastSlash >= 0 {
		name = name[lastSlash+1:]
	}

	if period := bytes.Index(name, dot); period >= 0 {
		name = name[period+1:]
	}

	name = bytes.ReplaceAll(name, centerDot, dot)

	return name
}
