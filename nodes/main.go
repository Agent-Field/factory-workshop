// Command station is one station of the software factory. The same binary runs as
// every node; NODE_ROLE picks which:
//
//	coder     coder.write      write or fix a pull request for an issue
//	reviewer  reviewer.review  judge a pull request it did not write
//	planner   planner.plan     turn an issue into a plan a coder can follow
//	factory   factory.*        the pipelines that move an issue through the stations
//
// Every station is one coding-agent (harness) call in a fresh clone of the
// repository. The factory node writes no code: it only calls the others.
//
// Settings (environment):
//
//	NODE_ROLE           coder, reviewer, planner or factory
//	AGENTFIELD_URL      control plane            (default http://localhost:8080)
//	AGENT_CALLBACK_URL  how the control plane reaches this node
//	MODEL               model for this station   (default deepseek/deepseek-v4.1-flash)
//	OPENROUTER_API_KEY  model key
//	GH_TOKEN            GitHub token with repo access (read by gh)
package main

import (
	"context"
	"log"
	"os"

	"github.com/Agent-Field/agentfield/sdk/go/agent"
)

const defaultModel = "deepseek/deepseek-v4.1-flash"

func main() {
	role := os.Getenv("NODE_ROLE")
	app, err := agent.New(agent.Config{
		NodeID:        env("AGENT_NODE_ID", role),
		Version:       "0.2.0",
		AgentFieldURL: env("AGENTFIELD_URL", "http://localhost:8080"),
		ListenAddress: env("AGENT_LISTEN", ":8001"),
		PublicURL:     env("AGENT_CALLBACK_URL", "http://localhost:8001"),
		HarnessConfig: &agent.HarnessConfig{
			Provider: "codeaf",
			Model:    env("MODEL", defaultModel),
			MaxTurns: 60,
			Timeout:  1800,
			Env:      map[string]string{"OPENROUTER_API_KEY": os.Getenv("OPENROUTER_API_KEY")},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	switch role {
	case "coder":
		registerCoder(app)
	case "reviewer":
		registerReviewer(app)
	case "planner":
		registerPlanner(app)
	case "factory":
		registerFactory(app)
	default:
		log.Fatalf("NODE_ROLE must be coder, reviewer, planner or factory, got %q", role)
	}

	log.Printf("%s node up, model %s", role, env("MODEL", defaultModel))
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
