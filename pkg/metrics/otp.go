package metrics

import "github.com/prometheus/client_golang/prometheus"

var OtpSent = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "otp_sent_total",
		Help: "Total number of OTP messages sent",
	},
)