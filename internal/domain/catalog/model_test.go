package catalog

import (
	"testing"
	"time"
)

func TestSourceTransitionAndSchemaValidation(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	source, err := NewSource("src-demo", "tenant-demo", "Demo", "http", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := source.Transition(SourcePaused, 1, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if source.Status != SourcePaused || source.Version != 2 {
		t.Fatalf("unexpected source state: %+v", source)
	}
	if err := source.Transition(SourcePaused, 2, now); err == nil {
		t.Fatal("expected invalid transition")
	}
	minimum, maximum := 0.0, 100.0
	schema := Schema{SensorID: "sensor-1", Version: 1, Fields: []MeasurementPoint{{ID: "point-1", SensorID: "sensor-1", Key: "temperature", Name: "Temperature", UnitSymbol: "celsius", FieldType: FieldNumber, MinValue: &minimum, MaxValue: &maximum, Required: true}}}
	if err := ValidateSchema(schema); err != nil {
		t.Fatal(err)
	}
	schema.Fields = append(schema.Fields, schema.Fields[0])
	if err := ValidateSchema(schema); err == nil {
		t.Fatal("expected duplicate field rejection")
	}
}
