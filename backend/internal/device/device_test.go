package device

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

var now = time.Unix(1798604100, 0)

func example(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../../modules/examples", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestExamplesAreValid(t *testing.T) {
	for _, name := range []string{"qingping-info.json", "lennox-info.json", "custom-info.json"} {
		if _, err := ParseInfo(example(t, name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, name := range []string{"qingping-state.json", "lennox-state.json", "offline-state.json"} {
		if _, err := ParseState(example(t, name), now); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if h, err := ParseHistory(example(t, "history.json"), now); err != nil || len(h) != 2 {
		t.Errorf("history: %d samples, %v", len(h), err)
	}
	i, _ := ParseInfo(example(t, "custom-info.json"))
	if i.Metrics[0].Unit != "°C" || i.Metrics[1].Label != "Radon" {
		t.Errorf("metrics = %+v", i.Metrics)
	}
}

func TestRejectsBadMessages(t *testing.T) {
	for _, s := range []string{
		``, `[]`,
		`{"version":2,"module":"a","name":"A","metrics":["co2"]}`,
		`{"version":1,"module":"a","name":"A","metrics":["radon"]}`,
		`{"version":1,"module":"a","name":"A","metrics":[]}`,
		`{"version":1,"module":"A b","name":"A","metrics":["co2"]}`,
	} {
		if _, err := ParseInfo([]byte(s)); err == nil {
			t.Errorf("info accepted: %s", s)
		}
	}
	for _, s := range []string{
		`{"online":true}`,
		`{"time":1798604074000,"online":true}`,
		`{"time":1798604074,"values":{"Bad Key":1}}`,
		`{"time":1798604074,"values":{"co2":"700"}}`,
	} {
		if _, err := ParseState([]byte(s), now); err == nil {
			t.Errorf("state accepted: %s", s)
		}
	}
}
