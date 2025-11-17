package models

type GenerateRequest struct {
	// Design System Preferences
	DesignSystem struct {
		PrimaryColor    string `json:"primary_color,omitempty"`    // e.g., "#3b82f6" or "blue-500"
		SecondaryColor  string `json:"secondary_color,omitempty"`  // e.g., "#6b7280"

		Typography      struct {
			FontFamily   string `json:"font_family,omitempty"`    // e.g., "Inter", "Roboto"
		} `json:"typography"`
	} `json:"design_system"`

	// Layout & Component Parameters
	Layout struct {
		Type             string   `json:"type,omitempty"`              // e.g., "grid", "flex", "sidebar", "dashboard"
		Responsive       bool     `json:"responsive,omitempty"`        // true/false
	} `json:"layout"`

	// UI Component Specifications
	Components []struct {
		Type         string            `json:"type"`                   // e.g., "button", "card", "navbar", "form"
		Count        int               `json:"count,omitempty"`        // How many of this component
		States       []string          `json:"states,omitempty"`       // e.g., ["hover", "active", "disabled"]
		Interactions []string          `json:"interactions,omitempty"` // e.g., ["click", "hover", "focus"]
	} `json:"components"`

	// Visual & Styling Parameters
	VisualStyle struct {
		Mood            string   `json:"mood,omitempty"`             // e.g., "calm", "energetic", "professional", "playful"
		AnimationStyle  string   `json:"animation_style,omitempty"`  // e.g., "smooth", "snappy", "bounce"
	} `json:"visual_style"`

	// Content & Context
	Content struct {
		Purpose         string           `json:"purpose,omitempty"`         // e.g., "dashboard", "landing", "admin", "ecommerce"
		TargetAudience  string           `json:"target_audience,omitempty"` // e.g., "developers", "business", "consumers"
		BrandKeywords   []string         `json:"brand_keywords,omitempty"`  // e.g., ["modern", "trusted", "innovative"]
	} `json:"content"`

	// Technical Constraints
	Technical struct {
		Framework      string   `json:"framework,omitempty"`       // e.g., "tailwind", "bootstrap", "vanilla"
		Performance    string   `json:"performance,omitempty"`     // e.g., "light", "heavy", "balanced"
	} `json:"technical"`

	// Generation Parameters (FIBO-specific)
	Generation struct {
		Seed           int    `json:"seed,omitempty"`            // For reproducible results
		StyleReference string `json:"style_reference,omitempty"` // Reference to existing design system
	} `json:"generation"`

	// Output Specifications
	Output struct {
		Format         string   `json:"format,omitempty"`          // e.g., "png", "svg", "multiple_sizes"
		IncludeCode    bool     `json:"include_code,omitempty"`    // Whether to generate code alongside
		ExportVariants []string `json:"export_variants,omitempty"` // e.g., ["light", "dark"], ["mobile", "desktop"]
	} `json:"output"`

	// Meta Information
	Metadata struct {
		ProjectName string `json:"project_name,omitempty"`
		Timestamp   string `json:"timestamp,omitempty"`
	} `json:"metadata"`
}

type GenerateResponse struct {
	ID        string                 `json:"id"`
	StatusURL string                 `json:"status_url"`
	Status    string                 `json:"status"`
	ImageURL  string                 `json:"image_url,omitempty"`
	Result    map[string]interface{} `json:"result,omitempty"`
	RequestID string                 `json:"request_id,omitempty"`
	CreatedAt string                 `json:"created_at"`
}

type StatusResponse struct {
	Status string `json:"status"`
	Result struct {
		ImageURL string `json:"image_url"`
	} `json:"result"`
}

type BriaAPIResponse struct {
	StatusURL string `json:"status_url"`
}
