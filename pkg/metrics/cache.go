package metrics

import "github.com/prometheus/client_golang/prometheus"

var CacheHits = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "cache_hits_total",
		Help: "Total number of successful cache hits",
	},
)