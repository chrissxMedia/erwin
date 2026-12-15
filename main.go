package main

import (
	"fmt"
	"net/http"
	"net/netip"

	"github.com/chrissxMedia/cm3.go"
	"github.com/prometheus/client_golang/prometheus"
)

func requestPrefix(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return "unknown"
	}
	addr = addr.Unmap()
	bits := 48
	if addr.Is4() {
		bits = 24
	}
	return netip.PrefixFrom(addr, bits).Masked().String()
}

func main() {
	var reqs = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "erwin_requests",
		Help: "Number of HTTP requests by IPv4 /24 or IPv6 /48 prefix.",
	}, []string{"ip"})
	cm3.HandleMetrics(reqs)
	cm3.ListenAndServeHttp(":8080", func(w http.ResponseWriter, r *http.Request) {
		ip := cm3.RemoteIp(r)
		reqs.WithLabelValues(requestPrefix(ip)).Inc()
		fmt.Fprintln(w, ip)
	})
}
