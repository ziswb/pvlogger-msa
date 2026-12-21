package kpi

type Values struct {
	CreatedAt              int64   `json:"createdAt"`
	SolarPower             float64 `json:"solarPower"`
	GridPower              float64 `json:"gridPower"`
	SolarToHousePower      float64 `json:"solarToHousePower"`
	GridToHousePower       float64 `json:"gridToHousePower"`
	SolarToGridPower       float64 `json:"solarToGridPower"`
	OwnConsumption         float64 `json:"ownConsumption"`
	DailyEnergyYield       float64 `json:"dailyEnergyYield"`
	DailyEnergySelfCovered float64 `json:"dailyEnergySelfCovered"`
	DailyEnergyExported    float64 `json:"dailyEnergyExported"`
	DailyEnergyImported    float64 `json:"dailyEnergyImported"`
	DailyEnergyConsumed    float64 `json:"dailyEnergyConsumed"`
}

// AveragePower is the data accessor's mean of the KPI rows' powers (kW) in
// (from, until], epoch millis; Samples is how many rows went into it.
type AveragePower struct {
	From             int64   `json:"from"`
	Until            int64   `json:"until"`
	Samples          int     `json:"samples"`
	SolarPower       float64 `json:"solarPower"`
	SolarToGridPower float64 `json:"solarToGridPower"`
	GridToHousePower float64 `json:"gridToHousePower"`
	OwnConsumption   float64 `json:"ownConsumption"`
}

// Export is what one export file is made of.
type Export struct {
	Latest  *Values
	Average *AveragePower
}
