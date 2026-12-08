package main

import (
	"context"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk/sdktest"

	"github.com/circleci-functions/setup-netlify/handoff"
)

func TestSetOutputs(t *testing.T) {
	cases := []struct {
		name string
		link handoff.Link
		want map[string]any
	}{
		{
			name: "full deploy",
			link: handoff.Link{URL: "https://abc--site.netlify.app", ID: "abc", AdminURL: "https://app.netlify.com/projects/site/deploys/abc"},
			want: map[string]any{
				"url":       "https://abc--site.netlify.app",
				"id":        "abc",
				"admin-url": "https://app.netlify.com/projects/site/deploys/abc",
			},
		},
		{
			name: "no admin address",
			link: handoff.Link{URL: "https://site.netlify.app", ID: "abc"},
			want: map[string]any{"url": "https://site.netlify.app", "id": "abc"},
		},
		{
			name: "nothing to set",
			want: map[string]any{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := sdktest.NewServer(t)
			assert.NilError(t, setOutputs(context.Background(), srv.Client(), tc.link))
			assert.Check(t, cmp.DeepEqual(srv.Outputs(), tc.want))
		})
	}
}

func TestSetOutputsAreDeclared(t *testing.T) {
	srv := sdktest.NewServer(t)
	link := handoff.Link{URL: "u", ID: "i", AdminURL: "a"}
	assert.NilError(t, setOutputs(context.Background(), srv.Client(), link))
	declared := map[string]bool{}
	for _, o := range outputs {
		declared[o.Name] = true
	}
	for name := range srv.Outputs() {
		assert.Check(t, declared[name], "output %s is set but not declared", name)
	}
}

func TestOutputsAreValid(t *testing.T) {
	err := functionyaml.Validate(functionyaml.Descriptor{Name: "setup-netlify", Outputs: outputs})
	assert.NilError(t, err)
}

func TestSetOutput_OutputsUnavailable(t *testing.T) {
	srv := sdktest.NewServer(t)
	srv.RefuseOutputs()

	err := setOutput(context.Background(), srv.Client(), outputs[0].Name, "value")
	assert.NilError(t, err)
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}
