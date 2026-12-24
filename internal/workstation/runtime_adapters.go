package workstation

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const (
	RuntimeAdaptersSchemaVersion = "darkmatter.runtime_adapters.v1"

	AdapterHostProcess = "host_process"
	AdapterOCIConfined = "oci_confined"
	AdapterRemoteK8s   = "authorized_remote_k8s"
)

type RuntimeAdapterProfile struct {
	ID                     string `json:"id"`
	Label                  string `json:"label"`
	Available              bool   `json:"available"`
	Supported              bool   `json:"supported"`
	Status                 string `json:"status"` // ready | unavailable | unsupported_unconfigured
	BinaryPath             string `json:"binary_path,omitempty"`
	RequiresLinuxVMOnMacOS bool   `json:"requires_linux_vm_on_macos"`
	IsolationBoundary      string `json:"isolation_boundary"`
	OverheadNote           string `json:"overhead_note"`
	AutoClusterProvision   bool   `json:"auto_cluster_provisioning"`
	FallbackToWeaker       bool   `json:"fallback_to_weaker_isolation"`
}

type RuntimeAdapterInventory struct {
	SchemaVersion string                  `json:"schema_version"`
	HostOS        string                  `json:"host_os"`
	HostArch      string                  `json:"host_arch"`
	Adapters      []RuntimeAdapterProfile `json:"adapters"`
}

// InventoryRuntimeAdapters truthfully inventories available host, OCI, and
// authorized remote/Kubernetes execution adapters without implying native Linux
// namespaces on macOS or silently provisioning local clusters (#127).
func InventoryRuntimeAdapters() RuntimeAdapterInventory {
	isMac := runtime.GOOS == "darwin"

	ociBin := ""
	ociRuntime := ""
	for _, name := range []string{"podman", "docker"} {
		if p, err := exec.LookPath(name); err == nil {
			ociBin = p
			ociRuntime = name
			break
		}
	}
	ociAvail := ociBin != ""
	ociStatus := "unavailable"
	if ociAvail {
		ociStatus = "ready"
	}
	ociNote := "Shared immutable image layers via rootless OCI runtime; zero daemon-per-repo."
	if isMac {
		ociNote = "On macOS, OCI containers run inside a Linux VM (Lima/Podman/Docker Desktop) rather than native Linux namespaces; account for VM startup and RAM overhead."
	}

	k8sConfigured := strings.TrimSpace(os.Getenv("DARKMATTER_AUTHORIZED_REMOTE_K8S_CONTEXT")) != ""
	k8sStatus := "unsupported_unconfigured"
	if k8sConfigured {
		k8sStatus = "configured_requires_remote_auth"
	}

	return RuntimeAdapterInventory{
		SchemaVersion: RuntimeAdaptersSchemaVersion,
		HostOS:        runtime.GOOS,
		HostArch:      runtime.GOARCH,
		Adapters: []RuntimeAdapterProfile{
			{
				ID:                     AdapterHostProcess,
				Label:                  "Trusted Local Host Process (PTY / Worktree)",
				Available:              true,
				Supported:              true,
				Status:                 "ready",
				RequiresLinuxVMOnMacOS: false,
				IsolationBoundary:      "os_process_group_and_canonical_worktree_scope",
				OverheadNote:           "Minimal overhead (<15ms spawn, 0 VM tax). Explicitly labeled as local human shell; cannot mint governed proof.",
				AutoClusterProvision:   false,
				FallbackToWeaker:       false,
			},
			{
				ID:                     AdapterOCIConfined,
				Label:                  "Isolated OCI Container Profile (" + nonEmpty(ociRuntime, "docker/podman") + ")",
				Available:              ociAvail,
				Supported:              ociAvail,
				Status:                 ociStatus,
				BinaryPath:             ociBin,
				RequiresLinuxVMOnMacOS: isMac,
				IsolationBoundary:      "rootless_oci_container_explicit_mounts_and_limits",
				OverheadNote:           ociNote,
				AutoClusterProvision:   false,
				FallbackToWeaker:       false,
			},
			{
				ID:                     AdapterRemoteK8s,
				Label:                  "Authorized Remote / Kubernetes Workload Adapter",
				Available:              false,
				Supported:              k8sConfigured,
				Status:                 k8sStatus,
				RequiresLinuxVMOnMacOS: false,
				IsolationBoundary:      "remote_authorized_namespace_with_explicit_requests_and_limits",
				OverheadNote:           "Opt-in only when execution is already remote and authorized. Darkmatter never installs local Kubernetes or etcd.",
				AutoClusterProvision:   false,
				FallbackToWeaker:       false,
			},
		},
	}
}

type AdmissionDecision struct {
	Admitted         bool   `json:"admitted"`
	SelectedAdapter  string `json:"selected_adapter"`
	Reason           string `json:"reason"`
	FallbackOccurred bool   `json:"fallback_occurred"`
}

// EvaluateAdapterAdmission enforces fail-closed isolation admission (#127):
// if a stronger isolation profile (e.g. oci_confined or authorized_remote_k8s)
// is requested and unavailable, Darkmatter NEVER silently downgrades to host_process.
func EvaluateAdapterAdmission(requestedAdapter string, inv RuntimeAdapterInventory) AdmissionDecision {
	req := strings.TrimSpace(requestedAdapter)
	for _, a := range inv.Adapters {
		if a.ID != req {
			continue
		}
		if a.Available && a.Supported {
			return AdmissionDecision{
				Admitted:         true,
				SelectedAdapter:  a.ID,
				Reason:           "admitted",
				FallbackOccurred: false,
			}
		}
		return AdmissionDecision{
			Admitted:         false,
			SelectedAdapter:  "",
			Reason:           "requested_isolation_unavailable_no_downgrade:" + a.Status,
			FallbackOccurred: false,
		}
	}
	return AdmissionDecision{
		Admitted:         false,
		SelectedAdapter:  "",
		Reason:           "unknown_adapter_profile",
		FallbackOccurred: false,
	}
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
