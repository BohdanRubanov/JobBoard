package domain

import "strings"

const (
	VacancyCategoryEngineering     = "engineering"
	VacancyCategoryDesign          = "design"
	VacancyCategoryProduct         = "product"
	VacancyCategoryData            = "data"
	VacancyCategoryMarketing       = "marketing"
	VacancyCategorySales           = "sales"
	VacancyCategoryCustomerSuccess = "customer_success"
	VacancyCategoryOperations      = "operations"
	VacancyCategoryOther           = "other"
)

var vacancyCategoryLabels = map[string]string{
	VacancyCategoryEngineering:     "Engineering",
	VacancyCategoryDesign:          "Design",
	VacancyCategoryProduct:         "Product",
	VacancyCategoryData:            "Data",
	VacancyCategoryMarketing:       "Marketing",
	VacancyCategorySales:           "Sales",
	VacancyCategoryCustomerSuccess: "Customer Success",
	VacancyCategoryOperations:      "Operations",
	VacancyCategoryOther:           "Other",
}

func NormalizeVacancyCategory(value string) string {
	return strings.TrimSpace(strings.ToLower(value))
}

func IsVacancyCategory(value string) bool {
	_, ok := vacancyCategoryLabels[NormalizeVacancyCategory(value)]
	return ok
}

func VacancyCategoryLabel(value string) string {
	normalized := NormalizeVacancyCategory(value)
	if label, ok := vacancyCategoryLabels[normalized]; ok {
		return label
	}
	return vacancyCategoryLabels[VacancyCategoryOther]
}
