package main

import (
	"github.com/extropy-eng/formae-plugin-kiac/adapters/formae"
	"github.com/extropy-eng/formae-plugin-kiac/adapters/kiac"
	"github.com/extropy-eng/formae-plugin-kiac/application"
	"github.com/platform-engineering-labs/formae/pkg/plugin/sdk"
)

func main() {
	cli := kiac.KiacCli{}
	app := application.New(cli, cli, cli, cli, cli, cli)
	plugin := formae.NewPlugin(app)
	sdk.RunWithManifest(&plugin, sdk.RunConfig{})
}
