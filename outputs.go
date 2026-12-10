package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"

	"github.com/circleci-functions/setup-netlify/handoff"
	"github.com/circleci-functions/setup-netlify/netlify"
)

// outputs are the values deploy, wait-for-preview, promote and rollback hand to
// later steps in the job, read with ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: "url", Type: "string", Description: "https:// address of the deploy."},
	{Name: "id", Type: "string", Description: "ID of the deploy."},
	{Name: "admin-url", Type: "string", Description: "The deploy's page in the Netlify app, with the build log."},
}

// publish hands the deploy to later steps, as environment variables and as
// outputs.
func publish(ctx context.Context, client *sdk.Client, command string, d netlify.Deploy, url string, published bool) error {
	link, err := handoff.Publish(ctx, client, command, d, url, published, os.Stderr)
	if err != nil {
		return err
	}
	return setOutputs(ctx, client, link)
}

// publishFailure sets the outputs of a deploy that did not succeed, so a later
// step that runs after a failure can still link its build log, and returns err.
// A failure to set them is reported, but never replaces err.
func publishFailure(ctx context.Context, client *sdk.Client, d netlify.Deploy, url string, err error) error {
	if d.ID == "" {
		return err
	}
	if oerr := setOutputs(ctx, client, handoff.LinkOf(d, url)); oerr != nil {
		fmt.Fprintf(os.Stderr, "setup-netlify: %v\n", oerr)
	}
	return err
}

// setOutputs sets the outputs of a deploy that has a value. A run outside a job
// is not an error.
func setOutputs(ctx context.Context, client *sdk.Client, link handoff.Link) error {
	for _, o := range []struct{ name, value string }{
		{"url", link.URL},
		{"id", link.ID},
		{"admin-url", link.AdminURL},
	} {
		if o.value == "" {
			continue
		}
		if err := setOutput(ctx, client, o.name, o.value); err != nil {
			return err
		}
	}
	return nil
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
