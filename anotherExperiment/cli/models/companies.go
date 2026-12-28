package models

import "database/sql"

//todo handle uplaoding logo to db
type COMPANY struct {
	//Job_id      int       `json:"id,omitempty" db:"job_id"`
	CompanyId int    `json:"company_id,omitempty" db:"company_id"`
	Name      string `json:"name,omitempty" db:"name"`
	Logo      string `json:"logo,omitempty" db:"logo"`
}

type COMPANY_DEED struct {
	//Job_id      int       `json:"id,omitempty" db:"job_id"`
	CompanyId    string `json:"company_id,omitempty" db:"company_id"`
	Name         string `json:"company_name,omitempty" db:"name"`
	Employer_url string `json:"employer_url,omitempty" db:"employer_url"`
}

type COMPANY_ASH struct {
	//Job_id      int       `json:"id,omitempty" db:"job_id"`
	CompanyId         string  `json:"organizationId,omitempty" db:"company_id"`
	Name              string  `json:"companyName,omitempty" db:"name"`
	Public_website    *string `json:"publicWebsite,omitempty" db:"public_website"`
	CustomJobsPageUrl *string `json:"customJobsPageUrl,omitempty" db:"job_page_url"`
	Timezone          *string `json:"timezone,omitempty" db:"timezone"`
	Company_url       *string `json:"company_url,omitempty" db:"company_url"`
}

type COMPANY_GREEN struct {
	//Job_id      int       `json:"id,omitempty" db:"job_id"`
	CompanyId         int     `json:"company_id,omitempty" db:"company_id"`
	CompanyName       string  `json:"companyName,omitempty" db:"name"`
	JobBoardPublicUrl *string `json:"job_board_public_url,omitempty" db:"job_board_public_url"`
	DomainUrl         *string `json:"customJobsPageUrl,omitempty" db:"domainurl"`
	Company_url       *string `json:"company_url,omitempty" db:"company_url"`
	CompanyAbout      *string `json:"companyAbout,omitempty" db:"company_about"`
}

type COMPANY_WORK struct {
	//Job_id      int       `json:"id,omitempty" db:"job_id"`
	Slug             string `json:"companyName,omitempty" db:"slug"`
	CompanyName      string `json:"companyName,omitempty" db:"name"` //to repopulate downstream
	WdayInstance     string `json:"wd_instance,omitempty" db:"wd_instance"`
	JobPostingSiteId string `json:"jobPostingSiteId,omitempty" db:"job_posting_site_id"`
	PublicUrl        string `json:"public_url,omitempty" db:"job_board_public_url"`
}

type COMPANY_ORAC struct {
	//Job_id      int       `json:"id,omitempty" db:"job_id"`
	Orac_instance     string `json:"orac_instance,omitempty" db:"orac_instance"`
	CompanyName       string `json:"company_name,omitempty" db:"company_name"` //to repopulate downstream
	Company_apply_url string `json:"company_apply_url,omitempty" db:"company_apply_url"`
	SiteNumber        string `json:"site_number,omitempty" db:"site_number"`
}

type COMPANY_SMART struct {
	//Job_id      int       `json:"id,omitempty" db:"job_id"`

	CompanyName       string `json:"company_name,omitempty" db:"company_name"` //to repopulate downstream
	Company_apply_url string `json:"company_apply_url,omitempty" db:"company_apply_url"`
}

type COMPANY_BAMBI struct {
	//Job_id      int       `json:"id,omitempty" db:"job_id"`
	CompanyId   int    `json:"company_id,omitempty" db:"company_id"`
	CompanyName string `json:"company_name,omitempty" db:"company_name"` //to repopulate downstream
	ApiEndpoint string `json:"api_endpoint,omitempty" db:"job_board_public_url"`
}

type COMPANY_Workab struct {
	//Job_id      int       `json:"id,omitempty" db:"job_id"`
	CompanyId         string `json:"company_id,omitempty" db:"company_id"`
	CompanyName       string `json:"company_name,omitempty" db:"company_name"` //to repopulate downstream
	CompanyUrl        string `json:"company_url,omitempty" db:"company_url"`
	JobBoardPublicUrl string `json:"job_board_public_url,omitempty" db:"job_board_public_url"`
}

type COMPANY_LEV struct {
	//Job_id      int       `json:"id,omitempty" db:"job_id"`
	CompanyName      string `json:"companyName,omitempty" db:"name"`
	Company_ApplyUrl string `json:"apiendpoint,omitempty" db:"company_apply_url"`
}

type COMPANY_ASH_TEAM struct {
	TeamId           string  `json:"teamId,omitempty" db:"team_id"`
	TeamName         string  `json:"teamName,omitempty" db:"team_name"`
	DepartmentId     string  `json:"departmentId,omitempty" db:"department_id"`
	ParentTeamId     *string `json:"parentTeamId,omitempty" db:"parent_team_id"`
	TeamExternalName *string `json:"teamExternalName,omitempty" db:"team_external_name"`
	CompanyId        string  `json:"organizationId,omitempty" db:"company_id"`
}

type CompanyGreenDepartment struct {
	DepartmentId    int    `json:"departmentId,omitempty" db:"department_id"`
	Department_name string `json:"DepartmentName,omitempty" db:"department_name"`
	ParentTeamId    *int64 `json:"parentTeamId,omitempty" db:"parent_id"`
	CompanyId       int    `json:"organizationId,omitempty" db:"company_id"`
}

type CompanyBambiDepartment struct {
	DepartmentId    int    `json:"department,omitempty" db:"department_id"`
	Department_name string `json:"department_name,omitempty" db:"department_name"`
	ParentTeamId    *int64 `json:"parentTeamId,omitempty" db:"parent_id"`
	CompanyId       int    `json:"company_id,omitempty" db:"company_id"`
}

type COMPANY_RIP struct {
	Slug         string `json:"slug" db:"slug"`
	CompanyName  string `json:"company_name" db:"company_name"`
	CompanyAbout string `json:"company_about" db:"company_about"` // "" -> NULL
	CompanyUrl   string `json:"company_url" db:"company_url"`
	PublicUrl    string `json:"job_board_public_url" db:"job_board_public_url"`
}

type COMPANY_PIN struct {
	Slug         string `json:"slug" db:"slug"`
	CompanyName  string `json:"company_name" db:"company_name"`
	CompanyAbout string `json:"company_about" db:"company_about"` // "" -> NULL
	CompanyUrl   string `json:"company_url" db:"company_url"`
	PublicUrl    string `json:"job_board_public_url" db:"job_board_public_url"`
}

type COMPANY_JAZZ struct {
	Slug        string `json:"slug" db:"slug"`               // applytojob subdomain, UNIQUE
	CustomerID  string `json:"customer_id" db:"customer_id"` // customer_YYYYMMDDhhmmss_XXXX, "" -> NULL
	CompanyName string `json:"company_name" db:"company_name"`
	CompanyUrl  string `json:"company_url" db:"company_url"`
	PublicUrl   string `json:"job_board_public_url" db:"job_board_public_url"` // XML feed url
}

type COMPANY_TAILOR struct {
	Slug        string `json:"slug" db:"slug"`
	CompanyName string `json:"company_name" db:"company_name"`
	CompanyUrl  string `json:"company_url" db:"company_url"`
	PublicUrl   string `json:"job_board_public_url" db:"job_board_public_url"`
}

type COMPANY_RECRUIT struct {
	Slug        string `json:"slug" db:"slug"`
	CompanyName string `json:"company_name" db:"company_name"`
	CompanyUrl  string `json:"company_url" db:"company_url"`
	PublicUrl   string `json:"job_board_public_url" db:"job_board_public_url"`
}
type COMPANY_HOME struct {
	CompanyID    int    `db:"company_id"` // SERIAL
	Slug         string `json:"slug" db:"slug"`
	CompanyName  string `json:"company_name" db:"company_name"`
	CompanyAbout string `json:"company_about" db:"company_about"`
	CompanyUrl   string `json:"company_url" db:"company_url"`
	PublicUrl    string `json:"job_board_public_url" db:"job_board_public_url"`
}

type COMPANY_BREZ struct {
	Slug        string `json:"slug" db:"slug"`
	CompanyName string `json:"company_name" db:"company_name"`
	CompanyUrl  string `json:"company_url" db:"company_url"`
	PublicUrl   string `json:"job_board_public_url" db:"job_board_public_url"`
}

type DeptNodeAsh struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	ExternalName *string `json:"externalName"`
	ParentTeamId *string `json:"parentTeamId"`
}

type DeptNode struct {
	ID       int64      `json:"id"`
	Value    int64      `json:"value"`
	Name     string     `json:"name"`
	Label    string     `json:"label"`
	Children []DeptNode `json:"children"`
}

type DEPARTMENT_RIP struct {
	Slug           string `json:"slug"` // resolved to company_id
	CompanyID      int    `db:"company_id"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"` // JSON text, "" -> NULL
}

type DEPARTMENT_PIN struct {
	Slug           string `json:"slug"` // resolved to company_id
	CompanyID      int    `db:"company_id"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"` // JSON text, "" -> NULL
}

type DEPARTMENT_JAZZ struct {
	Slug           string `json:"slug" db:"slug"` // resolved to company_id
	CompanyID      int    `db:"company_id"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"` // always "" for JazzHR -> NULL
}

type DEPARTMENT_HOME struct {
	DepartmentID   int    `db:"department_id"` // SERIAL
	CompanyID      int    `db:"company_id"`    // resolved from slug
	Slug           string `json:"slug" db:"slug"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"`
}

type COMPANY_ZOHO struct {
	Slug         string `json:"slug" db:"slug"`
	CompanyName  string `json:"company_name" db:"company_name"`
	CompanyAbout string `json:"company_about" db:"company_about"` // "" -> NULL
	CompanyUrl   string `json:"company_url" db:"company_url"`
	PublicUrl    string `json:"job_board_public_url" db:"job_board_public_url"`
}

type COMPANY_PERSONIO struct {
	Slug         string `json:"slug" db:"slug"`
	CompanyName  string `json:"company_name" db:"company_name"`
	CompanyAbout string `json:"company_about" db:"company_about"`
	CompanyUrl   string `json:"company_url" db:"company_url"`
	PublicUrl    string `json:"job_board_public_url" db:"job_board_public_url"`
}

type DEPARTMENT_PERSONIO struct {
	Slug           string `json:"slug" db:"slug"`
	CompanyID      int    `db:"company_id"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"`
}

type COMPANY_DOVER struct {
	Slug         string `json:"slug" db:"slug"`
	CompanyName  string `json:"company_name" db:"company_name"`
	CompanyAbout string `json:"company_about" db:"company_about"` // Markdown or HTML
	CompanyUrl   string `json:"company_url" db:"company_url"`
	PublicUrl    string `json:"job_board_public_url" db:"job_board_public_url"`
}

type DEPARTMENT_DOVER struct {
	Slug           string `json:"slug" db:"slug"`
	CompanyID      int    `db:"company_id"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"`
}

type COMPANY_GEM struct {
	CompanyID    int    `db:"company_id"`
	Slug         string `json:"slug" db:"slug"`
	CompanyName  string `json:"company_name" db:"company_name"`
	CompanyAbout string `json:"company_about" db:"company_about"`
	CompanyUrl   string `json:"company_url" db:"company_url"`
	PublicUrl    string `json:"job_board_public_url" db:"job_board_public_url"`
}

type DEPARTMENT_GEM struct {
	DepartmentID   int    `db:"department_id"`
	CompanyID      int    `db:"company_id"`
	Slug           string `json:"slug" db:"slug"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"`
}

type COMPANY_JOBVITE struct {
	Slug         string `json:"slug" db:"slug"`
	CompanyName  string `json:"company_name" db:"company_name"`
	CompanyAbout string `json:"company_about" db:"company_about"`
	CompanyUrl   string `json:"company_url" db:"company_url"`
	PublicUrl    string `json:"job_board_public_url" db:"job_board_public_url"`
}

type DEPARTMENT_JOBVITE struct {
	Slug           string `json:"slug" db:"slug"`
	CompanyID      int    `db:"company_id"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"`
}

type COMPANY_MANATAL struct {
	Slug        string `json:"slug" db:"slug"`
	CompanyName string `json:"company_name" db:"company_name"`
	CompanyUrl  string `json:"company_url" db:"company_url"`
	PublicUrl   string `json:"job_board_public_url" db:"job_board_public_url"`
}

type COMPANY_ICIM struct {
	Slug        string `json:"company_slug" db:"slug"`
	CompanyName string `json:"company_name" db:"company_name"`
	PublicUrl   string `json:"board_url" db:"job_board_public_url"`
	BoardState  string `json:"board_state" db:"board_state"`
	JobCount    int    `json:"job_count" db:"job_count"`
}

type COMPANY_KEKA struct {
	Slug        string `json:"slug" db:"slug"`
	CompanyName string `json:"company_name" db:"company_name"`
	CompanyUrl  string `json:"company_url" db:"company_url"`
	PublicUrl   string `json:"job_board_public_url" db:"job_board_public_url"`
}

type DEPARTMENT_KEKA struct {
	Slug           string `json:"slug" db:"slug"`
	CompanyID      int    `db:"company_id"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"`
}

type DEPARTMENT_ICIM struct {
	Slug           string `json:"company_slug" db:"slug"`
	CompanyID      int    `db:"company_id"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"`
}

type DEPARTMENT_SF struct {
	Slug           string `json:"company_slug" db:"slug"`
	CompanyID      int    `db:"company_id"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"`
}

type DEPARTMENT_HRM struct {
	Slug           string `json:"company_slug" db:"slug"`
	CompanyID      int    `db:"company_id"`
	DepartmentName string `json:"department_name" db:"department_name"`
	DepartmentTree string `json:"department_tree" db:"department_tree"`
}

type COMPANY_HRM struct {
	Slug        string `json:"slug" db:"slug"`
	CompanyName string `json:"company_name" db:"company_name"`
	CompanyUrl  string `json:"company_url" db:"company_url"`
	PublicUrl   string `json:"job_board_public_url" db:"job_board_public_url"`
}

type COMPANY_SF struct {
	Slug        string `json:"slug" db:"slug"`
	CompanyName string `json:"company_name" db:"company_name"`
	CompanyUrl  string `json:"company_url" db:"company_url"`
	PublicUrl   string `json:"job_board_public_url" db:"job_board_public_url"`
}

type COMPANY_CVLIB struct {
	CompanyID   int            `db:"company_id"`   // account.id
	CompanyName string         `db:"company_name"` // account.name
	AccountType sql.NullString `db:"account_type"` // account.type
	PublicUrl   sql.NullString `db:"job_board_public_url"`
}

type COMPANY_ADZU struct {
	CompanyName    string         `json:"company_name" db:"company_name"`
	AdzunaCompany  sql.NullString `json:"adzuna_company" db:"adzuna_company"`
	CompanySlug    sql.NullString `json:"company_slug" db:"company_slug"`
	CompanyJobs    sql.NullInt64  `json:"company_jobs" db:"company_jobs"`
	CompanyReviews sql.NullInt64  `json:"company_reviews" db:"company_reviews"`
	EmployerUrl    sql.NullString `json:"employer_url" db:"employer_url"` // Adzuna's company page
}

type COMPANY_REED struct {
	CompanyID   int64          `json:"company_id" db:"company_id"` // Reed's employer number (ouId)
	CompanyName string         `json:"company_name" db:"company_name"`
	ProfileID   sql.NullInt64  `json:"profile_id" db:"profile_id"`
	ProfileName sql.NullString `json:"profile_name" db:"profile_name"`
	CompanyUrl  sql.NullString `json:"company_url" db:"company_url"`
}

type COMPANY_TOTAL struct {
	CompanyID   int64          `json:"company_id" db:"company_id"` // Totaljobs' own ID
	Slug        sql.NullString `db:"slug"`                         // taken from employer_url
	CompanyName string         `json:"company_name" db:"company_name"`
	EmployerUrl sql.NullString `json:"employer_url" db:"employer_url"`
}
