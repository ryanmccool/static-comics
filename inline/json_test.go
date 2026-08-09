package inline

import (
	"encoding/json"
	"testing"
)

func TestMangaJSONRetainsMangalCompatibilityField(t *testing.T) {
	data, err := json.Marshal(&Manga{})
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if _, ok := fields["mangal"]; !ok {
		t.Fatalf("JSON output = %s, want mangal field", data)
	}
	if _, ok := fields["static-comics"]; ok {
		t.Fatalf("JSON output = %s, unexpectedly contains static-comics field", data)
	}
}
