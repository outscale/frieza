package main

import (
	"log"

	"github.com/outscale/frieza/internal/common"
	"github.com/outscale/frieza/internal/proxy"
	"github.com/teris-io/cli"
)

func cliProxy() cli.Command {
	return cli.NewCommand("proxy", "capture created resources by running a MITM proxy").
		WithArg(cli.NewArg("capture_name", "capture name, unique per run")).
		WithArg(cli.NewArg("profile", "profile")).
		WithOption(cli.NewOption("listen", "proxy listen address (ex: 127.0.0.1:8888)").WithType(cli.TypeString)).
		WithOption(cli.NewOption("ca-cert", "path to the proxy CA certificate").WithType(cli.TypeString)).
		WithOption(cli.NewOption("ca-key", "path to the proxy CA private key").WithType(cli.TypeString)).
		WithOption(cliConfigPath()).
		WithOption(cliDebug()).
		WithAction(func(args []string, options map[string]string) int {
			setupDebug(options)
			listen := "127.0.0.1:8888"
			if len(options["listen"]) > 0 {
				listen = options["listen"]
			}
			proxyServe(options["config"], args[0], args[1], listen, options["ca-cert"], options["ca-key"])
			return 0
		})
}

func proxyServe(customConfigPath, captureName, profileName, listen, caCertPath, caKeyPath string) {
	var configPath *string
	if len(customConfigPath) > 0 {
		configPath = &customConfigPath
	}
	config, err := common.ConfigLoadWithDefault(configPath)
	if err != nil {
		cliFatalf(false, "Cannot load configuration: %s", err.Error())
	}
	profile, err := config.GetProfile(profileName)
	if err != nil {
		cliFatalf(false, "Error while getting profile %s: %s", profileName, err.Error())
	}
	opts := proxy.Options{
		Listen:     listen,
		Capture:    captureName,
		Profile:    profile,
		Config:     config,
		CaCertPath: caCertPath,
		CaKeyPath:  caKeyPath,
	}
	if err := proxy.Serve(opts); err != nil {
		log.Fatalf("proxy: %s", err.Error())
	}
}
