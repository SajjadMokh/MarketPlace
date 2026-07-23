package metrics

import "github.com/prometheus/client_golang/prometheus"

var HttpRequestsInProgress = prometheus.NewGauge(
	prometheus.GaugeOpts{
		Name: "http_requests_in_progress",
		Help: "Current number of HTTP requests being processed",
	},
)