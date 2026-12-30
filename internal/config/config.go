package config

type Config struct {
	Characters         []Character          `json:"characters" cty:"characters"`
	ClackSet           []string             `json:"clackSet" cty:"clack_set"`
	ContactLinks       []Link               `json:"contactLinks" cty:"contact_links"`
	JobHistory         []Job                `json:"jobHistory" cty:"job_history"`
	NotableProjects    []NotableProjects    `json:"notableProjects" cty:"notable_projects"`
	Port               int                  `json:"port" cty:"port"`
	Pronouns           []Pronouns           `json:"pronouns" cty:"pronouns"`
	SeriesDescriptions []SeriesDescriptions `json:"seriesDescriptions" cty:"series_descriptions"`
	Signalboost        []Signalboost        `json:"signalboost" cty:"signalboost"`
	WebMentionEndpoint string               `json:"webMentionEndpoint" cty:"web_mention_endpoint"`
	Resume             Resume               `json:"resume" cty:"resume"`
}

type Pronouns struct {
	Accusative           string `json:"accusative" cty:"accusative"`
	Nominative           string `json:"nominative" cty:"nominative"`
	Possessive           string `json:"possessive" cty:"possessive"`
	PossessiveDeterminer string `json:"possessiveDeterminer" cty:"possessive_determiner"`
	Reflexive            string `json:"reflexive" cty:"reflexive"`
	Singular             bool   `json:"singular" cty:"singular"`
}

type Character struct {
	DefaultPose string   `json:"defaultPose" cty:"default_pose"`
	Description string   `json:"description" cty:"description"`
	Name        string   `json:"name" cty:"name"`
	Pronouns    Pronouns `json:"pronouns" cty:"pronouns"`
	StickerName string   `json:"stickerName" cty:"sticker_name"`
	Stickers    []string `json:"stickers" cty:"stickers"`
}

type Link struct {
	Description string `json:"description" cty:"description"`
	Title       string `json:"title" cty:"title"`
	URL         string `json:"url" cty:"url"`
}

type Location struct {
	City            string `json:"city" cty:"city"`
	Country         string `json:"country" cty:"country"`
	Remote          bool   `json:"remote" cty:"remote"`
	StateOrProvince string `json:"stateOrProvince" cty:"state_or_province"`
}

type Company struct {
	Defunct  bool     `json:"defunct" cty:"defunct"`
	Location Location `json:"location" cty:"location"`
	Name     string   `json:"name" cty:"name"`
	Tagline  string   `json:"tagline" cty:"tagline"`
	URL      string   `json:"url" cty:"url"`
}

type Salary struct {
	Amount   int    `json:"amount" cty:"amount"`
	Currency string `json:"currency" cty:"currency"`
	Per      string `json:"per" cty:"per"`
	Stock    *Stock `json:"-" cty:"stock"`
}

type Stock struct {
	Amount       int    `json:"amount" cty:"amount"`
	CliffYears   int    `json:"cliffYears" cty:"cliff_years"`
	Kind         string `json:"kind" cty:"kind"`
	Liquid       bool   `json:"liquid" cty:"liquid"`
	VestingYears int    `json:"vestingYears" cty:"vesting_years"`
}

type Job struct {
	Company        Company    `json:"company" cty:"company"`
	Contract       bool       `json:"contract" cty:"contract"`
	HideFromResume bool       `json:"hideFromResume" cty:"hide_from_resume"`
	Highlights     []string   `json:"highlights" cty:"highlights"`
	Locations      []Location `json:"locations" cty:"locations"`
	Salary         Salary     `json:"salary" cty:"salary"`
	StartDate      string     `json:"startDate" cty:"start_date"`
	Title          string     `json:"title" cty:"title"`
	DaysWorked     int        `json:"daysWorked,omitempty" cty:"days_worked"`
	EndDate        string     `json:"endDate,omitempty" cty:"end_date"`
	LeaveReason    string     `json:"leaveReason,omitempty" cty:"leave_reason"`
	DaysBetween    int        `json:"daysBetween,omitempty" cty:"days_between"`
}

type NotableProjects struct {
	Description string `json:"description" cty:"description"`
	Title       string `json:"title" cty:"title"`
	URL         string `json:"url" cty:"url"`
}

type SeriesDescriptions struct {
	Details string `json:"details" cty:"details"`
	Name    string `json:"name" cty:"name"`
}

type Signalboost struct {
	Links []Link   `json:"links" cty:"links"`
	Name  string   `json:"name" cty:"name"`
	Tags  []string `json:"tags" cty:"tags"`
}

type Resume struct {
	Buzzwords           []string `json:"buzzwords" cty:"buzzwords"`
	Location            Location `json:"location" cty:"location"`
	Name                string   `json:"name" cty:"name"`
	NotablePublications []Link   `json:"notablePublications" cty:"notable_publications"`
	Tagline             string   `json:"tagline" cty:"tagline"`
}
