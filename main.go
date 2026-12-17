// review-lab is a local Privateer teaching plugin. It makes no API calls.
package main

import (
	"embed"
	"fmt"
	"os"
	"strconv"

	"github.com/gemaraproj/go-gemara"
	"github.com/privateerproj/privateer-sdk/command"
	"github.com/privateerproj/privateer-sdk/config"
	"github.com/privateerproj/privateer-sdk/pluginkit"
)

//go:embed catalogs/*.yaml
var files embed.FS

const (
	name        = "review-lab"
	version     = "0.1.0"
	requirement = "TOUR.C01.AR01"
)

// A nil minimum means the sample observation could not be obtained.
type Payload struct{ Minimum *int }

func load(c *config.Config) (any, error) {
	raw, ok := c.Vars["approvals"].(string)
	if !ok {
		return nil, fmt.Errorf("approvals must be a quoted count or unavailable")
	}
	if raw == "unavailable" {
		return Payload{}, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return nil, fmt.Errorf("approvals must be a non-negative integer or unavailable")
	}
	return Payload{Minimum: &n}, nil
}

func RequireApproval(p Payload) (gemara.Result, string, gemara.ConfidenceLevel) {
	if p.Minimum == nil {
		return gemara.NeedsReview, "Review setting unavailable", gemara.Undetermined
	}
	if *p.Minimum == 0 {
		return gemara.Failed, "No approval required", gemara.High
	}
	return gemara.Passed, fmt.Sprintf("Required approvals: %d", *p.Minimum), gemara.High
}

type Step func(Payload) (gemara.Result, string, gemara.ConfidenceLevel)

func run() error {
	o := &pluginkit.EvaluationOrchestrator{PluginName: name, PluginVersion: version, PluginUri: "github.com/Ironankit525/tour-of-privateer"}
	o.AddLoader(load)
	o.AddRequiredVars([]string{"approvals"})
	if err := o.AddReferenceCatalogs("catalogs", files); err != nil {
		return err
	}
	suite := map[string][]Step{requirement: {RequireApproval}}
	if err := pluginkit.AddEvaluationSuiteTyped(o, "TOUR", nil, suite); err != nil {
		return err
	}
	return command.NewPluginCommands(name, version, "", "", o).Execute()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}
}
