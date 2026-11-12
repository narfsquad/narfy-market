// Package metrics exposes Prometheus metrics for HTTP traffic, the database
// pool and business events like placed bets and settled markets.
package metrics

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const namespace = "narfy"

type Metrics struct {
	registry *prometheus.Registry

	httpRequests *prometheus.CounterVec
	httpDuration *prometheus.HistogramVec
	httpInFlight prometheus.Gauge

	wagersPlaced   *prometheus.CounterVec
	copiumWagered  *prometheus.CounterVec
	copiumPaidOut  *prometheus.CounterVec
	marketsSettled *prometheus.CounterVec
	logins         *prometheus.CounterVec
}

// New registers all collectors on a fresh registry. db may be nil, which is
// handy in tests.
func New(version string, db *sql.DB) *Metrics {
	reg := prometheus.NewRegistry()
	m := &Metrics{
		registry: reg,
		httpRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Subsystem: "http", Name: "requests_total",
			Help: "HTTP requests by route, method and status code.",
		}, []string{"route", "method", "status"}),
		httpDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace, Subsystem: "http", Name: "request_duration_seconds",
			Help:    "HTTP request latency by route and method.",
			Buckets: prometheus.DefBuckets,
		}, []string{"route", "method"}),
		httpInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace, Subsystem: "http", Name: "requests_in_flight",
			Help: "HTTP requests currently being served.",
		}),
		wagersPlaced: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "wagers_placed_total",
			Help: "Bets placed by market kind.",
		}, []string{"kind"}),
		copiumWagered: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "copium_wagered_total",
			Help: "Copium put into markets by market kind.",
		}, []string{"kind"}),
		copiumPaidOut: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "copium_paid_out_total",
			Help: "Copium paid out to users by reason.",
		}, []string{"reason"}),
		marketsSettled: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "markets_settled_total",
			Help: "Markets resolved or cancelled.",
		}, []string{"status"}),
		logins: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "logins_total",
			Help: "Successful logins by method.",
		}, []string{"method"}),
	}

	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Namespace: namespace, Name: "build_info",
			Help:        "Build information, always 1.",
			ConstLabels: prometheus.Labels{"version": version},
		}, func() float64 { return 1 }),
		m.httpRequests, m.httpDuration, m.httpInFlight,
		m.wagersPlaced, m.copiumWagered, m.copiumPaidOut, m.marketsSettled, m.logins,
	)
	if db != nil {
		reg.MustRegister(collectors.NewDBStatsCollector(db, "narfy"))
	}
	return m
}

// Handler serves the metrics in the Prometheus exposition format.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{Registry: m.registry})
}

// Middleware records request metrics. It labels by chi route pattern instead
// of raw path to keep cardinality bounded.
func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		m.httpInFlight.Inc()
		defer m.httpInFlight.Dec()

		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)

		route := chi.RouteContext(r.Context()).RoutePattern()
		if route == "" {
			route = "unmatched"
		}
		m.httpRequests.WithLabelValues(route, r.Method, strconv.Itoa(ww.Status())).Inc()
		m.httpDuration.WithLabelValues(route, r.Method).Observe(time.Since(start).Seconds())
	})
}

func (m *Metrics) WagerPlaced(kind string, amount int64) {
	m.wagersPlaced.WithLabelValues(kind).Inc()
	m.copiumWagered.WithLabelValues(kind).Add(float64(amount))
}

func (m *Metrics) CopiumPaidOut(reason string, amount int64) {
	m.copiumPaidOut.WithLabelValues(reason).Add(float64(amount))
}

func (m *Metrics) MarketSettled(status string) {
	m.marketsSettled.WithLabelValues(status).Inc()
}

func (m *Metrics) Login(method string) {
	m.logins.WithLabelValues(method).Inc()
}
