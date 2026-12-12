package services

import (
	"pvlogger-shared-modbus/kpirun"

	"github.com/google/uuid"
)

// CollectAndAggregateKpis is one per-minute run: the shared KPI reading under
// a fresh jobId (ADR-0016).
func CollectAndAggregateKpis() error {
	return kpirun.CollectAndAggregate(uuid.New().String())
}
