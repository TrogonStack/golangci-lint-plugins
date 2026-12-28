package sources

import (
	"context"
	"crypto/tls"
	"log/slog"
	"net/http"
	"testing"
)

type requestAlias = *http.Request

func handler(request requestAlias) {
	slog.Info("received") // want `available: request\.Context\(\)`
	func() {
		slog.Info("captured") // want `available: request\.Context\(\)`
		request := "shadowed"
		slog.Info(request) // want `ctx instead$`
	}()
	_ = func(hello *tls.ClientHelloInfo) {
		slog.Info("handshake") // want `available: hello\.Context\(\)`
	}
}

func certificate(info *tls.CertificateRequestInfo) {
	slog.InfoContext(nil, "certificate") // want `nil context.*available: info\.Context\(\)`
}

func test(t *testing.T) {
	slog.Warn("warning") // want `available: t\.Context\(\)`
}

func benchmark(b *testing.B) {
	slog.Warn("warning") // want `available: b\.Context\(\)`
}

func fuzz(f *testing.F) {
	slog.Warn("warning") // want `available: f\.Context\(\)`
}

func work(parent context.Context) {
	slog.Warn("warning") // want `available: parent\)`
}

type Request struct{}

func (*Request) Context() context.Context { panic("unrelated") }

func unrelated(request *Request, _ *http.Request) {
	var local *http.Request
	slog.Info("unrelated", "local", local) // want `ctx instead$`
}

func ambiguous(first, second *http.Request) {
	slog.Info("ambiguous") // want `ctx instead$`
}

func cleared(request *http.Request) {
	request = nil
	slog.Info("cleared") // want `ctx instead$`
}
