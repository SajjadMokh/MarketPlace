package metrics

import "github.com/prometheus/client_golang/prometheus"

var HttpDuration = prometheus.NewHistogramVec(

	prometheus.HistogramOpts{

		Name: "http_request_duration_seconds",

		Help: "HTTP request latency",

		Buckets: []float64{

			0.005,
			0.01,
			0.025,
			0.05,
			0.1,
			0.25,
			0.5,
			1,
			2,
			5,

		},
	},

	[]string{

		"path",

		"method",

		"status",

	},
)