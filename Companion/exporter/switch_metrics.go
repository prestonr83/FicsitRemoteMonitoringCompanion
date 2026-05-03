package exporter

import "github.com/prometheus/client_golang/prometheus"

var (
	SwitchConnected0 = RegisterNewGaugeVec(prometheus.GaugeOpts{
		Name: "switch_connected0",
		Help: "First connected circuit or switch endpoint reported by FRM",
	}, switchMetricLabels())

	SwitchConnected1 = RegisterNewGaugeVec(prometheus.GaugeOpts{
		Name: "switch_connected1",
		Help: "Second connected circuit or switch endpoint reported by FRM",
	}, switchMetricLabels())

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
