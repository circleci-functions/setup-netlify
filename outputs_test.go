package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/assert/cmp"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
	"github.com/circleci-functions/toolkit/sdk/sdktest"

	"github.com/circleci-functions/setup-netlify/handoff"
	"github.com/circleci-functions/setup-netlify/netlify"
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

func TestPublishFailure_KeepsTheOriginalError(t *testing.T) {
	srv := sdktest.NewServer(t)
	d := netlify.Deploy{ID: "dep_1"}
	failure := errors.New("deploy dep_1 failed")

	err := publishFailure(context.Background(), srv.Client(), d, "https://dep_1--my-site.netlify.app", failure)
	assert.Check(t, cmp.ErrorIs(err, failure))
	assert.Check(t, cmp.Equal(srv.Outputs()["id"], "dep_1"))
	assert.Check(t, cmp.Equal(srv.Outputs()["url"], "https://dep_1--my-site.netlify.app"))
}

func TestPublishFailure_NoDeploySetsNothing(t *testing.T) {
	srv := sdktest.NewServer(t)
	failure := errors.New("no deploy preview appeared")

	err := publishFailure(context.Background(), srv.Client(), netlify.Deploy{}, "", failure)
	assert.Check(t, cmp.ErrorIs(err, failure))
	assert.Check(t, cmp.Len(srv.Outputs(), 0))
}

func TestPublishFailure_OutputErrorDoesNotReplaceIt(t *testing.T) {
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	t.Cleanup(broken.Close)
	client := sdk.NewWithBaseURL(broken.URL)
	d := netlify.Deploy{ID: "dep_1"}
	failure := errors.New("deploy dep_1 failed")

	assert.Assert(t, setOutputs(context.Background(), client, handoff.LinkOf(d, "")) != nil, "setting outputs should fail against a broken server")
	err := publishFailure(context.Background(), client, d, "", failure)
	assert.Check(t, cmp.Equal(err, failure))
}
