package infrared

import (
	"github.snooguts.net/reddit-go/infrared-domain-droneci/droneci"
	"github.snooguts.net/reddit-go/infrared-domain-github/github"
	"github.snooguts.net/reddit-go/infrared-domain-go-library/golib"
	"github.snooguts.net/reddit-go/infrared-domain-renovate/renovate"
	"github.snooguts.net/reddit-go/infrared-generator/domains/infrared/infraredci"
	"github.snooguts.net/reddit-go/infrared-generator/infragen"
	"github.snooguts.net/reddit-go/infrared-generator/infragen/unstable/infragenmain"
)

func main() {
	infragenmain.Run(Generate)
}

// Generate controls the generation of Infrared v2 configs for this repository.
func Generate(gen *infragen.Generator) {
	github.NewRepo(gen,
		github.WithWorkdayTeam("RT1093", "Core Platform"),
	)

	golib.New(gen, golib.WithBackwardsCompatibilityCheck(false))
	renovate.NewConfig(gen)
	github.CodeOwnersFor(gen).AddOwners(
		github.RootOwners("@reddit-go/core-platform", "@reddit-go/storage"),
	)
	github.GitIgnoreForRoot(gen).IgnorePatterns(golib.GitIgnoreCommon...)

	droneci.For(gen).Add(
		infraredci.NewCodegenCheckPipeline("Infrared v2"),
	)
}
