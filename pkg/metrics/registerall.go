package metrics

import "github.com/prometheus/client_golang/prometheus"

func RegisterAll() {

	prometheus.MustRegister(HttpRequestsTotal)

	prometheus.MustRegister(HttpDuration)

	prometheus.MustRegister(HttpRequestsInProgress)

	prometheus.MustRegister(LoginAttempts)

	prometheus.MustRegister(CacheHits)

	prometheus.MustRegister(OtpSent)

}
