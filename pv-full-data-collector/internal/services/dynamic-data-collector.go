package services

import (
	"pv-logger/logging"
	"pvlogger-shared-modbus/collector"
	"pvlogger-shared-modbus/kpirun"
	"pvlogger-shared-modbus/model"
)

// sweepCategories are the register categories the hourly sweep reads.
var sweepCategories = []model.Category{model.DynamicCategory, model.AlarmCategory}

func FetchDynamicDataAndAggregateKpis() error {
	return runSweep(FetchModbusDynamicRegisterValues, func(jobId model.JobId) error {
		return kpirun.CollectAndAggregate(jobId.Id)
	})
}

// runSweep reads the registers, then ends the run with the shared KPI reading
// under the sweep's jobId (ADR-0016, backlog 68). The sweep does not read the
// meter's energy counters, so before backlog 68 its KPI row took today's
// energies from the newest fast row while carrying its own, later timestamp.
// The KPI reading stores this run's own raw KPI row and a fresh dongle block,
// so the KPI row comes from one reading, as fast's does. A failed sweep never
// aggregates.
func runSweep(fetch func() (*model.JobId, error), aggregateKpis func(model.JobId) error) error {
	jobId, err := fetch()
	if err != nil {
		return err
	}
	return aggregateKpis(*jobId)
}

func FetchModbusDynamicRegisterValues() (*model.JobId, error) {
	logging.Info("fetching modbus dynamic register values")
	service := collector.NewReadRegisterValuesService(sweepCategories)
	if err := service.ExecuteFetchRegisterValuesJob(); err != nil {
		return nil, err
	}
	return service.JobId(), nil
}
