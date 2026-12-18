package sdlc

import (
	"sort"
	"strings"
	"time"

	"github.com/DecapodLabs/darkmatter/internal/manifold"
)

func CorrelateAndAggregate(anchor Anchor, statuses []ExtensionStatus, observations []Observation, hints *RepoHints, componentFilter string) AggregatedObservation {
	anchor.Normalize("")
	filterComp := strings.TrimSpace(componentFilter)

	agg := AggregatedObservation{
		SchemaVersion:      ObservationSchemaVersion,
		ReadOnly:           true,
		GrantsReadiness:    false,
		AuthorityBoundary:  AuthorityBoundary,
		ObservedAt:         time.Now().UTC().Format(time.RFC3339),
		Anchor:             anchor,
		ComponentFilter:    filterComp,
		Health:             aggregateHealth(statuses),
		Extensions:         append([]ExtensionStatus(nil), statuses...),
		IaCLocations:       []IaCLocation{},
		CIRuns:             []CIRunObservation{},
		RuntimeDeployments: []RuntimeDeployment{},
		TelemetrySignals:   []TelemetrySignal{},
		Correlations:       []CorrelationLink{},
		RepoHints:          hints,
	}

	type linkKey struct{ from, to, kind string }
	linkEv := map[linkKey]map[string]bool{}
	addLink := func(from, to, kind, evidence string) {
		from = strings.TrimSpace(from)
		to = strings.TrimSpace(to)
		kind = strings.TrimSpace(kind)
		if from == "" || to == "" || kind == "" || from == to {
			return
		}
		k := linkKey{from: from, to: to, kind: kind}
		if linkEv[k] == nil {
			linkEv[k] = map[string]bool{}
		}
		if ev := strings.TrimSpace(evidence); ev != "" {
			linkEv[k][ev] = true
		}
	}

	for _, obs := range observations {
		for _, loc := range obs.IaCLocations {
			if loc.ComponentID == "" && loc.Path != "" {
				loc.ComponentID = manifold.ComponentIDForPath(loc.Path)
			}
			for _, target := range loc.TargetComponents {
				rel := loc.RelationKind
				if rel == "" {
					rel = "infra_provisions"
				}
				addLink(loc.ComponentID, target, rel, loc.Path)
			}
			if filterComp == "" || matchesComponentIaC(loc, filterComp) {
				agg.IaCLocations = append(agg.IaCLocations, loc)
			}
		}

		for _, run := range obs.CIRuns {
			if filterComp == "" || run.ComponentID == filterComp || run.ComponentID == "" {
				agg.CIRuns = append(agg.CIRuns, run)
			}
		}

		for _, dep := range obs.RuntimeDeployments {
			if dep.ComponentID != "" {
				addLink("runtime/"+dep.Runtime, dep.ComponentID, "runtime_executes", dep.Name)
			}
			if filterComp == "" || dep.ComponentID == filterComp {
				agg.RuntimeDeployments = append(agg.RuntimeDeployments, dep)
			}
		}

		for _, sig := range obs.TelemetrySignals {
			if sig.ComponentID == "" && sig.Path != "" {
				sig.ComponentID = manifold.ComponentIDForPath(sig.Path)
			}
			if sig.ComponentID != "" && sig.Path != "" {
				addLink("telemetry/"+sig.Kind, sig.ComponentID, "telemetry_observes", sig.Path)
			}
			if filterComp == "" || sig.ComponentID == filterComp {
				agg.TelemetrySignals = append(agg.TelemetrySignals, sig)
			}
		}

		for _, link := range obs.Correlations {
			for _, ev := range link.Evidence {
				addLink(link.FromComponent, link.ToComponent, link.Kind, ev)
			}
			if len(link.Evidence) == 0 {
				addLink(link.FromComponent, link.ToComponent, link.Kind, "")
			}
		}
	}

	for k, evSet := range linkEv {
		if filterComp != "" && k.from != filterComp && k.to != filterComp {
			continue
		}
		evs := make([]string, 0, len(evSet))
		for ev := range evSet {
			evs = append(evs, ev)
		}
		sort.Strings(evs)
		if len(evs) > 8 {
			evs = evs[:8]
		}
		agg.Correlations = append(agg.Correlations, CorrelationLink{
			FromComponent: k.from,
			ToComponent:   k.to,
			Kind:          k.kind,
			Evidence:      evs,
		})
	}

	sortAggregatedObservation(&agg)
	agg.Summary = computeObservationSummary(&agg)
	return agg
}

func matchesComponentIaC(loc IaCLocation, comp string) bool {
	if loc.ComponentID == comp {
		return true
	}
	for _, t := range loc.TargetComponents {
		if t == comp {
			return true
		}
	}
	return false
}

func sortAggregatedObservation(agg *AggregatedObservation) {
	sort.Slice(agg.Extensions, func(i, j int) bool {
		return agg.Extensions[i].ID < agg.Extensions[j].ID
	})
	sort.Slice(agg.IaCLocations, func(i, j int) bool {
		if agg.IaCLocations[i].Path != agg.IaCLocations[j].Path {
			return agg.IaCLocations[i].Path < agg.IaCLocations[j].Path
		}
		if agg.IaCLocations[i].Line != agg.IaCLocations[j].Line {
			return agg.IaCLocations[i].Line < agg.IaCLocations[j].Line
		}
		return agg.IaCLocations[i].ID < agg.IaCLocations[j].ID
	})
	sort.Slice(agg.CIRuns, func(i, j int) bool {
		if agg.CIRuns[i].Provider != agg.CIRuns[j].Provider {
			return agg.CIRuns[i].Provider < agg.CIRuns[j].Provider
		}
		if agg.CIRuns[i].Pipeline != agg.CIRuns[j].Pipeline {
			return agg.CIRuns[i].Pipeline < agg.CIRuns[j].Pipeline
		}
		return agg.CIRuns[i].ID < agg.CIRuns[j].ID
	})
	sort.Slice(agg.RuntimeDeployments, func(i, j int) bool {
		if agg.RuntimeDeployments[i].Runtime != agg.RuntimeDeployments[j].Runtime {
			return agg.RuntimeDeployments[i].Runtime < agg.RuntimeDeployments[j].Runtime
		}
		if agg.RuntimeDeployments[i].Name != agg.RuntimeDeployments[j].Name {
			return agg.RuntimeDeployments[i].Name < agg.RuntimeDeployments[j].Name
		}
		return agg.RuntimeDeployments[i].ID < agg.RuntimeDeployments[j].ID
	})
	sort.Slice(agg.TelemetrySignals, func(i, j int) bool {
		if agg.TelemetrySignals[i].Path != agg.TelemetrySignals[j].Path {
			return agg.TelemetrySignals[i].Path < agg.TelemetrySignals[j].Path
		}
		if agg.TelemetrySignals[i].Line != agg.TelemetrySignals[j].Line {
			return agg.TelemetrySignals[i].Line < agg.TelemetrySignals[j].Line
		}
		return agg.TelemetrySignals[i].ID < agg.TelemetrySignals[j].ID
	})
	sort.Slice(agg.Correlations, func(i, j int) bool {
		if agg.Correlations[i].FromComponent != agg.Correlations[j].FromComponent {
			return agg.Correlations[i].FromComponent < agg.Correlations[j].FromComponent
		}
		if agg.Correlations[i].ToComponent != agg.Correlations[j].ToComponent {
			return agg.Correlations[i].ToComponent < agg.Correlations[j].ToComponent
		}
		return agg.Correlations[i].Kind < agg.Correlations[j].Kind
	})
}

func computeObservationSummary(agg *AggregatedObservation) ObservationSummary {
	sum := ObservationSummary{
		IaCCount:         len(agg.IaCLocations),
		CIRunCount:       len(agg.CIRuns),
		RuntimeCount:     len(agg.RuntimeDeployments),
		TelemetryCount:   len(agg.TelemetrySignals),
		CorrelationCount: len(agg.Correlations),
	}
	if len(agg.IaCLocations) > 0 {
		sum.IaCByKind = map[string]int{}
		for _, loc := range agg.IaCLocations {
			sum.IaCByKind[loc.Kind]++
		}
	}
	algoSet := map[string]bool{}
	for _, sig := range agg.TelemetrySignals {
		if sig.Algorithm != "" {
			algoSet[sig.Algorithm] = true
		}
		if sig.Kind == "crypto_weakness" || sig.Severity == "high" || sig.Severity == "critical" {
			sum.WeakCryptoFindings++
		}
		if sig.QuantumSafe != nil && *sig.QuantumSafe {
			sum.QuantumSafeFindings++
		}
	}
	if len(algoSet) > 0 {
		sum.CBOMAlgorithms = make([]string, 0, len(algoSet))
		for a := range algoSet {
			sum.CBOMAlgorithms = append(sum.CBOMAlgorithms, a)
		}
		sort.Strings(sum.CBOMAlgorithms)
	}
	for _, run := range agg.CIRuns {
		switch run.BindingStatus {
		case "exact_head":
			sum.ExactHeadReceipts++
		case "stale_behind_head":
			sum.StaleBehindHeadCount++
		}
	}
	return sum
}

func aggregateHealth(statuses []ExtensionStatus) HealthState {
	hasActive := false
	hasStale := false
	hasDegraded := false
	hasRateLimited := false
	hasAuthExpired := false
	hasConfigured := false
	for _, st := range statuses {
		if !st.Enabled {
			continue
		}
		switch st.Health {
		case HealthActiveFresh:
			hasActive = true
		case HealthStale:
			hasStale = true
		case HealthDegraded:
			hasDegraded = true
		case HealthRateLimited:
			hasRateLimited = true
		case HealthAuthExpired:
			hasAuthExpired = true
		case HealthConfigured:
			hasConfigured = true
		}
	}
	switch {
	case hasActive && !hasDegraded && !hasAuthExpired:
		if hasStale {
			return HealthStale
		}
		return HealthActiveFresh
	case hasDegraded:
		return HealthDegraded
	case hasAuthExpired:
		return HealthAuthExpired
	case hasRateLimited:
		return HealthRateLimited
	case hasStale:
		return HealthStale
	case hasConfigured:
		return HealthConfigured
	default:
		return HealthUnconfigured
	}
}
