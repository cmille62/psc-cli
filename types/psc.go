package types

type Formatter interface {
	Extension() string
	Format(data []PSCResponse) ([]byte, error)
	Save(data []PSCResponse, filename string) error
}

type PSCResponse struct {
	PscCode                     string   `json:"psc_code" yaml:"psc_code"`
	PscType                     string   `json:"psc_type" yaml:"psc_type"`
	PortfolioGroupIcon          string   `json:"portfolio_group_icon" yaml:"portfolio_group_icon"`
	PscTypeDescription          string   `json:"psc_type_description" yaml:"psc_type_description"`
	Portfolio                   string   `json:"portfolio" yaml:"portfolio"`
	PscPortfolioDescription     string   `json:"psc_portfolio_description" yaml:"psc_portfolio_description"`
	PortfolioGroup              string   `json:"portfolio_group" yaml:"portfolio_group"`
	PortfolioGroupDescription   string   `json:"portfolio_group_description" yaml:"portfolio_group_description"`
	PscCodeEndDate              string   `json:"psc_code_end_date" yaml:"psc_code_end_date"`
	PscCodeShortName            string   `json:"psc_code_short_name" yaml:"psc_code_short_name"`
	PscCodeLongName             string   `json:"psc_code_long_name" yaml:"psc_code_long_name"`
	PscCodeIncludes             string   `json:"psc_code_includes" yaml:"psc_code_includes"`
	PscCodeExcludes             string   `json:"psc_code_excludes" yaml:"psc_code_excludes"`
	ObjectClassCode             string   `json:"object_class_code" yaml:"object_class_code"`
	ObjectClassCodeDescription  string   `json:"object_class_code_description" yaml:"object_class_code_description"`
	Naics                       []string `json:"naics" yaml:"naics"`
	Replaces                    []string `json:"replaces" yaml:"replaces"`
	SpendCategoryLevel1Code     string   `json:"spend_category_level_1_code" yaml:"spend_category_level_1_code"`
	SpendCategoryLevel1Category string   `json:"spend_category_level_1_category" yaml:"spend_category_level_1_category"`
	SpendCategoryLevel2Code     string   `json:"spend_category_level_2_code" yaml:"spend_category_level_2_code"`
	SpendCategoryLevel2Category string   `json:"spend_category_level_2_category" yaml:"spend_category_level_2_category"`
}

type CountResponse struct {
	Value    int    `json:"value" yaml:"value"`
	Relation string `json:"relation" yaml:"relation"`
}

type SearchResponse struct {
	Count    CountResponse `json:"count"`
	Psc      []PSCResponse `json:"psc"`
	Keywords []string      `json:"keywords"`
}
