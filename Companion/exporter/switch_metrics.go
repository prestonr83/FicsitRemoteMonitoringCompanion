package exporter

import "github.com/prometheus/client_golang/prometheus"

var (
	SwitchIsOn = RegisterNewGaugeVec(prometheus.GaugeOpts{
		Name: "switch_is_on",
		Help: "Whether the switch is currently on",
	}, switchMetricLabels())
)

func switchMetricLabels() []string {
	return []string{
		"id",
		"name",
		"class_name",
		"x",
		"y",
		"z",
		"connected0",
		"connected1",
		"primary",
		"secondary",
		"priority",
	}
}
