package common

import (
	"errors"
	"fmt"
)

// Error types that can be checked higher up in the caller chain
var (
	ErrPermissionDenied              = errors.New("permission denied, try again with sudo")
	ErrNoActiveEngine                = errors.New("no active engine")
	ErrEngineNoRuntime               = errors.New("engine has no runtime")
	ErrNoActiveModel                 = errors.New("no active model")
	ErrNoOpenAiServer                = errors.New("no OpenAI server available")
	ErrOpenAiServerNoUrl             = errors.New("openai server has no URL")
	ErrInsufficientDiskSpaceForModel = errors.New("insufficient disk space for the selected model")
	ErrInsufficientMemoryForModel    = errors.New("insufficient memory for the selected model")
	ErrSystemMemoryUnavailable       = errors.New("system memory information unavailable")
	ErrNoSuitableGpuDevice           = errors.New("no suitable GPU device found")
	ErrNoPromptResponse              = errors.New("no response to the prompt could be read")
	ErrNoCompatibleModel             = errors.New("no compatible model for the selected engine")
)

func ErrNoCompatibleModelForEngine(engine string) error {
	return fmt.Errorf("cannot find a model for %q that fits system requirements: pick a model manually", engine)
}

// Strings that are commonly used in error chains, but should not be used as error types
const (
	LookingUpActiveEngine         = "looking up active engine"
	LookingUpActiveModel          = "looking up active model"
	LoadingEngineManifest         = "loading engine manifest"
	LoadingModelManifests         = "loading model manifests"
	InsufficientDiskSpaceForModel = "insufficient disk space for the selected model"
	InsufficientMemoryForModel    = "insufficient memory for the selected model"
	NoSuitableGpuDevice           = "no suitable GPU device found"
)
