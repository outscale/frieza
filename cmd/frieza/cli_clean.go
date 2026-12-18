package main

import (
	"context"
	"log"
	"slices"
	"time"

	. "github.com/outscale/frieza/internal/common"
	"github.com/teris-io/cli"
)

func cliClean() cli.Command {
	return cli.NewCommand("clean", "delete created resources since a specific snapshot").
		WithOption(cli.NewOption("plan", "Only show what resource would be deleted").WithType(cli.TypeBool)).
		WithOption(cli.NewOption("timeout", "Exit with error after a specific duration (ex: 30s, 5m, 1.5h)").WithType(cli.TypeString)).
		WithOption(cliJson()).
		WithOption(cli.NewOption("auto-approve", "Approve resource deletion without confirmation").WithType(cli.TypeBool)).
		WithArg(cli.NewArg("snapshot_name", "snapshot")).
		WithOption(cliConfigPath()).
		WithOption(cliDebug()).
		WithOption(cli.NewOption("bypass-deletion-protection", "Disable API deletion protection before deleting supported resources").WithType(cli.TypeBool)).
		WithAction(func(args []string, options map[string]string) int {
			setupDebug(options)
			plan := options["plan"] == "true"
			autoApprove := options["auto-approve"] == "true"
			jsonOutput := options["json"] == "true"
			bypassDeletionProtection := options["bypass-deletion-protection"] == "true"
			timeout := "10m"
			if len(options["timeout"]) > 0 {
				timeout = options["timeout"]
			}

			clean(options["config"], &args[0], plan, autoApprove, jsonOutput, bypassDeletionProtection, timeout)
			return 0
		})
}

func clean(customConfigPath string, snapshotName *string, plan, autoApprove, jsonOutput, bypassDeletionProtection bool, timeout string) {
	var configPath *string
	if jsonOutput && !autoApprove {
		cliFatalf(true, "Cannot use --json option without --auto-approve")
	}
	if len(customConfigPath) > 0 {
		configPath = &customConfigPath
	}
	config, err := ConfigLoadWithDefault(configPath)
	if err != nil {
		cliFatalf(jsonOutput, "Cannot load configuration: %s", err.Error())
	}
	snapshot, err := SnapshotLoad(*snapshotName, config)
	if err != nil {
		cliFatalf(jsonOutput, "Error load snapshot %s: %s", *snapshotName, err.Error())
	}

	ctx := context.Background()

	destroyer := NewDestroyer()
	objectsCount := 0

	for _, data := range snapshot.Data {
		profile, err := config.GetProfile(data.Profile)
		if err != nil {
			cliFatalf(jsonOutput, "Error while getting profile %s: %s", data.Profile, err.Error())
		}

		providers, err := ProviderNew(*profile)
		if err != nil {
			cliFatalf(jsonOutput, "Error initializing profile %s: %s", data.Profile, err.Error())
		}

		idx := slices.IndexFunc(providers, func(p Provider) bool {
			return p.Name() == data.Provider
		})
		if idx == -1 {
			continue
		}

		provider := &providers[idx]
		if snapshot.Captured {
			objectsCount += ObjectsCount(&data.Objects)
			destroyer.add(profile, provider, &data.Objects)
			continue
		}
		currentObjects, err := ReadObjects(ctx, provider, snapshot.Filters)
		if err != nil {
			log.Fatalf("Error reading objects: %v", err)
		}

		diff := NewDiff()
		diff.Build(&data.Objects, &currentObjects)
		objectsCount += ObjectsCount(&diff.Created)
		destroyer.add(profile, provider, &diff.Created)
	}

	destroyer.print(jsonOutput)
	if plan || objectsCount == 0 {
		return
	}
	if jsonOutput {
		disableLogs()
	}
	message := "Do you really want to delete newly created resources?\n" +
		"  Frieza will delete all resources shown above."
	if !confirmAction(&message, autoApprove) {
		log.Fatal("Clean canceled")
	}

	options := DeleteOptions{
		BypassDeletionProtection: bypassDeletionProtection,
	}

	tout, err := time.ParseDuration(timeout)
	if err != nil {
		log.Fatal("Could not parse timeout: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, tout)
	defer cancel()

	destroyer.run(ctx, options)
}
