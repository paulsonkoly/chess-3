package client

import (
	"github.com/prometheus/client_golang/prometheus"
)

var registry = prometheus.NewRegistry()

var (
	gamesTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "client_games_total",
		Help: "number of completed games",
	})

	positionsFiltered = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "client_positions_filtered_total",
		Help: "positions omitted by the filters",
	}, []string{"filter"})

	positionsPushed = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "client_positions_pushed_total",
		Help: "positions sent to the server",
	})
)

var (
	filteredNoisy   = positionsFiltered.WithLabelValues("noisy")
	filteredMate    = positionsFiltered.WithLabelValues("mate")
	filteredInCheck = positionsFiltered.WithLabelValues("in_check")
)

func init() {
	registry.MustRegister(gamesTotal, positionsFiltered, positionsPushed)
}
