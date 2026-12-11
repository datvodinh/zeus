// Package metrics is what the broker tells an operator's collector, in Prometheus text on a listener of its own
// (-metrics). No label holds a workspace, project, computer or person: each label has a short fixed set of values,
// so nothing private leaves and the series stay few.
package metrics

import (
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var registry = prometheus.NewRegistry()

var (
	computersOnline = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "broker_computers_online", Help: "Computers connected to the broker, every workspace's.",
	})
	appSockets = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "broker_app_sockets_open", Help: "App sockets open (web, iPhone, iPad, Mac).",
	})
	// HTTPRequests counts the requests each listener answered, by route group and status class.
	HTTPRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "broker_http_requests_total", Help: "HTTP requests answered, by listener, route group and status class.",
	}, []string{"listener", "group", "code"})
	hellosRefused = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "broker_daemon_hellos_refused_total", Help: "Daemon connections refused before or at their hello, by reason.",
	}, []string{"reason"})
	// CallsTotal counts the broker's calls to OpenBao and the bucket, by result.
	CallsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "broker_calls_total", Help: "Calls to OpenBao and the S3 bucket, by result.",
	}, []string{"target", "result"})
	callSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "broker_call_duration_seconds", Help: "How long calls to OpenBao and the S3 bucket took.",
		Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10, 30},
	}, []string{"target"})
	scheduleLag = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name: "broker_schedule_lag_seconds", Help: "How late a schedule of a project the broker holds fired after its time.",
		Buckets: []float64{.5, 1, 2, 5, 10, 30, 60, 300},
	})
	backupsFailed = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "broker_backups_failed_total", Help: "Sealed project backups that could not be made.",
	})
)

func init() {
	registry.MustRegister(
		collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		computersOnline, appSockets, HTTPRequests, hellosRefused, CallsTotal, callSeconds, scheduleLag, backupsFailed,
		sources{},
	)
	for _, reason := range []string{"certificate", "signature", "error"} {
		hellosRefused.WithLabelValues(reason)
	}
	for _, target := range []string{"openbao", "bucket"} {
		callSeconds.WithLabelValues(target)
		for _, result := range []string{"ok", "client_error", "server_error", "error"} {
			CallsTotal.WithLabelValues(target, result)
		}
	}
}

// Handler serves the metrics as Prometheus text: the -metrics listener's only route.
func Handler() http.Handler {
	return promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
}

// Server is the -metrics listener on addr, nil when addr is empty: metrics are off unless an operator asks.
func Server(addr string) *http.Server {
	if addr == "" {
		return nil
	}
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", Handler())
	return &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
}

func ComputerOnline()  { computersOnline.Inc() }
func ComputerOffline() { computersOnline.Dec() }
func AppSocketOpen()   { appSockets.Inc() }
func AppSocketClosed() { appSockets.Dec() }
func BackupFailed()    { backupsFailed.Inc() }

// HelloRefused counts a daemon refused: "certificate", "signature" or "error".
func HelloRefused(reason string) { hellosRefused.WithLabelValues(reason).Inc() }

// ScheduleLate notes how late a schedule fired.
func ScheduleLate(late time.Duration) { scheduleLag.Observe(max(late, 0).Seconds()) }

// Sources are what a scrape asks the broker for at that moment, summed over its workspaces.
type Sources struct {
	// RunsGoing is how many runs of projects the broker holds are queued or going.
	RunsGoing func() float64
	// NewestBackup is when the newest sealed backup was made; false when there is none.
	NewestBackup func() (time.Time, bool)
}

var (
	mu  sync.Mutex
	now Sources
)

// SetSources sets what a scrape asks; the broker sets them once its workspaces are open.
func SetSources(s Sources) {
	mu.Lock()
	defer mu.Unlock()
	now = s
}

var (
	runsGoing = prometheus.NewDesc("broker_runs_going", "Runs of projects the broker holds that are queued or going.", nil, nil)
	backupAge = prometheus.NewDesc("broker_backup_newest_age_seconds", "Age of the newest sealed project backup; absent when there is none.", nil, nil)
)

// sources asks the Sources at each scrape.
type sources struct{}

func (sources) Describe(ch chan<- *prometheus.Desc) { ch <- runsGoing; ch <- backupAge }

func (sources) Collect(ch chan<- prometheus.Metric) {
	mu.Lock()
	s := now
	mu.Unlock()
	runs := 0.0
	if s.RunsGoing != nil {
		runs = s.RunsGoing()
	}
	ch <- prometheus.MustNewConstMetric(runsGoing, prometheus.GaugeValue, runs)
	if s.NewestBackup == nil {
		return
	}
	if at, ok := s.NewestBackup(); ok {
		ch <- prometheus.MustNewConstMetric(backupAge, prometheus.GaugeValue, time.Since(at).Seconds())
	}
}
