package infrared

import (
	"github.snooguts.net/reddit-go/devx-infrared-defaults/servicefoundation"
	"github.snooguts.net/reddit-go/infrared-generator/infragen"
	"github.snooguts.net/reddit-go/infrared-generator/infragen/unstable/infragenmain"
)

func main() {
	infragenmain.Run(Generate)
}

// Generate controls the generation of Infrared v2 configs for this repository.
func Generate(gen *infragen.Generator) {
	servicefoundation.LibraryGenerate(gen,
		servicefoundation.WithNoDefaultCodeOwner(),
		servicefoundation.WithCodeOwner("*", "@reddit-go/core-platform @reddit-go/storage"),
	)
}
