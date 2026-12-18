//go:build !bundled_runtime

package bundle

import (
	"os"
	"strings"
)

func IsBundledBuild() bool {
	return false
}

func defaultManagerOptions() (Options, error) {

	return Options{
		Bundled: false,
		DevDir:  strings.TrimSpace(os.Getenv(DevComponentsEnvVar)),
	}, nil
}
