package exporter_test

import (
	"github.com/AP-Hunt/FicsitRemoteMonitoringCompanion/Companion/exporter"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ExtractorCollector", func() {
	var url string
	var sessionName = "default"
	var collector *exporter.ExtractorCollector

	BeforeEach(func() {
		FRMServer.Reset()
		url = FRMServer.server.URL
		collector = exporter.NewExtractorCollector("/getExtractor")

		FRMServer.ReturnsExtractorData([]exporter.ExtractorDetails{
			{
				Id:        "extractor-1",
				Building:  "Miner Mk.2",
				ClassName: "Build_MinerMk2_C",
				Location: exporter.Location{
					X: 100,
					Y: 200,
					Z: 300,
				},
				Production: []exporter.Production{
					{
						Name:        "Iron Ore",
						CurrentProd: 120,
						ProdPercent: 50,
					},
				},
				PowerInfo: exporter.PowerInfo{
					CircuitGroupId:   1,
					CircuitId:        22,
					PowerConsumed:    30,
					MaxPowerConsumed: 30,
				},
				Somersloops: 1,
				PowerShards: 2,
				IsProducing: true,
			},
			{
				PowerInfo: exporter.PowerInfo{
					CircuitGroupId:   1,
					PowerConsumed:    30,
					MaxPowerConsumed: 30,
				},
			},
			{
				PowerInfo: exporter.PowerInfo{
					CircuitGroupId:   1,
					PowerConsumed:    0.1,
					MaxPowerConsumed: 30,
				},
			},
		})
	})

	AfterEach(func() {
		collector = nil
	})

	Describe("Resource sink metrics collection", func() {
		It("sets the 'extractor_power' metric with the right labels", func() {
			collector.Collect(url, sessionName)

			val, err := gaugeValue(exporter.ExtractorPower, "1", url, sessionName)

			Expect(err).ToNot(HaveOccurred())
			Expect(val).To(Equal(60.1))
		})
		It("sets the 'extractor_power_max' metric with the right labels", func() {
			collector.Collect(url, sessionName)

			val, err := gaugeValue(exporter.ExtractorPowerMax, "1", url, sessionName)

			Expect(err).ToNot(HaveOccurred())
			Expect(val).To(Equal(90.0))
		})
		It("sets extractor production metrics with the right labels", func() {
			collector.Collect(url, sessionName)

			labels := []string{"Iron Ore", "Miner Mk.2", "100", "200", "300", "Build_MinerMk2_C", "extractor-1", "1", "2", "false", "true", "22", "1", url, sessionName}

			production, err := gaugeValue(exporter.ExtractorItemsProducedPerMin, labels...)
			Expect(err).ToNot(HaveOccurred())
			Expect(production).To(Equal(120.0))

			efficiency, err := gaugeValue(exporter.ExtractorItemsProducedEffiency, labels...)
			Expect(err).ToNot(HaveOccurred())
			Expect(efficiency).To(Equal(50.0))
		})
	})
})
