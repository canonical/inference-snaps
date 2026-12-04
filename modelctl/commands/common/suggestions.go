package common

import (
	"fmt"

	"github.com/canonical/inference-snaps/modelctl/v2/internal/snap"
)

func SuggestServerStartup() string {
	return "Try again when the server is ready."
}

func SuggestServerLogs() string {

	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}

	// TODO: get app name dynamically
	serviceName := instanceName + ".server"

	return fmt.Sprintf("Run \"snap logs %s\" to see the server logs.", serviceName)
}

func SuggestStartServer() string {

	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}

	// TODO: get app name dynamically
	serviceName := instanceName + ".server"

	return fmt.Sprintf("Run \"sudo snap start %s\" to start the server.", serviceName)
}

func SuggestStartService(service string) string {

	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}

	serviceName := instanceName + "." + service

	return fmt.Sprintf("Run \"sudo snap start %s\" to start it.", serviceName)
}

func SuggestServiceManagement() string {

	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}

	return fmt.Sprintf("Use \"snap logs|start|stop|restart %v\" for service management.", instanceName)
}

func SuggestEngineInfo() string {
	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}

	return fmt.Sprintf("Use \"%v engine <engine>\" for more information about an engine.", instanceName)
}

func SuggestKeyNotFound(key string) string {
	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}

	return fmt.Sprintf("Use \"%s get\" to view available keys", instanceName)
}

func SuggestListModels(incompatibleModelsCount int, activeEngine string) string {
	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}
	var hintTemplate string
	if incompatibleModelsCount == 1 {
		hintTemplate = "There is %d other model which is not compatible with the active %s engine"
	} else {
		hintTemplate = "There are %d other models which are not compatible with the active %s engine"
	}
	command := fmt.Sprintf("%s models --all", instanceName)
	return fmt.Sprintf("Hint: "+hintTemplate+". Run %q to list them.",
		incompatibleModelsCount, activeEngine, command)
}

func SuggestNotEnoughSpaceForModel(activeEngine string) string {
	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}

	return fmt.Sprintf("Not enough disk space to install a model compatible with the %s engine. Run '%s use-engine --auto --verbose' for details", activeEngine, instanceName)
}

func SuggestNoActiveModel(activeEngine string) string {

	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}

	return fmt.Sprintf("No model for %s engine fits system requirements. Run '%s use-engine --auto --verbose' for details", activeEngine, instanceName)
}

// NoEngineSelected tells the user that no engine is selected and how to select one.
func NoEngineSelected() string {
	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}

	return fmt.Sprintf("No engine is selected. Run \"sudo %s use-engine --auto\" to select one.", instanceName)
}

// NoModelSelected tells the user that no model is selected and how to select one.
func NoModelSelected() string {
	instanceName := snap.InstanceName()
	if instanceName == "" { // not a snap
		instanceName = "<snap-instance-name>"
	}

	return fmt.Sprintf("No model is selected. Run \"%[1]s models\" to list the models, then \"sudo %[1]s use-model <model>\" to select one.", instanceName)
}

func SuggestBetterEngine(engine string) string {
	return fmt.Sprintf("The active engine is not the best fit for your machine. Try %s.", engine)
}

func SuggestNoCompatibleModel(newEngine string) string {

	return fmt.Sprintf("no model for %q fits system requirements, select a model manually.", newEngine)
}
