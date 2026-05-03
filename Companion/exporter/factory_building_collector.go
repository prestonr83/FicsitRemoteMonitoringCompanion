package exporter

import (
	"log"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

func machineProductionLabelValues(itemName string, machineName string, className string, id string, location Location, somersloops float64, powerShards float64, isPaused bool, isProducing bool, circuitId float64, circuitGroupId float64, frmAddress string, sessionName string) []string {
	return []string{
		itemName,
		machineName,
		strconv.FormatFloat(location.X, 'f', -1, 64),
		strconv.FormatFloat(location.Y, 'f', -1, 64),
		strconv.FormatFloat(location.Z, 'f', -1, 64),
		className,
		id,
		strconv.FormatFloat(somersloops, 'f', -1, 64),
		strconv.FormatFloat(powerShards, 'f', -1, 64),
		strconv.FormatBool(isPaused),
		strconv.FormatBool(isProducing),
		strconv.FormatFloat(circuitId, 'f', -1, 64),
		strconv.FormatFloat(circuitGroupId, 'f', -1, 64),
		frmAddress,
		sessionName,
	}
}

type FactoryBuildingCollector struct {
	endpoint       string
	metricsDropper *MetricsDropper
}

func NewFactoryBuildingCollector(endpoint string) *FactoryBuildingCollector {
	return &FactoryBuildingCollector{
		endpoint: endpoint,
		metricsDropper: NewMetricsDropper(
			MachineItemsProducedPerMin,
			MachineItemsProducedEffiency,
		),
	}
}

func (c *FactoryBuildingCollector) Collect(frmAddress string, sessionName string) {
	details := []BuildingDetail{}
	err := retrieveData(frmAddress+c.endpoint, &details)
	if err != nil {
		c.metricsDropper.DropStaleMetricLabels()
		log.Printf("error reading factory buildings from FRM: %s\n", err)
		return
	}

	powerInfo := map[float64]float64{}
	maxPowerInfo := map[float64]float64{}
	for _, building := range details {
		c.metricsDropper.CacheFreshMetricLabel(prometheus.Labels{
			"url":              frmAddress,
			"session_name":     sessionName,
			"machine_name":     building.Building,
			"x":                strconv.FormatFloat(building.Location.X, 'f', -1, 64),
			"y":                strconv.FormatFloat(building.Location.Y, 'f', -1, 64),
			"z":                strconv.FormatFloat(building.Location.Z, 'f', -1, 64),
			"class_name":       building.ClassName,
			"id":               building.Id,
			"somersloops":      strconv.FormatFloat(building.Somersloops, 'f', -1, 64),
			"power_shards":     strconv.FormatFloat(building.PowerShards, 'f', -1, 64),
			"is_paused":        strconv.FormatBool(building.IsPaused),
			"is_producing":     strconv.FormatBool(building.IsProducing),
			"circuit_id":       strconv.FormatFloat(building.PowerInfo.CircuitId, 'f', -1, 64),
			"circuit_group_id": strconv.FormatFloat(building.PowerInfo.CircuitGroupId, 'f', -1, 64),
		})
		for _, prod := range building.Production {
			labels := machineProductionLabelValues(
				prod.Name,
				building.Building,
				building.ClassName,
				building.Id,
				building.Location,
				building.Somersloops,
				building.PowerShards,
				building.IsPaused,
				building.IsProducing,
				building.PowerInfo.CircuitId,
				building.PowerInfo.CircuitGroupId,
				frmAddress, sessionName,
			)
			MachineItemsProducedPerMin.WithLabelValues(labels...).Set(prod.CurrentProd)

			MachineItemsProducedEffiency.WithLabelValues(labels...).Set(prod.ProdPercent)
		}

		val, ok := powerInfo[building.PowerInfo.CircuitGroupId]
		if ok {
			powerInfo[building.PowerInfo.CircuitGroupId] = val + building.PowerInfo.PowerConsumed
		} else {
			powerInfo[building.PowerInfo.CircuitGroupId] = building.PowerInfo.PowerConsumed
		}
		val, ok = maxPowerInfo[building.PowerInfo.CircuitGroupId]

		// TODO: max factory power is bugged in the base game
		// for converters, quantum encoders, and particle accelerators.
		// Replace with reported values when they are correct.
		sloops := building.Somersloops
		maxBuildingPower := building.PowerInfo.MaxPowerConsumed
		switch building.Building {
		case "Converter":
			maxBuildingPower = powerMultiplier(building.ManuSpeed, sloops, 2.0) * MaxConverterPower
		case "Quantum Encoder":
			maxBuildingPower = powerMultiplier(building.ManuSpeed, sloops, 4.0) * MaxQuantumEncoderPower
		case "Particle Accelerator":
			maxBuildingPower = powerMultiplier(building.ManuSpeed, sloops, 4.0) * MaxParticleAcceleratorPower(building.Recipe)
		}

		if ok {
			maxPowerInfo[building.PowerInfo.CircuitGroupId] = val + maxBuildingPower
		} else {
			maxPowerInfo[building.PowerInfo.CircuitGroupId] = maxBuildingPower
		}
	}
	c.metricsDropper.DropStaleMetricLabels()
	for circuitId, powerConsumed := range powerInfo {
		cid := strconv.FormatFloat(circuitId, 'f', -1, 64)
		FactoryPower.WithLabelValues(cid, frmAddress, sessionName).Set(powerConsumed)
	}
	for circuitId, powerConsumed := range maxPowerInfo {
		cid := strconv.FormatFloat(circuitId, 'f', -1, 64)
		FactoryPowerMax.WithLabelValues(cid, frmAddress, sessionName).Set(powerConsumed)
	}
}

func (c *FactoryBuildingCollector) DropCache() {}
