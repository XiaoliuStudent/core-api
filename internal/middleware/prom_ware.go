package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

var requestCount = prometheus.NewCounter(prometheus.CounterOpts{
	Name: "devops_http_request_count",
	Help: "Number of requests received.",
})

var requestLatency = prometheus.NewHistogram(prometheus.HistogramOpts{
	Name:    "devops_http_request_latency",
	Help:    "Latency of requests received.",
	Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
})

func PromMiddleware() gin.HandlerFunc {
	prometheus.MustRegister(requestCount)
	prometheus.MustRegister(requestLatency)
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		requestCount.Inc()
		requestLatency.Observe(time.Since(start).Seconds())
	}
}
