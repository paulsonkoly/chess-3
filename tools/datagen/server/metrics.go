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
	}, []string{"sampler", "bucket"})

	bucketReceived = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "server_bucket_received_total",
		Help: "positions received from clients per sampling bucket",
	}, []string{"sampler", "bucket"})
)

func init() {
	registry.MustRegister(positionsReceived, positionsWritten, bucketPositions, bucketReceived)
}

func bucketGauge(sampler string, bin int) prometheus.Gauge {
	return bucketPositions.WithLabelValues(sampler, strconv.Itoa(bin))
}

func bucketReceivedCounter(sampler string, bin int) prometheus.Counter {
	return bucketReceived.WithLabelValues(sampler, strconv.Itoa(bin))
}

func bucketsInit(names []string, counters [][]int) {
	for i, name := range names {
		for bin := range counters[i] {
			bucketGauge(name, bin)
			bucketReceivedCounter(name, bin)
		}
	}
}
