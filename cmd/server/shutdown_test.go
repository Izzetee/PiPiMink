package server

import (
	"bytes"
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/Izzetee/pipimink/internal/config"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// startTestServe serves a router with a 2 s-style slow handler on a loopback listener.
// release unblocks /slow; the returned channel yields serve's result.
func startTestServe(t *testing.T, timeout time.Duration) (addr string, entered, release chan struct{}, cancel context.CancelFunc, done chan error) {
	t.Helper()
	entered = make(chan struct{})
	release = make(chan struct{})
	r := mux.NewRouter()
	r.HandleFunc("/slow", func(w http.ResponseWriter, _ *http.Request) {
		close(entered)
		<-release
		_, _ = io.WriteString(w, "done")
	})
	s := &Server{router: r, config: &config.Config{ShutdownTimeout: timeout}}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	done = make(chan error, 1)
	go func() { done <- s.serve(ctx, ln) }()
	return ln.Addr().String(), entered, release, cancel, done
}

func TestServeInFlightCompletesAndNewConnectionsRefused(t *testing.T) {
	addr, entered, release, cancel, done := startTestServe(t, 5*time.Second)
	defer cancel()

	type result struct {
		body string
		code int
		err  error
	}
	res := make(chan result, 1)
	go func() {
		resp, err := http.Get("http://" + addr + "/slow")
		if err != nil {
			res <- result{err: err}
			return
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(resp.Body)
		res <- result{body: string(b), code: resp.StatusCode}
	}()
	<-entered
	cancel()

	// The listener closes at once: new connections are refused while the request is still in flight.
	assert.Eventually(t, func() bool {
		c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err == nil {
			_ = c.Close()
			return false
		}
		return true
	}, 3*time.Second, 20*time.Millisecond)
	select {
	case err := <-done:
		t.Fatalf("serve returned before the in-flight request finished: %v", err)
	default:
	}

	close(release)
	r := <-res
	require.NoError(t, r.err)
	assert.Equal(t, http.StatusOK, r.code)
	assert.Equal(t, "done", r.body)
	assert.NoError(t, <-done)
}

func TestServeTimeoutCutsActiveConnections(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(io.Discard)

	addr, entered, release, cancel, done := startTestServe(t, 100*time.Millisecond)
	defer close(release)
	errc := make(chan error, 1)
	go func() {
		resp, err := http.Get("http://" + addr + "/slow")
		if err == nil {
			_ = resp.Body.Close()
		}
		errc <- err
	}()
	<-entered
	cancel()

	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("serve did not return after the shutdown timeout")
	}
	assert.Error(t, <-errc, "client sees the cut connection")
	assert.Contains(t, buf.String(), "closing 1 active connection(s)")
}

func TestServeClosesSlowHeaderClient(t *testing.T) {
	assert.Equal(t, 10*time.Second, readHeaderTimeout)
	old := readHeaderTimeout
	readHeaderTimeout = 200 * time.Millisecond
	defer func() { readHeaderTimeout = old }()

	addr, _, release, cancel, done := startTestServe(t, time.Second)
	defer func() {
		close(release)
		cancel()
		if err := <-done; err != nil {
			t.Logf("serve: %v", err)
		}
	}()

	c, err := net.Dial("tcp", addr)
	require.NoError(t, err)
	defer func() { _ = c.Close() }()
	_, err = c.Write([]byte("GET /slow HTTP/1.1\r\nHost: x\r\n")) // headers never completed
	require.NoError(t, err)
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, err = io.ReadAll(c) // server closes (after an error reply); a deadline error would mean it did not
	assert.NoError(t, err)
}

func TestBackgroundContextFollowsShutdown(t *testing.T) {
	s := &Server{}
	assert.NoError(t, s.backgroundContext().Err())
	ctx, cancel := context.WithCancel(context.Background())
	s.bgCtx = ctx
	cancel()
	assert.Error(t, s.backgroundContext().Err())
}

// serveWithJob serves an idle router on a server whose background context is ctx and starts one tracked job.
func serveWithJob(t *testing.T, timeout time.Duration, job func(ctx context.Context)) (cancel context.CancelFunc, done chan error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	s := &Server{router: mux.NewRouter(), config: &config.Config{ShutdownTimeout: timeout}, bgCtx: ctx}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	s.goJob(func() { job(ctx) })
	done = make(chan error, 1)
	go func() { done <- s.serve(ctx, ln) }()
	return cancel, done
}

func TestServeCancelsAndAwaitsJobsBeforeReturning(t *testing.T) {
	started := make(chan struct{})
	cancelled := make(chan struct{})
	finish := make(chan struct{})
	finished := make(chan struct{})
	cancel, done := serveWithJob(t, 5*time.Second, func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		close(cancelled)
		<-finish // cleanup the job still has to do after cancellation
		close(finished)
	})
	defer cancel()
	<-started
	cancel()
	<-cancelled // the job saw the cancellation

	close(finish)
	require.NoError(t, <-done)
	select { // Run closes the database only after serve returned, so the job is done by then
	case <-finished:
	default:
		t.Fatal("serve returned before the job finished")
	}
}

func TestServeLogsAndReturnsWhenJobsOutliveTimeout(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(io.Discard)

	stuck := make(chan struct{})
	defer close(stuck)
	cancel, done := serveWithJob(t, 100*time.Millisecond, func(context.Context) { <-stuck })
	cancel()

	select {
	case err := <-done:
		assert.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("serve did not return after the shutdown timeout")
	}
	assert.Contains(t, buf.String(), "Background jobs did not stop within the shutdown timeout")
}

func TestGoJobIgnoredAfterWait(t *testing.T) {
	s := &Server{}
	s.waitJobs(context.Background())
	ran := false
	s.goJob(func() { ran = true })
	s.jobs.Wait()
	assert.False(t, ran)
}
