package service

import "sso-jwt-abac/models"

func MergeForFrontend(master models.FeatureSet, override models.FeatureOverride) models.FeatureSet {
	disablePageSet := make(map[string]bool)
	for _, code := range override.DisablePages {
		disablePageSet[code] = true
	}

	disableModuleSet := make(map[string]bool)
	for _, code := range override.DisableModules {
		disableModuleSet[code] = true
	}

	finalModules := make([]models.Module, 0)

	for _, mod := range master.Modules {
		if disableModuleSet[mod.Code] {
			continue
		}

		finalPages := make([]models.Page, 0)
		for _, page := range mod.Pages {
			if disablePageSet[page.Code] {
				continue
			}
			if roles, ok := override.RoleOverrides[page.Code]; ok {
				page.Roles = roles
			}
			if conds, ok := override.ConditionOverrides[page.Code]; ok {
				page.Conditions = conds
			}
			finalPages = append(finalPages, page)
		}

		if len(finalPages) > 0 {
			mod.Pages = finalPages
			finalModules = append(finalModules, mod)
		}
	}

	return models.FeatureSet{
		Modules: finalModules,
	}
}
