// Package metrics exposes the business metrics of narfy-market like placed
// bets, payouts, settled markets and logins. HTTP, database pool and runtime
// metrics come from the embedded gokit registry.
package metrics

import (
	"database/sql"

	"github.com/prometheus/client_golang/prometheus"

	kitmetrics "github.com/SoWieMarkus/gokit/metrics"
)

const namespace = "narfy"

type Metrics struct {
	*kitmetrics.Registry

	wagersPlaced   *prometheus.CounterVec
	copiumWagered  *prometheus.CounterVec
	copiumPaidOut  *prometheus.CounterVec
	marketsSettled *prometheus.CounterVec
	logins         *prometheus.CounterVec
}

// New registers all collectors on a fresh registry. db may be nil, which is
// handy in tests.
func New(version string, db *sql.DB) *Metrics {
	m := &Metrics{
		Registry: kitmetrics.New(namespace, version, db),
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

	m.MustRegister(m.wagersPlaced, m.copiumWagered, m.copiumPaidOut, m.marketsSettled, m.logins)
	return m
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
