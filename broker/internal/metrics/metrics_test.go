package metrics

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

func scrape(t *testing.T) string {
	t.Helper()
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", http.NoBody))
	if w.Code != http.StatusOK {
		t.Fatalf("/metrics = %d", w.Code)
	}
	return w.Body.String()
}

func TestMetricsServeOnTheirOwnListener(t *testing.T) {
	SetSources(Sources{
		RunsGoing:    func() float64 { return 3 },
		NewestBackup: func() (time.Time, bool) { return time.Now().Add(-90 * time.Second), true },
	})
	t.Cleanup(func() { SetSources(Sources{}) })
	ComputerOnline()
	t.Cleanup(ComputerOffline)
	body := scrape(t)
	for _, name := range []string{
		"go_goroutines", "process_cpu_seconds_total", "broker_computers_online", "broker_runs_going",
		"broker_app_sockets_open", "broker_daemon_hellos_refused_total", "broker_calls_total",
		"broker_call_duration_seconds", "broker_schedule_lag_seconds", "broker_backup_newest_age_seconds",
		"broker_backups_failed_total",
	} {
		if !strings.Contains(body, "\n"+name) {
			t.Errorf("no %s in the metrics", name)
		}
	}
	if !strings.Contains(body, "broker_runs_going 3\n") {
		t.Error("broker_runs_going is not what the source says")
	}
	if !regexp.MustCompile(`broker_backup_newest_age_seconds (89|9\d)(\.\d+)?(e\+\d+)?\n`).MatchString(body) {
		t.Error("broker_backup_newest_age_seconds is not the newest backup's age")
	}
	if ct := "text/plain"; !strings.Contains(contentType(t), ct) {
		t.Errorf("content type %q, want Prometheus text", contentType(t))
	}
}

func contentType(t *testing.T) string {
	t.Helper()
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", http.NoBody))
	return w.Header().Get("Content-Type")
}

func TestTheAgeOfTheNewestBackupIsLeftOutWhenThereIsNone(t *testing.T) {
	SetSources(Sources{NewestBackup: func() (time.Time, bool) { return time.Time{}, false }})
	t.Cleanup(func() { SetSources(Sources{}) })
	if body := scrape(t); strings.Contains(body, "\nbroker_backup_newest_age_seconds ") {
		t.Fatal("an age is given with no backup")
	}
}

func TestHTTPCountsByListenerGroupAndStatusClass(t *testing.T) {
	h := HTTP("app", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v1/files/") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, "ok")
	}))
	before := HTTPRequests.WithLabelValues("app", "files", "4xx")
	start := counter(before)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/v1/files/p_06h694em43gz3a7e/raw", http.NoBody))
	if got := counter(before); got != start+1 {
		t.Fatalf("files 4xx went from %v to %v", start, got)
	}
	for path, group := range map[string]string{
		"/v1/ws": "ws", "/v1/backups/p_1": "backups", "/v1/p_06h694em43gz3a7e": "other", "/": "web",
		"/assets/app.js": "web", "/v1/": "other", "/v1/AUTH/x": "other",
	} {
		if got := Group(path); got != group {
			t.Errorf("Group(%q) = %q, want %q", path, got, group)
		}
	}
}

func TestCallsCountResultsAndTime(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/fail" {
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	t.Cleanup(srv.Close)
	c := &http.Client{Transport: Calls("openbao", nil)}
	ok, bad := CallsTotal.WithLabelValues("openbao", "ok"), CallsTotal.WithLabelValues("openbao", "server_error")
	failed := CallsTotal.WithLabelValues("openbao", "error")
	okBefore, badBefore, failedBefore := counter(ok), counter(bad), counter(failed)
	for _, path := range []string{"/", "/fail"} {
		res, err := c.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
	}
	if _, err := (&http.Client{Transport: Calls("openbao", failing{})}).Get(srv.URL); err == nil {
		t.Fatal("a call that cannot be made succeeded")
	}
	if counter(ok) != okBefore+1 || counter(bad) != badBefore+1 || counter(failed) != failedBefore+1 {
		t.Fatalf("ok %v→%v, server_error %v→%v, error %v→%v", okBefore, counter(ok), badBefore, counter(bad), failedBefore, counter(failed))
	}
}

type failing struct{}

func (failing) RoundTrip(*http.Request) (*http.Response, error) { return nil, errors.New("no route") }

// ids are what the broker names a workspace, project, computer, person, session or thread with.
var ids = regexp.MustCompile(`(^|[^a-z])(w|ws|p|prj|m|u|v|t|th|r|ap|ev|sr)_[0-9a-z]{6,}`)

// The only label values a scrape may hold: a finite set for each label, none of which can be an id.
var allowed = map[string]*regexp.Regexp{
	"listener": regexp.MustCompile(`^(app|daemon)$`),
	"group":    regexp.MustCompile(`^(auth|backups|checkpoints|daemon|download|editor|files|github|health|install|pair|threads|via|ws|other|web)$`),
	"code":     regexp.MustCompile(`^[1-5]xx$`),
	"reason":   regexp.MustCompile(`^(certificate|signature|error)$`),
	"target":   regexp.MustCompile(`^(openbao|bucket)$`),
	"result":   regexp.MustCompile(`^(ok|client_error|server_error|error)$`),
}

func TestNoMetricLabelHoldsAnID(t *testing.T) {
	h := HTTP("app", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	for _, path := range []string{"/v1/files/p_06h694em43gz3a7e", "/v1/w_06h694edr2ag4a2h", "/m_06h694eh33avab5d", "/v1/backups/p_1?u=u_123456"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, http.NoBody))
	}
	HelloRefused("signature")
	BackupFailed()
	ScheduleLate(2 * time.Second)
	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range families {
		for _, m := range f.GetMetric() {
			for _, l := range m.GetLabel() {
				ok := allowed[l.GetName()]
				if ok == nil && strings.HasPrefix(f.GetName(), "broker_") {
					t.Errorf("%s has a label %q no test bounds", f.GetName(), l.GetName())
					continue
				}
				if ids.MatchString(l.GetValue()) || ok != nil && !ok.MatchString(l.GetValue()) {
					t.Errorf("%s{%s=%q}", f.GetName(), l.GetName(), l.GetValue())
				}
			}
		}
	}
}
