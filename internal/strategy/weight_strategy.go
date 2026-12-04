package strategy

import (
	"fmt"

	"ats-matcher/internal/model"
)

// WeightStrategy defines the Strategy Pattern contract for role-specific ATS rule weighting.
type WeightStrategy interface {
	RoleName() string
	Weights() map[string]float64
}

// SoftwareEngineeringStrategy prioritizes technical Hard Skills (40%) and Keywords (30%),
// followed by Action Verbs (20%) and Formatting (10%).
type SoftwareEngineeringStrategy struct{}

func (s SoftwareEngineeringStrategy) RoleName() string {
	return string(model.RoleSoftwareEngineering)
}

func (s SoftwareEngineeringStrategy) Weights() map[string]float64 {
	return map[string]float64{
		model.CategoryHardSkills:  0.40,
		model.CategoryKeywords:    0.30,
		model.CategoryActionVerbs: 0.20,
		model.CategoryFormatting:  0.10,
	}
}

// DataScienceStrategy prioritizes Keywords/Tools (40%) and Hard Skills (35%),
// followed by Action Verbs (15%) and Formatting (10%).
type DataScienceStrategy struct{}

func (s DataScienceStrategy) RoleName() string {
	return string(model.RoleDataScience)
}

func (s DataScienceStrategy) Weights() map[string]float64 {
	return map[string]float64{
		model.CategoryKeywords:    0.40,
		model.CategoryHardSkills:  0.35,
		model.CategoryActionVerbs: 0.15,
		model.CategoryFormatting:  0.10,
	}
}

// ProductManagementStrategy prioritizes Action Verbs & Impact Metrics (40%) and Keywords (30%),
// followed by Formatting (15%) and Hard Skills (15%).
type ProductManagementStrategy struct{}

func (s ProductManagementStrategy) RoleName() string {
	return string(model.RoleProductManagement)
}

func (s ProductManagementStrategy) Weights() map[string]float64 {
	return map[string]float64{
		model.CategoryActionVerbs: 0.40,
		model.CategoryKeywords:    0.30,
		model.CategoryFormatting:  0.15,
		model.CategoryHardSkills:  0.15,
	}
}

// GetStrategy resolves a RoleProfile into its corresponding WeightStrategy implementation.
func GetStrategy(role model.RoleProfile) (WeightStrategy, error) {
	switch role {
	case model.RoleSoftwareEngineering:
		return SoftwareEngineeringStrategy{}, nil
	case model.RoleDataScience:
		return DataScienceStrategy{}, nil
	case model.RoleProductManagement:
		return ProductManagementStrategy{}, nil
	default:
		return nil, fmt.Errorf("%w: %q", model.ErrInvalidRole, string(role))
	}
}
