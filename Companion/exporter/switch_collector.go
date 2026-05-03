package exporter

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

type SwitchCollector struct {
	endpoint       string
	metricsDropper *MetricsDropper
}

type SwitchDetails struct {
	Id         any       `json:"ID"`
	Name       string    `json:"Name"`
	ClassName  string    `json:"ClassName"`
	X          any       `json:"x"`
	Y          any       `json:"y"`
	Z          any       `json:"z"`
	Connected0 any       `json:"Connected0"`
	Connected1 any       `json:"Connected1"`
	Primary    any       `json:"Primary"`
	Secondary  any       `json:"Secondary"`
	Priority   any       `json:"Priority"`
	IsOn       bool      `json:"IsOn"`
	Location   *Location `json:"location"`
}

func NewSwitchCollector(endpoint string) *SwitchCollector {
	return &SwitchCollector{
		endpoint: endpoint,
		metricsDropper: NewMetricsDropper(
			SwitchConnected0,
			SwitchConnected1,
			SwitchIsOn,
		),
	}
}

func switchLabelValue(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case bool:
		return strconv.FormatBool(v)
	default:
		return fmt.Sprint(v)
	}
}

func switchMetricValue(value any) float64 {
	switch v := value.(type) {
	case nil:
		return 0
	case bool:
		return parseBool(v)
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err == nil {
			return parsed
		}
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true", "on", "yes":
			return 1
		default:
			return 0
		}
	default:
		return 0
	}
}

func (d *SwitchDetails) labelValues() []string {
	x := switchLabelValue(d.X)
	y := switchLabelValue(d.Y)
	z := switchLabelValue(d.Z)
	if d.Location != nil {
		x = strconv.FormatFloat(d.Location.X, 'f', -1, 64)
		y = strconv.FormatFloat(d.Location.Y, 'f', -1, 64)
		z = strconv.FormatFloat(d.Location.Z, 'f', -1, 64)
	}
	return []string{
		switchLabelValue(d.Id),
		d.Name,
		d.ClassName,
		x,
		y,
		z,
		switchLabelValue(d.Connected0),
		switchLabelValue(d.Connected1),
		switchLabelValue(d.Primary),
		switchLabelValue(d.Secondary),
		switchLabelValue(d.Priority),
	}
}

func (c *SwitchCollector) Collect(frmAddress string, sessionName string) {
	details := []SwitchDetails{}
	err := retrieveData(frmAddress+c.endpoint, &details)
	if err != nil {
		c.metricsDropper.DropStaleMetricLabels()
		log.Printf("error reading switch statistics from FRM: %s\n", err)
		return
	}

	for _, d := range details {
		labels := d.labelValues()
		c.metricsDropper.CacheFreshMetricLabel(prometheus.Labels{
			"url":         frmAddress,
			"session_name": sessionName,
			"id":          labels[0],
			"name":        labels[1],
			"class_name":  labels[2],
			"x":           labels[3],
			"y":           labels[4],
			"z":           labels[5],
			"connected0":  labels[6],
			"connected1":  labels[7],
			"primary":     labels[8],
			"secondary":   labels[9],
			"priority":    labels[10],
		})
		allLabels := append(labels, frmAddress, sessionName)
		SwitchConnected0.WithLabelValues(allLabels...).Set(switchMetricValue(d.Connected0))
		SwitchConnected1.WithLabelValues(allLabels...).Set(switchMetricValue(d.Connected1))
		SwitchIsOn.WithLabelValues(allLabels...).Set(parseBool(d.IsOn))
	}
	c.metricsDropper.DropStaleMetricLabels()
}

func (c *SwitchCollector) DropCache() {}
