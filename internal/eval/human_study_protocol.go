package eval

type HumanComprehensionStudyProtocol struct {
	SchemaVersion      string   `json:"schema_version"`
	StudyStatus        string   `json:"human_comprehension_study"`
	ComparisonArms     []string `json:"comparison_arms"`
	MeasuredDimensions []string `json:"measured_dimensions"`
	ParticipantCount   int      `json:"participant_count"`
	FabricatedResults  bool     `json:"fabricated_results"`
}

func DefaultHumanComprehensionStudyProtocol() HumanComprehensionStudyProtocol {
	return HumanComprehensionStudyProtocol{
		SchemaVersion: "darkmatter.human_comprehension_protocol.v1",
		StudyStatus:   "not_yet_run",
		ComparisonArms: []string{
			"v5_spatial_workspace",
			"v4_5_baseline",
			"source_diff_first",
		},
		MeasuredDimensions: []string{
			"architectural_accuracy",
			"evidence_citation_correctness",
			"time_to_root_cause_seconds",
			"avoidable_navigation_friction",
		},
		ParticipantCount:  0,
		FabricatedResults: false,
	}
}
