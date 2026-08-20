package domain

import "testing"

func TestNormalizeLabelsCopiesAndCleansValues(t *testing.T) {
	labels := map[string]string{" Volcanic_Station ": " North ", "": "ignored", "empty": " "}
	got := NormalizeLabels(labels)
	if got["volcanic_station"] != "North" || len(got) != 1 {
		t.Fatalf("labels=%v", got)
	}
	got["volcanic_station"] = "changed"
	if labels[" Volcanic_Station "] != " North " {
		t.Fatal("source labels were mutated")
	}
}
