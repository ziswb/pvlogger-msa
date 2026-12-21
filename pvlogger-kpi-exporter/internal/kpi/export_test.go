package kpi

import (
	"math"
	"os"
	"testing"

	"pvlogger-kpi-exporter/internal/file"
)

func TestMain(m *testing.M) {
	_ = os.Setenv("TZ", "Europe/Zurich")
	os.Exit(m.Run())
}

func TestMapToExportRecord_PowerConversion(t *testing.T) {
	kpis := &Values{
		CreatedAt:           1709208000000, // 2024-02-29 in millis
		SolarPower:          5.5,
		SolarToGridPower:    2.0,
		GridToHousePower:    1.5,
		DailyEnergyYield:    10.0,
		DailyEnergyExported: 4.0,
		DailyEnergyImported: 3.0,
		DailyEnergyConsumed: 9.0,
	}

	record := MapToExportRecord("site", &Export{Latest: kpis, Average: &AveragePower{}})

	if record.CurrentData.ProdAktW != 5500 {
		t.Errorf("ProdAktW: expected 5500, got %f", record.CurrentData.ProdAktW)
	}
	if record.CurrentData.VerkAktW != 2000 {
		t.Errorf("VerkAktW: expected 2000, got %f", record.CurrentData.VerkAktW)
	}
	if record.CurrentData.KaufAktW != 1500 {
		t.Errorf("KaufAktW: expected 1500, got %f", record.CurrentData.KaufAktW)
	}
}

func TestMapToExportRecord_ConsumptionIsMeasuredConsumption(t *testing.T) {
	kpis := &Values{
		SolarPower:        4.0,
		SolarToGridPower:  0.0, // nothing exported ...
		GridToHousePower:  0.0, // ... nothing imported: the house runs on solar
		SolarToHousePower: 2.5,
		OwnConsumption:    2.5,
	}

	record := MapToExportRecord("site", &Export{Latest: kpis, Average: &AveragePower{}})

	// Was export + import (= 0 W here); now the measured consumption.
	expected := 2500.0
	if record.CurrentData.VerbAktW != expected {
		t.Errorf("VerbAktW: expected %f, got %f", expected, record.CurrentData.VerbAktW)
	}
}

func TestMapToExportRecord_DailyEnergyConversion(t *testing.T) {
	kpis := &Values{
		DailyEnergyYield:    12.5,
		DailyEnergyExported: 6.3,
		DailyEnergyImported: 2.1,
		DailyEnergyConsumed: 8.3,
	}

	record := MapToExportRecord("site", &Export{Latest: kpis, Average: &AveragePower{}})

	if record.CurrentDayData.ProdTagWh != 12500 {
		t.Errorf("ProdTagWh: expected 12500, got %f", record.CurrentDayData.ProdTagWh)
	}
	if record.CurrentDayData.VerkTagWh != 6300 {
		t.Errorf("VerkTagWh: expected 6300, got %f", record.CurrentDayData.VerkTagWh)
	}
	if record.CurrentDayData.KaufTagWh != 2100 {
		t.Errorf("KaufTagWh: expected 2100, got %f", record.CurrentDayData.KaufTagWh)
	}
	if record.CurrentDayData.VerbTagWh != 8300 {
		t.Errorf("VerbTagWh: expected 8300, got %f", record.CurrentDayData.VerbTagWh)
	}
}

func TestMapToExportRecord_ZeroValues(t *testing.T) {
	kpis := &Values{}

	record := MapToExportRecord("site", &Export{Latest: kpis, Average: &AveragePower{}})

	if record.CurrentData.ProdAktW != 0 {
		t.Errorf("ProdAktW: expected 0, got %f", record.CurrentData.ProdAktW)
	}
	if record.CurrentData.VerkAktW != 0 {
		t.Errorf("VerkAktW: expected 0, got %f", record.CurrentData.VerkAktW)
	}
	if record.CurrentData.KaufAktW != 0 {
		t.Errorf("KaufAktW: expected 0, got %f", record.CurrentData.KaufAktW)
	}
	if record.CurrentData.VerbAktW != 0 {
		t.Errorf("VerbAktW: expected 0, got %f", record.CurrentData.VerbAktW)
	}
	if record.CurrentDayData.ProdTagWh != 0 {
		t.Errorf("ProdTagWh: expected 0, got %f", record.CurrentDayData.ProdTagWh)
	}
}

func TestMapToExportRecord_FractionalValues(t *testing.T) {
	kpis := &Values{
		SolarPower:       0.123,
		SolarToGridPower: 0.456,
		GridToHousePower: 0.789,
		OwnConsumption:   0.321,
	}

	record := MapToExportRecord("site", &Export{Latest: kpis, Average: &AveragePower{}})

	if math.Abs(record.CurrentData.ProdAktW-123.0) > 0.001 {
		t.Errorf("ProdAktW: expected 123.0, got %f", record.CurrentData.ProdAktW)
	}
	if math.Abs(record.CurrentData.VerkAktW-456.0) > 0.001 {
		t.Errorf("VerkAktW: expected 456.0, got %f", record.CurrentData.VerkAktW)
	}
	if math.Abs(record.CurrentData.KaufAktW-789.0) > 0.001 {
		t.Errorf("KaufAktW: expected 789.0, got %f", record.CurrentData.KaufAktW)
	}
	expectedVerb := 321.0
	if math.Abs(record.CurrentData.VerbAktW-expectedVerb) > 0.001 {
		t.Errorf("VerbAktW: expected %f, got %f", expectedVerb, record.CurrentData.VerbAktW)
	}
}

func TestMapToExportRecord_HasTimestamp(t *testing.T) {
	kpis := &Values{
		CreatedAt: 1709208000000,
	}

	record := MapToExportRecord("site", &Export{Latest: kpis, Average: &AveragePower{}})

	if record.LastUpdateTime == "" {
		t.Error("LastUpdateTime should not be empty")
	}
}

// The receiver's contract (ADR-0021): key names, their order and the number
// format. The expected text is what the exporter produced before the key prefix
// became configuration (backlog 63), with the prefix swapped for "site", plus
// the *_avg_w keys after the *_akt_w keys (amended 2026-12-21).
func TestExportRecord_WireFormat(t *testing.T) {
	v := &Values{CreatedAt: 1760994900123, SolarPower: 4.25, SolarToGridPower: 1.5, GridToHousePower: 0.125,
		OwnConsumption: 2.75, DailyEnergyYield: 21.5, DailyEnergyExported: 9.25, DailyEnergyImported: 3.0625,
		DailyEnergyConsumed: 15.3125}
	avg := &AveragePower{Samples: 5, SolarPower: 4.1234, SolarToGridPower: 1.4996, GridToHousePower: 0.1, OwnConsumption: 2.6005}
	got, err := file.Encode(MapToExportRecord("site", &Export{Latest: v, Average: avg}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "lastUpdateTime": "2025-10-20 23:15:00",
  "currentData": {
    "site_prod_akt_w": 4250,
    "site_verk_akt_w": 1500,
    "site_kauf_akt_w": 125,
    "site_verb_akt_w": 2750,
    "site_prod_avg_w": 4123,
    "site_verk_avg_w": 1500,
    "site_kauf_avg_w": 100,
    "site_verb_avg_w": 2601
  },
  "currentDayData": {
    "site_prod_tag_wh": 21500,
    "site_verk_tag_wh": 9250,
    "site_kauf_tag_wh": 3062.5,
    "site_verb_tag_wh": 15312.5
  }
}
`
	if string(got) != want {
		t.Fatalf("wire format changed:\n got: %s\nwant: %s", got, want)
	}
}

func TestMapToExportRecord_AveragesInWholeWatts(t *testing.T) {
	export := &Export{
		Latest:  &Values{SolarPower: 5.0, OwnConsumption: 1.0},
		Average: &AveragePower{SolarPower: 0.12349, SolarToGridPower: 0.0005, GridToHousePower: 1.2, OwnConsumption: 0.40049},
	}

	cd := MapToExportRecord("site", export).CurrentData

	// Latest and mean are independent: the akt values stay the latest reading.
	if cd.ProdAktW != 5000 || cd.VerbAktW != 1000 {
		t.Errorf("akt values changed: prod %f, verb %f", cd.ProdAktW, cd.VerbAktW)
	}
	for name, got := range map[string][2]float64{
		"ProdAvgW": {cd.ProdAvgW, 123}, "VerkAvgW": {cd.VerkAvgW, 1}, "KaufAvgW": {cd.KaufAvgW, 1200}, "VerbAvgW": {cd.VerbAvgW, 400},
	} {
		if got[0] != got[1] {
			t.Errorf("%s: expected %v, got %v", name, got[1], got[0])
		}
	}
}
