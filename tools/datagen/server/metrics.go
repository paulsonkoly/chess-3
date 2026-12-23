package server

import (
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

var registry = prometheus.NewRegistry()

var (
	positionsReceived = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "server_positions_received_total",
		Help: "positions received from clients",
	})

	positionsWritten = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "server_positions_written_total",
		Help: "positions accepted by the sampling policy and written to the epd file",
	})

	bucketPositions = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "server_bucket_positions",
		Help: "current number of accepted positions per sampling bucket",
	}, []string{"bucket"})

	bucketReceived = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "server_bucket_received_total",
		Help: "positions received from clients per sampling bucket",
	}, []string{"bucket"})
)

func init() {
	registry.MustRegister(positionsReceived, positionsWritten, bucketPositions, bucketReceived)
}

func bucketGauge(bin int) prometheus.Gauge {
	return bucketPositions.WithLabelValues(strconv.Itoa(bin))
}

func bucketReceivedCounter(bin int) prometheus.Counter {
	return bucketReceived.WithLabelValues(strconv.Itoa(bin))
}

// bucketsInit publishes one series per bucket from the first scrape, even
// before anything is accepted.
func bucketsInit(dim int) {
	for i := range dim {
		bucketGauge(i)
		bucketReceivedCounter(i)
	}
}
