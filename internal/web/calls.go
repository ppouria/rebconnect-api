package web

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	rebconnect "github.com/ppouria/rebconnect-api"
	"github.com/ppouria/rebconnect-api/internal/wire"
)

// tracked notes when RebConnect last answered a call, which tells a closed connection from a
// wrong key.
type tracked struct {
	RebConnect
	s *Server
}

func (t tracked) Send(ctx context.Context, method, path string, query map[string]string, body any) (*rebconnect.Response, error) {
	r, err := t.RebConnect.Send(ctx, method, path, query, body)
	t.s.observe(err)
	return r, err
}

func (t tracked) Events(ctx context.Context, q rebconnect.EventsQuery) (*rebconnect.Events, error) {
	ev, err := t.RebConnect.Events(ctx, q)
	t.s.observe(err)
	return ev, err
}

func (t tracked) Logs(ctx context.Context, q rebconnect.LogQuery) (*rebconnect.Logs, error) {
	l, err := t.RebConnect.Logs(ctx, q)
	t.s.observe(err)
	return l, err
}

func (t tracked) Backup(ctx context.Context, w io.Writer, parts []string, opts ...rebconnect.Option) (*rebconnect.BackupInfo, error) {
	info, err := t.RebConnect.Backup(ctx, w, parts, opts...)
	t.s.observe(err)
	return info, err
}

func (t tracked) UploadRestore(ctx context.Context, r io.ReadSeeker) (*rebconnect.RestoreUpload, error) {
	up, err := t.RebConnect.UploadRestore(ctx, r)
	t.s.observe(err)
	return up, err
}

// observe records an answer from RebConnect: a success, or an API error, which proves the
// key as well.
func (s *Server) observe(err error) {
	var apiErr *rebconnect.APIError
	if err == nil || errors.As(err, &apiErr) {
		s.lastOK.Store(s.now().UnixNano())
	}
}

// answeredRecently says whether RebConnect answered a call within recentOK.
func (s *Server) answeredRecently() bool {
	last := s.lastOK.Load()
	return last != 0 && s.now().Sub(time.Unix(0, last)) < s.t.recentOK
}

// acquire takes one of the connections to RebConnect that requests share, or returns false
// when ctx ends first; release gives it back. A change, any request but a GET, may wait
// for RebConnect long, so changes leave one connection to GETs.
func (s *Server) acquire(ctx context.Context, change bool) bool {
	if change {
		select {
		case s.changes <- struct{}{}:
		case <-ctx.Done():
			return false
		}
	}
	select {
	case s.calls <- struct{}{}:
		return true
	case <-ctx.Done():
		if change {
			<-s.changes
		}
		return false
	}
}

func (s *Server) release(change bool) {
	<-s.calls
	if change {
		<-s.changes
	}
}

// writeRebConnectError answers with RebConnect's error, or with the gateway's for a failure to
// reach RebConnect.
func (s *Server) writeRebConnectError(w http.ResponseWriter, err error) {
	status, code, message := s.classify(err)
	writeError(w, status, code, message)
}

// classify turns an error of a call to RebConnect into a status, code and message: RebConnect's
// own for an *rebconnect.APIError.
func (s *Server) classify(err error) (int, string, string) {
	var apiErr *rebconnect.APIError
	addr := s.cfg.RebConnectAddr
	detail := strings.TrimPrefix(err.Error(), "rebconnect: ")
	switch {
	case errors.As(err, &apiErr):
		code := apiErr.Code
		if code == "" {
			code = "error"
		}
		return apiErr.Status, code, apiErr.Message
	case errors.Is(err, rebconnect.ErrRejected) && s.answeredRecently():
		return http.StatusBadGateway, codeRebConnectUnreachable, "RebConnect at " + addr + " closed the connection without " +
			"a response: it may be restarting, or busy with too many connections"
	case errors.Is(err, rebconnect.ErrRejected):
		return http.StatusBadGateway, codeRebConnectRejected, "RebConnect at " + addr + " closed the connection without a " +
			"response: the gateway's key is probably wrong, or RebConnect refuses the gateway's address"
	case errors.Is(err, wire.ErrTooLarge):
		return http.StatusRequestEntityTooLarge, rebconnect.CodeTooLarge, "The request is too large for the RebConnect API"
	case errors.Is(err, context.DeadlineExceeded) && !strings.Contains(err.Error(), "connect to "):
		return http.StatusGatewayTimeout, codeRebConnectTimeout, "RebConnect at " + addr + " did not answer in time"
	}
	return http.StatusBadGateway, codeRebConnectUnreachable, "RebConnect at " + addr + " is not reachable: " + detail
}
