package kafka_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/claudioed/partner-onboarding/internal/adapters/outbound/kafka"
)

type dataSchema struct {
	Required   []string             `yaml:"required"`
	Properties map[string]yaml.Node `yaml:"properties"`
}

// Every published payload carries exactly what apis/asyncapi.yaml declares for
// it: all the required fields and nothing undeclared.
func TestPayloadsMatchTheAsyncAPIContract(t *testing.T) {
	raw, err := os.ReadFile("../../../../apis/asyncapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Channels map[string]struct {
			Address  string               `yaml:"address"`
			Messages map[string]yaml.Node `yaml:"messages"`
		} `yaml:"channels"`
		Components struct {
			Schemas map[string]dataSchema `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	channel := doc.Channels["partnerApplicationEvents"]
	if channel.Address != kafka.Topic || len(channel.Messages) != len(events()) {
		t.Fatalf("channel %q with %d messages", channel.Address, len(channel.Messages))
	}
	for name, ev := range events() {
		msgs, err := kafka.NewEncoder().Encode(ev)
		if err != nil {
			t.Fatal(err)
		}
		schema, ok := doc.Components.Schemas[name+"Data"]
		if !ok {
			t.Fatalf("%s: no %sData schema", name, name)
		}
		checkData(t, name, msgs[0].Value, schema)
	}
}

func checkData(t *testing.T, name string, value []byte, schema dataSchema) {
	t.Helper()
	var envelope struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(value, &envelope); err != nil {
		t.Fatal(err)
	}
	for _, field := range schema.Required {
		if _, ok := envelope.Data[field]; !ok {
			t.Errorf("%s: required field %s is missing", name, field)
		}
	}
	var undeclared []string
	for field := range envelope.Data {
		if _, ok := schema.Properties[field]; !ok {
			undeclared = append(undeclared, field)
		}
	}
	slices.Sort(undeclared)
	if len(undeclared) > 0 {
		t.Errorf("%s: undeclared fields %s", name, strings.Join(undeclared, ", "))
	}
}
