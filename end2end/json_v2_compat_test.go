//go:build go1.27

package end2end

import (
	"bytes"
	jsonv1 "encoding/json"
	jsonv2 "encoding/json/v2"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestTugQLFixtureJSONV2Parity(t *testing.T) {
	for _, name := range []string{"forward-alias", "unknown-alias"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "testdata", "joins", name+".error.json"))
			if err != nil {
				t.Fatal(err)
			}
			var legacy, migrated struct{ Category, Path string }
			if err := jsonv1.Unmarshal(data, &legacy); err != nil {
				t.Fatal(err)
			}
			if err := jsonv2.Unmarshal(data, &migrated, jsonv1.DefaultOptionsV1()); err != nil {
				t.Fatal(err)
			}
			if legacy != migrated || migrated.Category == "" || migrated.Path == "" {
				t.Fatalf("fixture diagnostic changed: got %#v, want %#v", migrated, legacy)
			}
		})
	}
	data, err := os.ReadFile(filepath.Join("..", "testdata", "joins", "chinook-nested.rows.json"))
	if err != nil {
		t.Fatal(err)
	}
	var legacy, migrated []map[string]any
	if err := jsonv1.Unmarshal(data, &legacy); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.Unmarshal(data, &migrated, jsonv1.DefaultOptionsV1()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(legacy, migrated) {
		t.Fatalf("fixture row types or values changed: got %#v, want %#v", migrated, legacy)
	}
	want, err := jsonv1.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	got, err := jsonv2.Marshal(migrated, jsonv1.DefaultOptionsV1())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("fixture wire bytes changed: got %s, want %s", got, want)
	}
}
