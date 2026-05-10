// Package jsonvalidator implements event.Validator on top of JSON
// Schema files - one file per event type, named like
// "<event_type>.schema.json".
package jsonvalidator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v5"

	"github.com/purvinp5-devx/event-processor/internal/domain/event"
)

type Validator struct {
	schemas map[string]*jsonschema.Schema
}

// Load reads every *.schema.json file under dir and indexes it by the
// event_type encoded in its filename. Filename is the contract -
// that's how new event types get added without any code changes.
func Load(dir string) (*Validator, error) {
	matches, err := filepath.Glob(filepath.Join(dir, "*.schema.json"))
	if err != nil {
		return nil, fmt.Errorf("glob contracts: %w", err)
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no schemas found in %s", dir)
	}

	c := jsonschema.NewCompiler()
	v := &Validator{schemas: make(map[string]*jsonschema.Schema, len(matches))}

	for _, p := range matches {
		raw, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", p, err)
		}
		eventType := strings.TrimSuffix(filepath.Base(p), ".schema.json")

		if err := c.AddResource(p, bytes.NewReader(raw)); err != nil {
			return nil, fmt.Errorf("add %s: %w", p, err)
		}
		s, err := c.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("compile %s: %w", p, err)
		}
		v.schemas[eventType] = s
	}
	return v, nil
}

// Validate satisfies event.Validator.
//
// We always validate against the original raw bytes rather than
// re-encoding the parsed envelope. The schema cares about wire shape;
// re-encoding can shift number formatting or hide an
// additionalProperties violation we actually want to catch.
func (v *Validator) Validate(env event.Envelope) event.ValidationResult {
	s, ok := v.schemas[env.Type()]
	if !ok {
		return event.ValidationResult{
			Errors: []string{fmt.Sprintf("unknown event_type %q", env.Type())},
		}
	}

	var doc any
	if err := json.Unmarshal(env.Raw(), &doc); err != nil {
		// Envelope was already parsed upstream, so this branch is rare.
		// If the bytes somehow aren't JSON anymore, surface it cleanly.
		return event.ValidationResult{
			Errors: []string{"invalid json: " + err.Error()},
		}
	}

	if err := s.Validate(doc); err != nil {
		return event.ValidationResult{Errors: flatten(err)}
	}
	return event.ValidationResult{Valid: true}
}

// flatten walks the validator's error tree and returns one string per
// leaf problem. The default error is one big nested message which is no
// fun to read.
func flatten(err error) []string {
	ve, ok := err.(*jsonschema.ValidationError)
	if !ok {
		return []string{err.Error()}
	}

	var out []string
	var walk func(*jsonschema.ValidationError)
	walk = func(n *jsonschema.ValidationError) {
		if len(n.Causes) == 0 {
			loc := n.InstanceLocation
			if loc == "" {
				loc = "/"
			}
			out = append(out, fmt.Sprintf("%s: %s", loc, n.Message))
			return
		}
		for _, c := range n.Causes {
			walk(c)
		}
	}
	walk(ve)
	if len(out) == 0 {
		out = append(out, ve.Error())
	}
	return out
}
