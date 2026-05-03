package exporter

import (
	"log"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	ExtractorPower = RegisterNewGaugeVec(prometheus.GaugeOpts{
		Name: "extractor_power",
		Help: "extractor power use in MW",
	}, []string{
		"circuit_id",
	})

	ExtractorPowerMax = RegisterNewGaugeVec(prometheus.GaugeOpts{
		Name: "extractor_power_max",
		Help: "extractor max power use in MW",
	}, []string{
		"circuit_id",
	})

	ExtractorItemsProducedPerMin = RegisterNewGaugeVec(prometheus.GaugeOpts{
		Name: "extractor_items_produced_per_min",
		Help: "How much of an item an extractor is producing",
	}, []string{
		"item_name",
		"machine_name",
		"x",
		"y",
		"z",
		"class_name",
		"id",
		"somersloops",
		"power_shards",
		"is_paused",
		"is_producing",
		"circuit_id",
		"circuit_group_id",
	})

	ExtractorItemsProducedEffiency = RegisterNewGaugeVec(prometheus.GaugeOpts{
		Name: "extractor_items_produced_pc",
		Help: "The efficiency with which an extractor is producing an item",
	}, []string{
		"item_name",
		"machine_name",
		"x",
		"y",
		"z",
		"class_name",
		"id",
		"somersloops",
		"power_shards",
		"is_paused",
		"is_producing",
		"circuit_id",
		"circuit_group_id",
	})
)

type ExtractorCollector struct {
	endpoint       string
	metricsDropper *MetricsDropper
}

type ExtractorDetails struct {
	Id          string       `json:"ID"`
	Building    string       `json:"Name"`
	ClassName   string       `json:"ClassName"`
	Location    Location     `json:"location"`
	Production  []Production `json:"production"`
	PowerInfo   PowerInfo    `json:"PowerInfo"`
	Somersloops float64      `json:"Somersloops"`
	PowerShards float64      `json:"PowerShards"`
	IsProducing bool         `json:"IsProducing"`
	IsPaused    bool         `json:"IsPaused"`
}

func NewExtractorCollector(endpoint string) *ExtractorCollector {
	return &ExtractorCollector{
		endpoint: endpoint,
		metricsDropper: NewMetricsDropper(
			ExtractorItemsProducedPerMin,
			ExtractorItemsProducedEffiency,
		),
	}
}

func (c *ExtractorCollector) Collect(frmAddress string, sessionName string) {
	details := []ExtractorDetails{}
	err := retrieveData(frmAddress+c.endpoint, &details)
	if err != nil {
		c.metricsDropper.DropStaleMetricLabels()
		log.Printf("error reading extractor statistics from FRM: %s\n", err)
		return
	}

	powerInfo := map[float64]float64{}
	maxPowerInfo := map[float64]float64{}
	for _, d := range details {
		c.metricsDropper.CacheFreshMetricLabel(prometheus.Labels{
			"url":              frmAddress,
			"session_name":     sessionName,
			"machine_name":     d.Building,
			"x":                strconv.FormatFloat(d.Location.X, 'f', -1, 64),
			"y":                strconv.FormatFloat(d.Location.Y, 'f', -1, 64),
			"z":                strconv.FormatFloat(d.Location.Z, 'f', -1, 64),
			"class_name":       d.ClassName,
			"id":               d.Id,
			"somersloops":      strconv.FormatFloat(d.Somersloops, 'f', -1, 64),
			"power_shards":     strconv.FormatFloat(d.PowerShards, 'f', -1, 64),
			"is_paused":        strconv.FormatBool(d.IsPaused),
			"is_producing":     strconv.FormatBool(d.IsProducing),
			"circuit_id":       strconv.FormatFloat(d.PowerInfo.CircuitId, 'f', -1, 64),
			"circuit_group_id": strconv.FormatFloat(d.PowerInfo.CircuitGroupId, 'f', -1, 64),
		})
		for _, prod := range d.Production {
			labels := machineProductionLabelValues(
				prod.Name,
				d.Building,
				d.ClassName,
				d.Id,
				d.Location,
				d.Somersloops,
				d.PowerShards,
				d.IsPaused,
				d.IsProducing,
				d.PowerInfo.CircuitId,
				d.PowerInfo.CircuitGroupId,
				frmAddress, sessionName,
			)
			ExtractorItemsProducedPerMin.WithLabelValues(labels...).Set(prod.CurrentProd)
			ExtractorItemsProducedEffiency.WithLabelValues(labels...).Set(prod.ProdPercent)
		}

		val, ok := powerInfo[d.PowerInfo.CircuitGroupId]
		if ok {
			powerInfo[d.PowerInfo.CircuitGroupId] = val + d.PowerInfo.PowerConsumed
		} else {
			powerInfo[d.PowerInfo.CircuitGroupId] = d.PowerInfo.PowerConsumed
		}
		val, ok = maxPowerInfo[d.PowerInfo.CircuitGroupId]
		if ok {
			maxPowerInfo[d.PowerInfo.CircuitGroupId] = val + d.PowerInfo.MaxPowerConsumed
		} else {
			maxPowerInfo[d.PowerInfo.CircuitGroupId] = d.PowerInfo.MaxPowerConsumed
		}
	}
	c.metricsDropper.DropStaleMetricLabels()
	for circuitId, powerConsumed := range powerInfo {
		cid := strconv.FormatFloat(circuitId, 'f', -1, 64)
		ExtractorPower.WithLabelValues(cid, frmAddress, sessionName).Set(powerConsumed)
	}
	for circuitId, powerConsumed := range maxPowerInfo {
		cid := strconv.FormatFloat(circuitId, 'f', -1, 64)
		ExtractorPowerMax.WithLabelValues(cid, frmAddress, sessionName).Set(powerConsumed)
	}
}

func (c *ExtractorCollector) DropCache() {}
