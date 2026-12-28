package models

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/lib/pq"
)

type JOBS struct {
	Job_id      int       `json:"id,omitempty" db:"job_id"`
	Title       string    `json:"title,omitempty" db:"title"`
	Location    string    `json:"location,omitempty" db:"location"`
	Salary      string    `json:"salary,omitempty" db:"salary"`
	Date_Posted time.Time `json:"date_posted,omitempty" db:"date_posted"`
	Job_url     string    `json:"job_url,omitempty" db:"job_url"`
	Search_term string    `json:"search_term,omitempty" db:"search_term"`
	Easy_apply  bool      `json:"easy_apply,omitempty" db:"easy_apply"`
	Promoted    bool      `json:"promoted,omitempty" db:"promoted"`
	Expiry_Date time.Time `json:"expiry_date,omitempty" db:"expiry_date"`
	Company_id  int       `json:"company_id,omitempty" db:"company_id"`
}

type JOBS_DEED struct {
	Job_id          string    `json:"id,omitempty" db:"job_id"`
	Title           string    `json:"title,omitempty" db:"title"`
	Date_published  time.Time `json:"date_published,omitempty" db:"date_published"`
	Date_advertised time.Time `json:"date_advertised,omitempty" db:"date_advertised"`
	Job_url         string    `json:"job_url,omitempty" db:"job_url"`
	Search_term     string    `json:"search_term,omitempty" db:"search_term"`
	Organic_apply   int       `json:"organic_apply,omitempty" db:"organic_apply"`
	// Is_repost       bool             `json:"is_repost,omitempty" db:"is_repost"`
	// Is_latest       bool             `json:"is_latest,omitempty" db:"is_latest"`
	Company_id      string           `json:"company_id,omitempty" db:"company_id"`
	Salary          string           `json:"salary,omitempty" db:"salary"`
	Location        string           `json:"location,omitempty" db:"location"`
	IndeedApplyable bool             `json:"indeedApplyable,omitempty" db:"indeed_applyable"`
	Taxonomy        *json.RawMessage `json:"taxonomy,omitempty" db:"taxonomy"`
}

// check
type JobAsh struct {
	JobID            string           `json:"job_id" db:"job_id"`
	Title            string           `json:"title" db:"title"`
	IsListed         *bool            `json:"is_listed,omitempty" db:"is_listed"`
	DepartmentName   *string          `json:"department_name,omitempty" db:"department_name"`
	TeamNames        *json.RawMessage `json:"team_names,omitempty" db:"team_names"`
	TeamName         *string          `json:"teamName,omitempty" db:"team_name"`
	Team_id          *string          `json:"teamId,omitempty" db:"team_id"`
	ParentTeam_id    *string          `json:"parentTeamId,omitempty" db:"parent_team_id"`
	TeamExternalName *string          `json:"teamExternalName,omitempty" db:"team_external_name"`
	LocationName     *string          `json:"location_name,omitempty" db:"location_name"`
	EmploymentType   *string          `json:"employment_type,omitempty" db:"employment_type"`
	WorkplaceType    *string          `json:"workplace_type,omitempty" db:"workplace_type"`
	Salary           *string          `json:"salary,omitempty" db:"salary"`
	JobURL           string           `json:"job_url" db:"job_url"`
	CompanyID        string           `json:"company_id" db:"company_id"`
	OriginLinkID     *int64           `json:"origin_link_id,omitempty" db:"origin_link_id"`
	Origin_deed_id   *string          `json:"origin_deed_id,omitempty" db:"origin_deed_id"`
	Origin_ash       *string          `json:"origin_ash,omitempty" db:"origin_ash"`
}

type JobGreen struct {
	JobID          int              `json:"job_id" db:"job_id"`
	Title          string           `json:"title" db:"title"`
	LocationName   *string          `json:"locationName,omitempty" db:"location_name"`
	CompanyID      int              `json:"company_id" db:"company_id"`
	Company_name   string           `json:"company_name,omitempty" db:"company_name"`
	JobURL         string           `json:"job_url" db:"job_url"`
	RedirectURL    *string          `json:"redirect_url" db:"redirect_url"`
	PublishedDate  time.Time        `json:"publishedDate" db:"published_date"`
	DepartmentPath *json.RawMessage `json:"department_path,omitempty" db:"department_path"`
	Salary         *string          `json:"salary,omitempty" db:"salary"`
	OriginLinkID   *int64           `json:"origin_link_id,omitempty" db:"origin_link_id"`
	Origin_deed_id *string          `json:"origin_deed_id,omitempty" db:"origin_deed_id"`
	Origin_green   *string          `json:"origin,omitempty" db:"origin_green"`
	DepartmentId   *int64           `json:"department_id,omitempty" db:"department_id"`
}

type JobWork struct {
	JobID                   string       `json:"job_id" db:"job_id"`
	Title                   string       `json:"title" db:"title"`
	CompanyID               int          `json:"company_id" db:"company_id"`
	Company_name            string       `json:"companyName" db:"company_name"`
	JobURL                  string       `json:"externalUrl" db:"job_url"`
	ApiEndpoint             string       `json:"apiendpoint" db:"api_endpoint"`
	JobCategoryId           *string      `json:"jobCategoryId,omitempty" db:"jobCategoryId"`
	Location                *string      `json:"location,omitempty" db:"location"`
	JobRequisitionLocation  *string      `json:"jobRequisitionLocation,omitempty" db:"jobRequisitionLocation"`
	Country                 *string      `json:"country,omitempty" db:"country"`
	Date_published          time.Time    `json:"datePosted,omitempty" db:"datePosted"`
	PostedOn                *string      `json:"postedOn,omitempty" db:"postedOn"`
	TimeLeftToApply         *string      `json:"timeLeftToApply,omitempty" db:"timeLeftToApply"`
	EndDate                 sql.NullTime `json:"endDate,omitempty" db:"endDate"`
	JobPostingEndDateAsText *string      `json:"jobPostingEndDateAsText,omitempty" db:"jobPostingEndDateAsText"`
	HiringOrganization      *string      `json:"hiringOrganization,omitempty" db:"hiringOrganization"`
}
type Job_Bambi struct {
	JobID        string     `json:"job_id,omitempty" db:"job_id"` // composite <posting-id>-<companyId>
	CompanyID    string     `json:"company_id,omitempty" db:"company_id"`
	CompanyName  string     `json:"company_name,omitempty" db:"company_name"`
	APIEndpoint  string     `json:"api_endpoint,omitempty" db:"api_endpoint"`
	IsRemote     string     `json:"isremote,omitempty" db:"isremote"`
	Title        string     `json:"title,omitempty" db:"title"`
	DepartmentID *int64     `json:"departmentid,omitempty" db:"departmentid"`
	JobURL       string     `json:"job_url,omitempty" db:"job_url"`
	Location     string     `json:"location,omitempty" db:"location"`
	Compensation string     `json:"compensation,omitempty" db:"compensation"`
	DatePosted   *time.Time `json:"dateposted,omitempty" db:"dateposted"`
	PostedOn     string     `json:"postedon,omitempty" db:"postedon"`
}

type Job_Workab struct {
	JobID        string     `json:"job_id,omitempty" db:"job_id"`
	Title        string     `json:"title,omitempty" db:"title"`
	CompanyID    string     `json:"company_id,omitempty" db:"company_id"`
	CompanyName  string     `json:"company_name,omitempty" db:"company_name"`
	JobURL       string     `json:"job_url,omitempty" db:"job_url"`
	APIEndpoint  string     `json:"api_endpoint,omitempty" db:"api_endpoint"`
	Location     string     `json:"location,omitempty" db:"location"`
	Department   *string    `json:"department,omitempty" db:"department"`
	Compensation string     `json:"compensation,omitempty" db:"compensation"`
	Workplace    string     `json:"workplace,omitempty" db:"workplace"`
	Published    *time.Time `json:"published,omitempty" db:"published"`
}

type JobLev struct {
	JobID        string           `json:"job_id" db:"job_id"`
	Title        string           `json:"title" db:"title"`
	CompanyID    int              `json:"company_id" db:"company_id"`
	Company_name string           `json:"companyName" db:"company_name"`
	JobURL       string           `json:"job_url" db:"job_url"`
	JobType      string           `json:"jobType" db:"jobType"`
	Location     string           `json:"location,omitempty" db:"location"`
	Country      string           `json:"country,omitempty" db:"country"`
	CreatedAt    time.Time        `json:"createdAt,omitempty" db:"createdAt"`
	SalaryRange  *json.RawMessage `json:"salaryRange,omitempty" db:"salaryRange"`
}

type JobOrac struct {
	JobID             string  `json:"job_id" db:"job_id"`
	Title             string  `json:"title" db:"title"`
	CompanyID         int64   `json:"company_id" db:"company_id"`
	Company_name      string  `json:"companyName" db:"company_name"`
	JobURL            string  `json:"job_url" db:"job_url"`
	ApiURL            string  `json:"api_url" db:"api_url"`
	PostedAt          *string `json:"posted_at,omitempty" db:"posted_at"`
	PostedEndDate     *string `json:"posted_end_date,omitempty" db:"posted_end_date"`
	StudyLevel        string  `json:"study_level" db:"study_level"`
	Business_unit_id  int64   `json:"business_unit_id" db:"business_unit_id"`
	Legal_employer_id int64   `json:"legal_employer_id" db:"legal_employer_id"`
	JobType           string  `json:"jobType" db:"jobtype"`
	JobFamily         string  `json:"job_family" db:"job_family"`
	JobFunction       string  `json:"job_function" db:"job_function"`
	WorkplaceType     string  `json:"workplace_type" db:"workplace_type"`
	PrimaryLocation   string  `json:"primary_location,omitempty" db:"primary_location"`
	Location          *string `json:"work_location,omitempty" db:"work_location"`
	Country           string  `json:"country,omitempty" db:"country"`
	Organization_id   int64   `json:"organization_id" db:"organization_id"`
}

type JobSmart struct {
	JobID           string  `json:"job_id" db:"job_id"`
	Title           string  `json:"title" db:"title"`
	CompanyID       int64   `json:"company_id" db:"company_id"`
	RefNumber       string  `json:"refNumber" db:"refnumber"`
	CompanyName     string  `json:"companyName" db:"company_name"`
	Location        *string `json:"location,omitempty" db:"location"`
	Industry        string  `json:"industry" db:"industry"`
	DepartmentID    *string `json:"departmentId,omitempty" db:"departmentid"`
	JobURL          string  `json:"job_url" db:"job_url"`
	ApiEndpoint     string  `json:"api_endpoint" db:"api_endpoint"`
	Function        string  `json:"function" db:"function"`
	ReleasedDate    *string `json:"releasedDate,omitempty" db:"releaseddate"`
	ExperienceLevel string  `json:"experienceLevel" db:"experiencelevel"`
}

type JOBS_RIP struct {
	JobID          string         `json:"job_id" db:"job_id"`
	Slug           string         `json:"slug"` // resolved to company_id
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `db:"company_id"`
	DepartmentID   sql.NullInt64  `db:"department_id"`
	Department     sql.NullString `json:"department" db:"department"`
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	Location       sql.NullString `json:"location" db:"location"`             // JSON text
	Salary         sql.NullString `json:"salary" db:"salary"`                 // JSON text
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"` // ISO string
}

type JOBS_PIN struct {
	JobID          string         `json:"job_id" db:"job_id"`
	PostingID      sql.NullString `json:"posting_id" db:"posting_id"`
	Slug           string         `json:"slug" db:"slug"` // also resolved to company_id
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `db:"company_id"`
	DepartmentID   sql.NullInt64  `db:"department_id"` // needs the column, see ALTER below
	Department     sql.NullString `json:"department" db:"department"`
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	WorkplaceType  sql.NullString `json:"workplace_type" db:"workplace_type"`
	Location       sql.NullString `json:"location" db:"location"`             // JSON text
	Salary         sql.NullString `json:"salary" db:"salary"`                 // JSON text
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"` // ISO string
	Deadline       sql.NullString `json:"deadline" db:"deadline"`             // ISO string
}

type JOBS_JAZZ struct {
	JobID          string         `json:"job_id" db:"job_id"` // board id from the url, CASE-SENSITIVE
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `db:"company_id"`
	Slug           string         `json:"slug" db:"slug"`
	JazzJobID      sql.NullString `json:"jazz_job_id" db:"jazz_job_id"` // job_YYYYMMDDhhmmss_XXXX
	Location       sql.NullString `json:"location" db:"location"`       // JSON text -> JSONB
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	ApiEndpoint    sql.NullString `json:"api_endpoint" db:"api_endpoint"` // company XML feed
	Department     sql.NullString `json:"department" db:"department"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	Experience     sql.NullString `json:"experience" db:"experience"`
	Salary         sql.NullString `json:"salary" db:"salary"` // JSON text -> JSONB
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"`
}

type JOBS_ZOHO struct {
	JobID         string         `json:"job_id" db:"job_id"` // Zoho record id, numeric string
	Slug          string         `json:"slug"`               // resolved to company_id, not stored
	CompanyID     int            `db:"company_id"`
	JobOpeningID  sql.NullString `json:"job_opening_id" db:"job_opening_id"` // per-account "10204"
	Title         string         `json:"title" db:"title"`
	CompanyName   string         `json:"company_name" db:"company_name"`
	JobUrl        string         `json:"job_url" db:"job_url"`
	JobType       sql.NullString `json:"job_type" db:"job_type"`
	Industry      sql.NullString `json:"industry" db:"industry"`
	City          sql.NullString `json:"city" db:"city"`
	State         sql.NullString `json:"state" db:"state"`
	Country       sql.NullString `json:"country" db:"country"`
	ZipCode       sql.NullString `json:"zip_code" db:"zip_code"`
	Location      sql.NullString `json:"location" db:"location"`
	Remote        sql.NullBool   `json:"remote" db:"remote"`
	Salary        sql.NullString `json:"salary" db:"salary"`
	PublishedDate sql.NullString `json:"published_date" db:"published_date"` // "2026-11-19" -> DATE
	ExtraFields   sql.NullString `json:"extra_fields" db:"extra_fields"`     // JSON text -> JSONB
}

type JOBS_GEM struct {
	JobID          string         `json:"job_id" db:"job_id"`
	Slug           string         `json:"slug" db:"slug"` // also resolved to company_id
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `db:"company_id"`
	DepartmentID   sql.NullInt64  `db:"department_id"`
	Department     sql.NullString `json:"department" db:"department"`
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	WorkplaceType  sql.NullString `json:"workplace_type" db:"workplace_type"`
	Location       sql.NullString `json:"location" db:"location"`             // JSON text
	Salary         sql.NullString `json:"salary" db:"salary"`                 // JSON text
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"` // ISO string
	Remote         sql.NullBool   `json:"remote" db:"remote"`                 // GEM: replaces posting_id / deadline
}
type JOBS_HOME struct {
	JobID          string         `json:"job_id" db:"job_id"` // natural Homerun id, case-sensitive
	Slug           string         `json:"slug" db:"slug"`     // also resolved to company_id
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `db:"company_id"`
	Department     sql.NullString `json:"department" db:"department"`
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	Location       sql.NullString `json:"location" db:"location"`             // JSON text
	Salary         sql.NullString `json:"salary" db:"salary"`                 // JSON text: {"text": "..."}
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"` // ISO string, e.g. 2026-11-25T10:42:56Z
	Remote         sql.NullBool   `json:"remote" db:"remote"`                 // true or NULL, never false
}
type JOBS_TAILOR struct {
	JobID          string         `json:"job_id" db:"job_id"`
	Slug           string         `json:"slug"` // resolved to company_id
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `db:"company_id"`
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employmentType" db:"employment_type"` // column was created as employmentType -> folded
	Location       sql.NullString `json:"location" db:"location"`              // JSON text
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"`  // ISO string
}

type JOBS_RECRUIT struct {
	JobID              int64          `json:"job_id" db:"job_id"`
	Slug               string         `json:"slug"` // resolved to company_id
	Position           sql.NullInt64  `json:"position" db:"position"`
	Title              string         `json:"title" db:"title"`
	CompanyID          int            `db:"company_id"`
	Department         sql.NullString `json:"department" db:"department"`
	Country            sql.NullString `json:"country" db:"country"`
	City               sql.NullString `json:"city" db:"city"`
	CompanyName        string         `json:"company_name" db:"company_name"`
	JobUrl             string         `json:"job_url" db:"job_url"`
	ExperienceCode     sql.NullString `json:"experience_code" db:"experience_code"`
	EmploymentTypeCode sql.NullString `json:"employment_type_code" db:"employment_type_code"`
	Tags               sql.NullString `json:"tags" db:"tags"` // JSON text
	CategoryCode       sql.NullString `json:"category_code" db:"category_code"`
	Status             sql.NullString `json:"status" db:"status"`
	PrimaryLocation    sql.NullString `json:"primary_location" db:"primary_location"`
	Location           sql.NullString `json:"location" db:"location"` // JSON text
	Remote             sql.NullBool   `json:"remote" db:"remote"`
	Salary             sql.NullString `json:"salary" db:"salary"`                 // JSON text
	PublishedDate      sql.NullString `json:"published_date" db:"published_date"` // "2026-10-01 09:00:00 UTC"
	UpdatedAt          sql.NullString `json:"updated_at" db:"updated_at"`
}

type JOBS_BREZ struct {
	JobID         string         `json:"job_id" db:"job_id"`
	Slug          string         `json:"slug"` // resolved to company_id
	Title         string         `json:"title" db:"title"`
	CompanyID     int            `db:"company_id"`
	Department    sql.NullString `json:"department" db:"department"`
	CompanyName   string         `json:"company_name" db:"company_name"`
	JobUrl        string         `json:"job_url" db:"job_url"`
	Location      sql.NullString `json:"location" db:"location"`             // JSON text
	Salary        sql.NullString `json:"salary" db:"salary"`                 // plain text, e.g. "£40,000 - £50,000"
	PublishedDate sql.NullString `json:"published_date" db:"published_date"` // ISO string
}

type JOBS_PERSONIO struct {
	JobID          string         `json:"job_id" db:"job_id"`
	PostingID      sql.NullString `json:"posting_id" db:"posting_id"`
	Slug           string         `json:"slug" db:"slug"` // also resolved to company_id
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `db:"company_id"`
	DepartmentID   sql.NullInt64  `db:"department_id"` // needs the column, see ALTER below
	Department     sql.NullString `json:"department" db:"department"`
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	WorkplaceType  sql.NullString `json:"workplace_type" db:"workplace_type"`
	Location       sql.NullString `json:"location" db:"location"`             // JSON text
	Salary         sql.NullString `json:"salary" db:"salary"`                 // JSON text
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"` // ISO string
	Deadline       sql.NullString `json:"deadline" db:"deadline"`             // ISO string
	Remote         sql.NullBool   `json:"remote" db:"remote"`                 // True or NULL, never false
}

type JOBS_DOVER struct {
	JobID          string         `json:"job_id" db:"job_id"` // Dover job UUID, natural id
	Slug           string         `json:"slug" db:"slug"`     // also resolved to company_id
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `db:"company_id"`
	Department     sql.NullString `json:"department" db:"department"` // always empty for Dover
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	Location       sql.NullString `json:"location" db:"location"`             // JSON text
	Salary         sql.NullString `json:"salary" db:"salary"`                 // JSON text
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"` // ISO string
	Remote         sql.NullBool   `json:"remote" db:"remote"`                 // CSV "True" or ""
}
type JOBS_JOBVITE struct {
	JobID          string         `json:"job_id" db:"job_id"` // natural Jobvite id, case-sensitive (oOoHAfwd)
	Slug           string         `json:"slug" db:"slug"`
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `db:"company_id"`
	DepartmentID   sql.NullInt64  `db:"department_id"`
	Department     sql.NullString `json:"department" db:"department"`
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	Location       sql.NullString `json:"location" db:"location"`             // JSON text
	Salary         sql.NullString `json:"salary" db:"salary"`                 // JSON text
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"` // ISO date (JSON-LD datePosted) or NULL
	Industry       sql.NullString `json:"industry" db:"industry"`
	Remote         sql.NullBool   `json:"remote" db:"remote"` // TRUE or NULL, never FALSE
}

type JOBS_MANATAL struct {
	JobID          string         `json:"job_id" db:"job_id"`
	Slug           string         `json:"slug" db:"slug"`
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `json:"company_id" db:"company_id"`
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	Location       sql.NullString `json:"location" db:"location"`
	Salary         sql.NullString `json:"salary" db:"salary"`
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"`
	Remote         sql.NullBool   `json:"remote" db:"remote"`
}
type JOBS_ICIM struct {
	JobID          string         `db:"job_id"`
	Slug           string         `db:"slug"`
	Title          string         `db:"title"`
	CompanyID      int            `db:"company_id"`
	Department     sql.NullString `db:"department"`
	CompanyName    string         `db:"company_name"`
	JobUrl         string         `db:"job_url"`
	EmploymentType sql.NullString `db:"employment_type"`
	Location       sql.NullString `db:"location"`
	Salary         sql.NullString `db:"salary"`
	PublishedDate  sql.NullString `db:"published_date"`
	Industry       sql.NullString `db:"industry"`
	Remote         sql.NullBool   `db:"remote"`
}

type JOBS_KEKA struct {
	JobID          string         `json:"job_id" db:"job_id"`
	Slug           string         `json:"slug" db:"slug"`
	Title          string         `json:"title" db:"title"`
	CompanyID      int            `db:"company_id"`
	DepartmentID   sql.NullInt64  `db:"department_id"`
	Department     sql.NullString `json:"department" db:"department"`
	CompanyName    string         `json:"company_name" db:"company_name"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	Experience     sql.NullString `json:"experience" db:"experience"`
	Location       sql.NullString `json:"location" db:"location"`
	Salary         sql.NullString `json:"salary" db:"salary"`
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"`
	JobNumber      sql.NullString `json:"job_number" db:"job_number"`
}

type JOBS_HRM struct {
	JobID         string         `json:"job_id" db:"job_id"`
	Slug          string         `json:"slug" db:"slug"`
	CompanyID     int            `json:"company_id" db:"company_id"`
	Title         string         `json:"title" db:"title"`
	CompanyName   string         `json:"company_name" db:"company_name"`
	Department    sql.NullString `json:"department" db:"department"`
	JobUrl        string         `json:"job_url" db:"job_url"`
	Location      sql.NullString `json:"location" db:"location"`
	PublishedDate sql.NullString `json:"published_date" db:"published_date"`
}

type JOBS_SF struct {
	JobID          string         `json:"job_id" db:"job_id"`
	Slug           string         `json:"slug" db:"slug"`
	CompanyID      int            `json:"company_id" db:"company_id"`
	Title          string         `json:"title" db:"title"`
	CompanyName    string         `json:"company_name" db:"company_name"`
	Department     sql.NullString `json:"department" db:"department"`
	JobUrl         string         `json:"job_url" db:"job_url"`
	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	Location       sql.NullString `json:"location" db:"location"`
	Salary         sql.NullString `json:"salary" db:"salary"`
	PublishedDate  sql.NullString `json:"published_date" db:"published_date"`
}
type Everything struct {
	JOBS
	Jobs_metadata
	Company_Metadata
	COMPANY
	JobDescription
}

type JOBS_CVLIB struct {
	JobID          string         `db:"job_id"`
	JobSignature   string         `db:"job_signature"`
	Title          string         `db:"title"`
	CompanyID      int            `db:"company_id"` // account.id
	CompanyName    string         `db:"company_name"`
	Location       sql.NullString `db:"location"` // JSON text -> JSONB
	JobUrl         string         `db:"job_url"`
	Department     sql.NullString `db:"department"`
	EmploymentType sql.NullString `db:"employment_type"`
	Salary         sql.NullString `db:"salary"`       // JSON text -> JSONB
	Applications   sql.NullInt64  `db:"applications"` // NULL for the extra copies of an advert
	Flags          pq.StringArray `db:"flags"`        // TEXT[]
	SearchTerm     sql.NullString `db:"search_term"`
	PublishedDate  sql.NullString `db:"published_date"`
	Remote         sql.NullBool   `db:"remote"` // TRUE or NULL
}

type JOBS_ADZU struct {
	JobID           string         `json:"job_id" db:"job_id"`
	Title           string         `json:"title" db:"title"`
	CompanyID       int            `db:"company_id"` // looked up from company_name
	CompanyName     string         `json:"company_name" db:"company_name"`
	JobUrl          string         `json:"job_url" db:"job_url"`
	Location        sql.NullString `json:"location" db:"location"`
	Salary          sql.NullString `json:"salary" db:"salary"`
	SalaryEstimated sql.NullBool   `json:"salary_estimated" db:"salary_estimated"`
	EasyApply       bool           `json:"easy_apply" db:"easy_apply"`
	IsNew           bool           `json:"is_new" db:"is_new"`
	ClosingSoon     bool           `json:"closing_soon" db:"closing_soon"`
}

type JOBS_REED struct {
	JobID       string         `json:"job_id" db:"job_id"`
	CompanyID   int64          `json:"company_id" db:"company_id"` // straight from the CSV, no lookup
	Title       string         `json:"title" db:"title"`
	CompanyName string         `json:"company_name" db:"company_name"`
	JobUrl      string         `json:"job_url" db:"job_url"`
	SearchTerm  sql.NullString `json:"search_term" db:"search_term"`

	EmploymentType sql.NullString `json:"employment_type" db:"employment_type"`
	ContractType   sql.NullString `json:"contract_type" db:"contract_type"`

	Location      sql.NullString `json:"location" db:"location"` // JSON text -> JSONB
	WorkingOption sql.NullString `json:"working_option" db:"working_option"`
	Remote        sql.NullBool   `json:"remote" db:"remote"`

	Salary          sql.NullString `json:"salary" db:"salary"`
	SalaryMin       sql.NullString `json:"salary_min" db:"salary_min"` // "70000" -> NUMERIC
	SalaryMax       sql.NullString `json:"salary_max" db:"salary_max"`
	SalaryYearlyMin sql.NullString `json:"salary_yearly_min" db:"salary_yearly_min"`
	SalaryYearlyMax sql.NullString `json:"salary_yearly_max" db:"salary_yearly_max"`
	SalaryType      sql.NullString `json:"salary_type" db:"salary_type"`

	Sector       sql.NullString `json:"sector" db:"sector"`
	ParentSector sql.NullString `json:"parent_sector" db:"parent_sector"`
	Taxonomy     sql.NullString `json:"taxonomy" db:"taxonomy"`
	Skills       sql.NullString `json:"skills" db:"skills"`

	PublishedDate sql.NullString `json:"published_date" db:"published_date"` // "2026-07-21T17:37:04Z" -> TIMESTAMPTZ
	UpdatedDate   sql.NullString `json:"updated_date" db:"updated_date"`
	ExpiryDate    sql.NullString `json:"expiry_date" db:"expiry_date"`

	IsAgency           sql.NullBool   `json:"is_agency" db:"is_agency"`
	RecruiterReference sql.NullString `json:"recruiter_reference" db:"recruiter_reference"`
	ExternalUrl        sql.NullString `json:"external_url" db:"external_url"`

	IsEasyApply           sql.NullBool `json:"is_easy_apply" db:"is_easy_apply"`
	IsPromoted            sql.NullBool `json:"is_promoted" db:"is_promoted"`
	IsGraduate            sql.NullBool `json:"is_graduate" db:"is_graduate"`
	UkEligibilityRequired sql.NullBool `json:"uk_eligibility_required" db:"uk_eligibility_required"`

	ExtraFields sql.NullString `json:"extra_fields" db:"extra_fields"` // JSON text -> JSONB
}

type JOBS_TOTAL struct {
	JobID        string         `json:"job_id" db:"job_id"`
	Title        string         `json:"title" db:"title"`
	CompanyID    sql.NullInt64  `json:"company_id" db:"company_id"` // NULL if the advertiser is hidden
	CompanyName  sql.NullString `json:"company_name" db:"company_name"`
	JobUrl       string         `json:"job_url" db:"job_url"`
	SearchTerm   sql.NullString `json:"search_term" db:"search_term"` // the search that first found it
	Location     sql.NullString `json:"location" db:"location"`
	Salary       sql.NullString `json:"salary" db:"salary"`
	Benefits     sql.NullString `json:"benefits" db:"benefits"`
	WorkFromHome sql.NullString `json:"work_from_home" db:"work_from_home"`
	IsFeatured   bool           `json:"is_featured" db:"is_featured"`
	IsSponsored  bool           `json:"is_sponsored" db:"is_sponsored"`
	DatePosted   sql.NullTime   `json:"date_posted" db:"date_posted"`
	DateExpires  sql.NullTime   `json:"date_expires" db:"date_expires"`
	ExtraFields  sql.NullString `db:"extra_fields"` // JSON text
}
