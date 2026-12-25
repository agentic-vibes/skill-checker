package model

const Version = "0.1.0-beta.7"

type Rule struct {
	ID         string `json:"id"`
	Category   string `json:"category"`
	Severity   string `json:"severity"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
	Source     string `json:"source"`
}

// Advice is populated only for detailed agent requests. The full JSON and
// suppression schemas are independent of these optional search results.
type Advice struct {
	Actual       string   `json:"actual"`
	Expected     string   `json:"expected"`
	Candidates   []string `json:"candidates"`
	RelatedTests []string `json:"relatedTests"`
	Fix          string   `json:"fix"`
	Confidence   string   `json:"confidence"`
	Verification string   `json:"verification"`
}

type Finding struct {
	Advice *Advice `json:"-"`
	Rule
	Path        string `json:"path"`
	Line        int    `json:"line,omitempty"`
	Column      int    `json:"column,omitempty"`
	Status      string `json:"status"`
	Fingerprint string `json:"fingerprint"`
	Reason      string `json:"suppressionReason,omitempty"`
}
type Summary struct {
	Skills     int `json:"skills"`
	Errors     int `json:"errors"`
	Warnings   int `json:"warnings"`
	Info       int `json:"info"`
	Suppressed int `json:"suppressed"`
}
type Metrics struct {
	DeepResources int    `json:"deepResources,omitempty"`
	Deepest       int    `json:"deepestDepth,omitempty"`
	Example       string `json:"deepestExample,omitempty"`
	Method        string `json:"method"`
	Metadata      int    `json:"metadataTokens"`
	Body          int    `json:"bodyTokens"`
	Resources     int    `json:"resourceTokens"`
	Total         int    `json:"totalTokens"`
	Lines         int    `json:"bodyLines"`
	Remote        int    `json:"remoteLinks"`
}
type Report struct {
	SchemaVersion int                `json:"schemaVersion"`
	ToolVersion   string             `json:"toolVersion"`
	Profiles      []string           `json:"profiles"`
	Complete      bool               `json:"complete"`
	Reason        string             `json:"reason,omitempty"`
	Summary       Summary            `json:"summary"`
	Findings      []Finding          `json:"findings"`
	Metrics       Metrics            `json:"metrics"`
	Skills        map[string]Metrics `json:"skillMetrics"`
}
type Emit func(id string, line, col int, detail string)
type Link struct {
	Policy        bool // Explicit instruction edge relative to the policy root.
	Import        bool
	Mention       bool // A prose example is evidence of use only when the file exists.
	SkillRelative bool
	Target        string
	Line          int
}
