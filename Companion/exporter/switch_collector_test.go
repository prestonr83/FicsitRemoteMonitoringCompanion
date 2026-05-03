package exporter_test

import (
	"github.com/AP-Hunt/FicsitRemoteMonitoringCompanion/Companion/exporter"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("SwitchCollector", func() {
	var collector *exporter.SwitchCollector
	var url string
	var sessionName = "default"

	BeforeEach(func() {
		FRMServer.Reset()
		url = FRMServer.server.URL
		collector = exporter.NewSwitchCollector("/getSwitches")

		FRMServer.ReturnsSwitchData([]exporter.SwitchDetails{
			{
				Id:         "switch-1",
				Name:       "Main switch",
				ClassName:  "PriorityPowerSwitch",
				X:          100,
				Y:          200,
				Z:          300,
				Connected0: 21,
				Connected1: 22,
				Primary:    true,
				Secondary:  false,
				Priority:   3,
				IsOn:       true,
			},
		})
	})

	AfterEach(func() {
		collector = nil
	})

	It("sets switch connection and state metrics with the right labels", func() {
		collector.Collect(url, sessionName)

		labels := []string{"switch-1", "Main switch", "PriorityPowerSwitch", "100", "200", "300", "21", "22", "true", "false", "3", url, sessionName}

		connected0, err := gaugeValue(exporter.SwitchConnected0, labels...)
		Expect(err).ToNot(HaveOccurred())
		Expect(connected0).To(Equal(float64(21)))

		connected1, err := gaugeValue(exporter.SwitchConnected1, labels...)
		Expect(err).ToNot(HaveOccurred())
		Expect(connected1).To(Equal(float64(22)))

		isOn, err := gaugeValue(exporter.SwitchIsOn, labels...)
		Expect(err).ToNot(HaveOccurred())
		Expect(isOn).To(Equal(float64(1)))
	})
})
