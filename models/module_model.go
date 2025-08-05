package models

type Condition map[string]interface{}

type Page struct {
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Route      string    `json:"route,omitempty"`
	Enabled    bool      `json:"enabled"`
	Roles      []string  `json:"roles"`
	Conditions Condition `json:"conditions"`
}

type Module struct {
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Pages      []Page    `json:"pages"`
	Conditions Condition `json:"conditions,omitempty"`
}

type FeatureSet struct {
	Modules []Module `json:"modules"`
}

type FeatureOverride struct {
	DisableModules     []string                          `json:"disable_modules"`
	DisablePages       []string                          `json:"disable_pages"`
	RoleOverrides      map[string][]string               `json:"role_overrides"`
	ConditionOverrides map[string]map[string]interface{} `json:"condition_overrides"`
}
