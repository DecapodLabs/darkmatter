//go:build bundled_runtime

package bundle

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
)

//go:embed payload/manifest.json payload/pincher.gz payload/amnion.gz payload/decapod.gz payload/THIRD_PARTY_NOTICES.md
var embeddedPayload embed.FS

func IsBundledBuild() bool {
	return true
}

func defaultManagerOptions() (Options, error) {
	manifestRaw, err := fs.ReadFile(embeddedPayload, "payload/manifest.json")
	if err != nil {
		return Options{}, fmt.Errorf("read embedded bundle manifest: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal(manifestRaw, &manifest); err != nil {
		return Options{}, fmt.Errorf("parse embedded bundle manifest: %w", err)
	}
	sum := sha256.Sum256(manifestRaw)

	payloads := make(map[string][]byte, len(knownOrder))
	for _, name := range knownOrder {
		raw, err := fs.ReadFile(embeddedPayload, "payload/"+name+".gz")
		if err != nil {
			return Options{}, fmt.Errorf("read embedded %s payload: %w", name, err)
		}
		payloads[name] = raw
	}
	notices, _ := fs.ReadFile(embeddedPayload, "payload/THIRD_PARTY_NOTICES.md")

	return Options{
		Bundled:        true,
		Manifest:       manifest,
		ManifestDigest: hex.EncodeToString(sum[:]),
		Payloads:       payloads,
		Notices:        string(notices),
	}, nil
}
