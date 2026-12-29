package cmd

import (
	"cli/models"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"path/filepath"

	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"regexp"

	"github.com/gocarina/gocsv"
	"github.com/lib/pq"
)

//*
// need to do a few things here . find the file use csv to parse the contents then parse the date to pass ino loader
// maybe make a model loader function too
// */

func parseTimestamp(ts string) (time.Time, error) {
	// Convert "2026-04-13-23-18-27+00-00" → "2026-04-13T23:18:27+00:00"
	if len(ts) < 25 {
		return time.Time{}, fmt.Errorf("unexpected timestamp format: %s", ts)
	}
	iso := ts[:10] + "T" + ts[11:13] + ":" + ts[14:16] + ":" + ts[17:19] + ts[19:22] + ":" + ts[23:]
	return time.Parse(time.RFC3339, iso)
}

func extractTimestampStr(filepath string) (string, error) {
	markers := []string{"redirectlinksInd-", "live-roles-deed-", "expired-roles-deed-", "deadlinks-"}

	var rest string
	found := false
	for _, m := range markers {
		if idx := strings.Index(filepath, m); idx != -1 {
			rest = filepath[idx+len(m):]
			found = true
			break
		}
	}

	if !found {
		return "", fmt.Errorf("filepath does not contain a recognised marker: %s", filepath)
	}

	rest = strings.Split(rest, ".csv")[0]
	parts := strings.Split(rest, "_")

	if len(parts) < 2 {
		return "", fmt.Errorf("filepath missing workflowid_timestamp structure: %s", filepath)
	}

	return parts[1], nil
}
func CsvFile(filepath string, tablename string) error {
	// func CsvFile(filepath string, item chan<- models.COMPANY) {
	//jobModel := jobs.model models.JOBS{}

	if tablename == "FILE_KEYS" {

		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_DEED" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_ASH" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_GREEN" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_WORK" {
		InsertNewKeys(filepath, tablename)
		return nil
	}
	if tablename == "FILE_KEYS_LEV" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_ORAC" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_SMART" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_BAMBI" {
		InsertNewKeys(filepath, tablename)
		return nil
	}
	if tablename == "FILE_KEYS_WORKAB" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_RIP" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_TAILOR" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_RECRUIT" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_BREZ" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_PIN" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_ZOHO" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_JAZZ" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_JAZZ" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_DOV" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_GEM" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_HOME" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_VITE" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_PERS" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_MANA" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_KEK" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_HRM" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_ICIM" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_SF" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_ADZU" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_CVLIB" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_TOTAL" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	if tablename == "FILE_KEYS_REED" {
		InsertNewKeys(filepath, tablename)
		return nil
	}

	file, err := os.Open(filepath)
	if err != nil {
		//return ErrorHandler(err, ""), jobModel
		return ErrorHandler(err, "")
	}
	defer file.Close()

	bom := make([]byte, 3)
	file.Read(bom)
	if string(bom) != "\xef\xbb\xbf" {
		file.Seek(0, 0)
	}

	records, err := gocsv.CSVToMaps(file)
	if err != nil {

		return ErrorHandler(err, "uh oh")
	}
	//if tablename == "JOBS" && len(records) > 0 {
	if tablename == "JOBS" && len(records) > 0 {

		Job_And_search_loader(records, tablename, filepath)
		return nil
	}

	if tablename == "JOBS_DEED" && len(records) > 0 {

		Job_And_search_loader(records, tablename, filepath)
		return nil
	}

	// if tablename == "DEADLINK" && len(records) > 0 {
	// 	RedirectTableUpdate(records)
	// }
	if tablename == "JOBS_ASH" && len(records) > 0 {
		Job_and_search_loader_ash(records, tablename, filepath)
		return nil
	}
	if tablename == "TEAM_ASH" && len(records) > 0 {
		Team_loader_ash(records, filepath)
		return nil
	}
	if tablename == "UPDATED_JOBS_ASH" && len(records) > 0 {
		Update_jobs_ash(records)
		return nil
	}

	if tablename == "DEADLINKS_ASH" && len(records) > 0 {
		Job_and_search_loader_ash(records, tablename, filepath)
		return nil
	}

	if tablename == "JOBS_GREEN" && len(records) > 0 {
		Job_and_search_loader_green(records, tablename, filepath)
		return nil
	}

	if tablename == "DEADLINKS_GREEN" && len(records) > 0 {
		Job_and_search_loader_green(records, tablename, filepath)
		return nil
	}

	if tablename == "DEPARTMENT_GREEN" && len(records) > 0 {
		Green_DepartmentUpdate(records, filepath)
		return nil
	}

	if tablename == "JOB_METADATA" && len(records) > 0 {
		Jobs_MetadataLoaderFill(records)
		return nil
	}

	if tablename == "JOB_LIFECYCLE" && len(records) > 0 {
		Jobs_LifecycleLoader(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_DEED" && len(records) > 0 {
		Jobs_LifecycleDeedLoader(records, tablename, filepath)
		return nil
	}
	if tablename == "JOB_LIFECYCLE_ASH" && len(records) > 0 {
		Jobs_LifecycleAshLoader(records, tablename, filepath)
		return nil
	}
	if tablename == "JOB_LIFECYCLE_GREEN" && len(records) > 0 {
		Jobs_LifecycleGreenLoader(records, tablename, filepath)
		return nil
	}
	if tablename == "JOB_LIFECYCLE_WORK" && len(records) > 0 {
		Jobs_LifecycleWorkLoader(records, tablename, filepath)
		return nil
	}
	if tablename == "JOB_LIFECYCLE_LEV" && len(records) > 0 {
		Jobs_LifecycleLevLoader(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_ORAC" && len(records) > 0 {
		Jobs_LifecycleOracLoader(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_SMART" && len(records) > 0 {
		Jobs_LifecycleSmartLoader(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_BAMBI" && len(records) > 0 {
		Jobs_LifecycleBambiLoader(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_WORKAB" && len(records) > 0 {
		Jobs_LifecycleWorkabLoader(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_UPDATE" && len(records) > 0 {
		Jobs_LifeCycleLiveRolesUpdater(records, filepath)
		return nil
	}

	if tablename == "COMPANY_WORK" && len(records) > 0 {
		Company_Work(records, tablename)
		return nil
	}

	if tablename == "COMPANY_LEV" && len(records) > 0 {
		Company_Lev(records)
		return nil
	}

	if tablename == "COMPANY_ORAC" && len(records) > 0 {

		Company_Orac(records, tablename)
		return nil
	}

	if tablename == "COMPANY_SMART" && len(records) > 0 {

		Company_Smart(records, tablename)
		return nil
	}

	if tablename == "COMPANY_BAMBI" && len(records) > 0 {

		Company_Bambi(records, tablename)
		return nil
	}

	if tablename == "COMPANY_WORKAB" && len(records) > 0 {

		Company_Workab(records, tablename)
		return nil
	}

	if tablename == "COMPANY_RIP" && len(records) > 0 {
		Company_Rip(records, tablename)
		return nil
	}

	if tablename == "COMPANY_PIN" && len(records) > 0 {
		Company_Pin(records, tablename)
		return nil
	}
	if tablename == "DEPARTMENT_PIN" && len(records) > 0 {
		Department_Pin(records)
		return nil
	}

	if tablename == "JOBS_PIN" && len(records) > 0 {
		Job_and_search_loader_pin(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_PIN" && len(records) > 0 {
		Jobs_LifecyclePin(records, tablename, filepath)
		return nil
	}

	if tablename == "DEADLINKS_PIN" && len(records) > 0 {
		DeadLinks_Pin(records, filepath)
		return nil
	}

	if tablename == "COMPANY_ZOHO" && len(records) > 0 {
		Company_Zoho(records, tablename)
		return nil
	}

	if tablename == "JOBS_ZOHO" && len(records) > 0 {
		Job_and_search_loader_zoho(records, tablename, filepath)
		return nil
	}
	if tablename == "JOB_LIFECYCLE_ZOHO" && len(records) > 0 {
		Jobs_LifecycleZoho(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_ZOHO" && len(records) > 0 {
		Live_Zoho(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_ZOHO" && len(records) > 0 {
		DeadLinks_Zoho(records, filepath)
		return nil
	}

	if tablename == "COMPANY_JAZZ" && len(records) > 0 {
		Company_Jazz(records, tablename)
		return nil
	}

	if tablename == "DEPARTMENT_JAZZ" && len(records) > 0 {
		Department_Jazz(records)
		return nil
	}

	if tablename == "JOBS_JAZZ" && len(records) > 0 {
		Job_and_search_loader_jazz(records, tablename, filepath)
		return nil
	}
	if tablename == "JOB_LIFECYCLE_JAZZ" && len(records) > 0 {
		Jobs_LifecycleJazz(records, tablename, filepath)
		return nil
	}

	if tablename == "JOBS_WORK_PARTIAL" && len(records) > 0 {
		Job_and_search_loader_work(records, tablename, filepath)
		return nil
	}
	if tablename == "DEPARTMENT_RIP" && len(records) > 0 {
		Department_Rip(records)
		return nil
	}

	if tablename == "JOBS_RIP" && len(records) > 0 {
		Job_and_search_loader_rip(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_RIP" && len(records) > 0 {
		Jobs_LifecycleRip(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_RIP" && len(records) > 0 {
		Live_Rip(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_RIP" && len(records) > 0 {
		DeadLinks_Rip(records, filepath)
		return nil
	}

	if tablename == "JOBS_WORK" && len(records) > 0 {
		LoadFullJobs(records)
		if err := LoadFullJobs(records); err != nil {
			fmt.Println("LoadFullJobs failed:", err)
			return err
		}
		return nil
	}

	if tablename == "JOBS_BAMBI_PARTIAL" && len(records) > 0 {
		Job_and_search_loader_bambi(records, tablename, filepath)
		return nil
	}

	if tablename == "JOBS_BAMBI" && len(records) > 0 {
		LoadFullJobsBambi(records)
		return nil
	}

	if tablename == "JOBS_WORKAB_PARTIAL" && len(records) > 0 {
		Job_and_search_loader_workab(records, tablename, filepath)
		return nil
	}

	if tablename == "JOBS_WORKAB" && len(records) > 0 {
		LoadFullJobsWorkab(records)
		return nil
	}

	if tablename == "JOBS_LEV" && len(records) > 0 {
		Job_and_search_loader_lev(records, tablename, filepath)
		return nil
	}

	if tablename == "JOBS_ORAC" && len(records) > 0 {
		Job_and_search_loader_orac(records, tablename, filepath)
		return nil
	}

	fmt.Println("records length:", len(records))
	if tablename == "JOB_LIFECYCLE_UPDATE_SUSPENDED" && len(records) > 0 {
		Jobs_LifeCycleSuspendedRolesUpdater(records, filepath)
		return nil
	}

	if tablename == "JOBS_SMART" && len(records) > 0 {
		Job_and_search_loader_SMART(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_DESCRIPTIONS_SMART" && len(records) > 0 {
		Job_description_loader_SMART(records, tablename, filepath)
		return nil
	}
	if tablename == "COMPANY_TAILOR" && len(records) > 0 {
		Company_Tailor(records, tablename)
		return nil
	}

	if tablename == "JOBS_TAILOR" && len(records) > 0 {
		Job_and_search_loader_tailor(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_TAILOR" && len(records) > 0 {
		Jobs_LifecycleTailor(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_TAILOR" && len(records) > 0 {
		Live_Tailor(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_TAILOR" && len(records) > 0 {
		DeadLinks_Tailor(records, filepath)
		return nil
	}

	if tablename == "COMPANY_RECRUIT" && len(records) > 0 {
		Company_Recruit(records, tablename)
		return nil
	}

	if tablename == "JOBS_RECRUIT" && len(records) > 0 {
		Job_and_search_loader_recruit(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_RECRUIT" && len(records) > 0 {
		Jobs_LifecycleRecruit(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_RECRUIT" && len(records) > 0 {
		Live_Recruit(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_RECRUIT" && len(records) > 0 {
		DeadLinks_Recruit(records, filepath)
		return nil
	}

	if tablename == "COMPANY_BREZ" && len(records) > 0 {
		Company_Brez(records, tablename)
		return nil
	}

	if tablename == "JOBS_BREZ" && len(records) > 0 {
		Job_and_search_loader_brez(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_BREZ" && len(records) > 0 {
		Jobs_LifecycleBrez(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_BREZ" && len(records) > 0 {
		Live_Brez(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_BREZ" && len(records) > 0 {
		DeadLinks_Brez(records, filepath)
		return nil
	}

	if tablename == "COMPANY_DOV" && len(records) > 0 {
		Company_Dover(records, tablename)
		return nil
	}

	if tablename == "JOBS_DOV" && len(records) > 0 {
		Job_and_search_loader_dover(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_DOV" && len(records) > 0 {
		Jobs_LifecycleDover(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_DOV" && len(records) > 0 {
		Live_Dover(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_DOV" && len(records) > 0 {
		DeadLinks_Dover(records, filepath)
		return nil
	}

	if tablename == "COMPANY_GEM" && len(records) > 0 {
		Company_Gem(records, tablename)
		return nil
	}

	if tablename == "DEPARTMENT_GEM" && len(records) > 0 {
		Department_Gem(records)
		return nil
	}

	if tablename == "JOBS_GEM" && len(records) > 0 {
		Job_and_search_loader_gem(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_GEM" && len(records) > 0 {
		Jobs_LifecycleGem(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_GEM" && len(records) > 0 {
		Live_Gem(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_GEM" && len(records) > 0 {
		DeadLinks_Gem(records, filepath)
		return nil
	}

	if tablename == "COMPANY_JOBVITE" && len(records) > 0 {
		Company_Jobvite(records, tablename)
		return nil
	}

	if tablename == "DEPARTMENT_JOBVITE" && len(records) > 0 {
		Department_Jobvite(records)
		return nil
	}

	if tablename == "JOBS_JOBVITE" && len(records) > 0 {
		Job_and_search_loader_jobvite(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_JOBVITE" && len(records) > 0 {
		Jobs_LifecycleJobvite(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_JOBVITE" && len(records) > 0 {
		Live_Jobvite(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_JOBVITE" && len(records) > 0 {
		DeadLinks_Jobvite(records, filepath)
		return nil
	}

	if tablename == "COMPANY_HOME" && len(records) > 0 {
		Company_Home(records, tablename)
		return nil
	}

	if tablename == "DEPARTMENT_HOME" && len(records) > 0 {
		Department_Home(records)
		return nil
	}

	if tablename == "JOBS_HOME" && len(records) > 0 {
		Job_and_search_loader_home(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_HOME" && len(records) > 0 {
		Jobs_LifecycleHome(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_HOME" && len(records) > 0 {
		Live_Home(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_HOME" && len(records) > 0 {
		DeadLinks_Home(records, filepath)
		return nil
	}

	if tablename == "COMPANY_PERS" && len(records) > 0 {
		Company_Personio(records, tablename)
		return nil
	}

	if tablename == "DEPARTMENT_PERS" && len(records) > 0 {
		Department_Personio(records)
		return nil
	}

	if tablename == "JOBS_PERS" && len(records) > 0 {
		Job_and_search_loader_personio(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_PERS" && len(records) > 0 {
		Jobs_LifecyclePersonio(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_PERS" && len(records) > 0 {
		Live_Personio(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_PERS" && len(records) > 0 {
		DeadLinks_Personio(records, filepath)
		return nil
	}

	if tablename == "COMPANY_MANA" && len(records) > 0 {
		Company_Manatal(records, tablename)
		return nil
	}

	if tablename == "JOBS_MANA" && len(records) > 0 {
		Job_and_search_loader_manatal(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_MANA" && len(records) > 0 {
		Jobs_LifecycleManatal(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_MANA" && len(records) > 0 {
		Live_Manatal(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_MANA" && len(records) > 0 {
		DeadLinks_Manatal(records, filepath)
		return nil
	}

	if tablename == "COMPANY_ICIM" && len(records) > 0 {
		Company_Icim(records, tablename)
		return nil
	}

	if tablename == "DEPARTMENT_ICIM" && len(records) > 0 {
		Department_Icim(records)
		return nil
	}

	if tablename == "JOBS_ICIM" && len(records) > 0 {
		Job_and_search_loader_icim(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_DESCRIPTION_ICIM" && len(records) > 0 {
		Job_Description_Icim(records)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_ICIM" && len(records) > 0 {
		Jobs_LifecycleIcim(records, tablename, filepath)
		return nil
	}

	if tablename == "COMPANY_KEK" && len(records) > 0 {
		Company_Keka(records, tablename)
		return nil
	}

	if tablename == "DEPARTMENT_KEK" && len(records) > 0 {
		Department_Keka(records)
		return nil
	}

	if tablename == "JOBS_KEK" && len(records) > 0 {
		Job_and_search_loader_keka(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_DESCRIPTION_KEK" && len(records) > 0 {
		Jobs_Description_Keka(records, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_KEK" && len(records) > 0 {
		Jobs_LifecycleKeka(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_KEK" && len(records) > 0 {
		Live_Keka(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_KEK" && len(records) > 0 {
		DeadLinks_Keka(records, filepath)
		return nil
	}

	if tablename == "COMPANY_HRM" && len(records) > 0 {
		Company_Hrm(records, tablename)
		return nil
	}

	if tablename == "DEPARTMENT_HRM" && len(records) > 0 {
		Department_HRM(records)
		return nil
	}

	if tablename == "JOBS_HRM" && len(records) > 0 {
		Job_and_search_loader_hrm(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_DESCRIPTION_HRM" && len(records) > 0 {
		Job_Description_Hrm(records)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_HRM" && len(records) > 0 {
		Jobs_LifecycleHrm(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_HRM" && len(records) > 0 {
		Live_Hrm(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_HRM" && len(records) > 0 {
		DeadLinks_Hrm(records, filepath)
		return nil
	}

	if tablename == "COMPANY_SF" && len(records) > 0 {
		Company_SF(records, tablename)
		return nil
	}

	if tablename == "DEPARTMENT_SF" && len(records) > 0 {
		Department_SF(records)
		return nil
	}

	if tablename == "JOBS_SF" && len(records) > 0 {
		Job_and_search_loader_sf(records, tablename, filepath)
		return nil
	}

	if tablename == "JOB_DESCRIPTION_SF" && len(records) > 0 {
		JobDescription_SF(records, filepath)
		return nil
	}

	if tablename == "JOB_LIFECYCLE_SF" && len(records) > 0 {
		Jobs_LifecycleSF(records, tablename, filepath)
		return nil
	}

	if tablename == "LIVE_SF" && len(records) > 0 {
		Live_SF(records, filepath)
		return nil
	}

	if tablename == "DEADLINKS_SF" && len(records) > 0 {
		DeadLinks_SF(records, filepath)
		return nil
	}

	if tablename == "COMPANY_CVLIB" && len(records) > 0 {
		Company_Cvlib(records, tablename)
		return nil
	}
	if tablename == "JOBS_CVLIB" && len(records) > 0 {
		return Job_and_search_loader_cvlib(records, tablename, filepath)
	}
	if tablename == "JOB_DESCRIPTIONS_CVLIB" && len(records) > 0 {
		Job_Descriptions_Cvlib(records, tablename)
		return nil
	}
	if tablename == "JOB_LIFECYCLE_CVLIB" && len(records) > 0 {
		Jobs_LifecycleCvlib(records, tablename, filepath)
		return nil
	}

	if tablename == "COMPANY_ADZU" && len(records) > 0 {
		return Company_Adzu(records)
	}

	if tablename == "JOBS_ADZU" && len(records) > 0 {
		return Job_and_search_loader_adzu(records, filepath)
	}

	if tablename == "JOB_LIFECYCLE_ADZU" && len(records) > 0 {
		return Jobs_LifecycleAdzu(records, tablename, filepath)
	}

	if tablename == "COMPANY_REED" && len(records) > 0 {
		Company_Reed(records)
		return nil
	}
	if tablename == "JOBS_REED" && len(records) > 0 {
		Job_and_search_loader_reed(records, filepath)
		return nil
	}
	if tablename == "LIVE_REED" && len(records) > 0 {
		Live_Reed(records, filepath)
		return nil
	}
	if tablename == "DEADLINKS_REED" && len(records) > 0 {
		DeadLinks_Reed(records, filepath)
		return nil
	}

	if tablename == "COMPANY_TOTAL" && len(records) > 0 {
		return Company_Total(records)
	}

	if tablename == "JOBS_TOTAL" && len(records) > 0 {
		return Job_and_search_loader_total(records, filepath)
	}

	if tablename == "JOB_LIFECYCLE_TOTAL" && len(records) > 0 {
		return Jobs_LifecycleTotal(records, tablename, filepath)
	}

	if tablename == "JOB_DESCRIPTIONS_TOTAL" && len(records) > 0 {
		return Job_DescriptionsTotal(records)
	}

	for index, record := range records {
		fmt.Println(record)
		fmt.Println(" ")
		value, err := ModelLoader(tablename, record)

		if err != nil {
			//return ErrorHandler(err, "you brought this on yourself")
			//dont return process other records
			fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))

			continue
		}

		AddNewRow(value, tablename)

	}

	return nil
}

func InsertNewKeys(filepath string, tablename string) error {

	file, err := os.Open(filepath)
	if err != nil {
		//return ErrorHandler(err, ""), jobModel
		return ErrorHandler(err, "filepat open issue")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {

		key := models.File_key{
			File_name: scanner.Text(),
		}

		AddNewRow(key, tablename)
	}

	return nil

}

func Job_And_search_loader(records []map[string]string, tablename string, filepath string) {
	search_term := models.Search_term{Search_term: records[0]["search_term"]}
	if tablename != "JOBS" {
		AddNewRow(search_term, "SEARCH_TERM_DEED")
	} else {
		AddNewRow(search_term, "SEARCH_TERM")
	}
	search_term_id, err := getSearchTermIdHelper(records[0]["search_term"], tablename)
	if err != nil {
		fmt.Println("err observed in search term retrieval", ErrorHandler(err, "you brought this on yourself"))
	}

	var meta_data []string

	if tablename != "JOBS" {
		meta_data = strings.Split(strings.Split(strings.Split(filepath, "processedJobsInd-")[1], ".csv")[0], "_")

	} else {
		//workflowid := strings.Split(strings.Split(filepath, "processedJobs-")[1], ".csv")[0]
		meta_data = strings.Split(strings.Split(strings.Split(filepath, "processedJobs-")[1], ".csv")[0], "_")
	}
	workflowid := meta_data[0]
	timestamp, err := parseTimestamp(meta_data[1])

	if err != nil {
		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
	}
	//InsertTime := time.Now()
	InsertTime := timestamp
	DuplicateCount := 0

	SearchWorkflow := models.SearchWorkflow{
		Workflow_id:      workflowid,
		Search_term_id:   search_term_id,
		Run_at:           InsertTime,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if tablename != "JOBS" {
		_, err := AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_DEED")
		if err != nil {
			fmt.Println("workflow insert failed:", err)
			return
		}
	} else {
		AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW")

	}

	if tablename != "JOBS" {
		for index, record := range records {

			value, err := JobLoaderDeed(record, timestamp)
			if err != nil {
				fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			//skipped, _ := AddNewRow(value, tablename)
			skipped, err := AddNewRow(value, tablename)

			if err != nil {
				fmt.Println("Error occured ", ErrorHandler(err, "yep"))
				break
			}

			DuplicateCount += skipped

			JobSearchWorkflow := models.JOB_SEARCH_TERM_DEED{
				Job_id:      value.Job_id,
				Workflow_id: workflowid,
				Is_new_job:  skipped == 0,
			}
			AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_DEED")
		}
	} else {
		for index, record := range records {

			value, err := JobLoader(record)
			if err != nil {
				fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			//skipped, _ := AddNewRow(value, tablename)
			skipped, err := AddNewRow(value, tablename)

			if err != nil {
				fmt.Println("Error occured ", ErrorHandler(err, "yep"))
				break
			}

			DuplicateCount += skipped

			JobSearchWorkflow := models.JOB_SEARCH_TERM{
				Job_id:      value.Job_id,
				Workflow_id: workflowid,
				Is_new_job:  skipped == 0,
			}
			AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM")
		}
	}

	// if tablename != "JOBS" {
	// 	DuplicateCount = AddJobToDb(records, tablename, DuplicateCount, workflowid, JobLoaderDeed)
	// }

	//UpdateSearchWorkflowCounts(workflowid, len(records), len(records)-DuplicateCount, tablename)
	if err := UpdateSearchWorkflowCounts(workflowid, len(records), len(records)-DuplicateCount, tablename); err != nil {
		fmt.Println("failed to update workflow counts:", err)
	}
}
func Job_and_search_loader_ash(records []map[string]string, tablename string, filepath string) {

	db, err := ConnectDb() //awful

	if err != nil {
		ErrorHandler(err, "db conn error")
	}
	defer db.Close()
	var meta_data []string
	if strings.HasPrefix(filepath, "deadlink") {

		if err != nil {
			fmt.Println("record at index: has not been saved")
		}
		meta_data = strings.Split(strings.Split(strings.Split(filepath, "deadlinks-")[1], ".csv")[0], "_")
		timestamp, err := parseTimestamp(meta_data[1])
		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		for _, record := range records {

			origin := record["origin"]

			switch origin {
			case "link":
				job_id, _ := strconv.Atoi(record["job_id"])
				db.Exec("UPDATE REDIRECT_LINK SET status_ash ='done' WHERE job_id = $1", job_id)
			case "deed":
				db.Exec("UPDATE REDIRECT_DEED SET visited = TRUE WHERE job_id = $1", record["job_id"])

			case "ashby":
				db.Exec("UPDATE JOB_LIFECYCLE_ASH SET first_seen_closed_at = $1 , job_state = $2 where job_id = $3", timestamp, false, record["job_id"])
			}
		}
		return
	} else if strings.HasPrefix(filepath, "processedJobsAsh") {
		meta_data = strings.Split(strings.Split(strings.Split(filepath, "processedJobsAsh-")[1], ".csv")[0], "_")
	} else {
		meta_data = strings.Split(strings.Split(strings.Split(filepath, "AshJobsByCompany-")[1], ".csv")[0], "_")
	}
	workflowid, _, err := parseFilename(filepath)
	timestamp, err := parseTimestamp(meta_data[1])
	if err != nil {
		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
	}
	//InsertTime := time.Now()

	InsertTime := timestamp
	DuplicateCount := 0
	SearchWorkflow := models.SearchWorkflowAsh{
		Workflow_id:      workflowid,
		Run_at:           InsertTime,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	_, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_ASH")
	if err != nil {
		fmt.Println("workflow insert failed:", err)
		return
	}

	for index, record := range records {
		value, err := JobLoaderAsh(record)
		if err != nil {
			fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
			continue
		}
		//skipped, _ := AddNewRow(value, tablename)
		skipped, err := AddNewRow(value, tablename)

		if err != nil {
			fmt.Println("Error occured ", ErrorHandler(err, "yep"))
			break
		}
		DuplicateCount += skipped

		// job row is persisted at this point — safe to mark redirect status done
		if value.OriginLinkID != nil {
			if _, err := db.Exec(
				`UPDATE redirect_link SET status_ash = 'done' WHERE job_id = $1 AND status_ash = 'in_progress'`,
				*value.OriginLinkID,
			); err != nil {
				fmt.Println("failed to update redirect_link for job_id", *value.OriginLinkID, ErrorHandler(err, "redirect update failed"))
			}
		} else if value.Origin_deed_id != nil {
			if _, err := db.Exec(
				`UPDATE redirect_deed SET VISITED = TRUE WHERE job_id = $1`,
				*value.Origin_deed_id,
			); err != nil {
				fmt.Println("failed to update redirect_deed for job_id", *value.Origin_deed_id, ErrorHandler(err, "redirect update failed"))
			}
		}

		// JobSearchWorkflow := models.JOB_SEARCH_TERM_ASH{
		// 	Job_id:      value.JobID,
		// 	Workflow_id: workflowid,
		// 	Is_new_job:  skipped == 0,
		// }
		// _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_ASH")
		// if err != nil {
		// 	fmt.Println("job search term insert failed for job_id", value.JobID, ErrorHandler(err, "yep"))
		// }
	}

	//UpdateSearchWorkflowCounts(workflowid, len(records), len(records)-DuplicateCount, tablename)
	newJobs := len(records) - DuplicateCount
	_, err = db.Exec(`
		INSERT INTO SEARCH_WORKFLOW_ASH (workflow_id, run_at, total_jobs_found, net_new_jobs)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (workflow_id) DO UPDATE SET
			run_at           = LEAST(SEARCH_WORKFLOW_ASH.run_at, EXCLUDED.run_at),
			total_jobs_found = SEARCH_WORKFLOW_ASH.total_jobs_found + EXCLUDED.total_jobs_found,
			net_new_jobs     = SEARCH_WORKFLOW_ASH.net_new_jobs + EXCLUDED.net_new_jobs`,
		workflowid, timestamp, len(records), newJobs,
	)
	if err != nil {
		fmt.Println("workflow upsert failed:", ErrorHandler(err, "yep"))
	}
}

func Update_jobs_ash(records []map[string]string) {
	db, err := ConnectDb()

	if err != nil {
		fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
	}
	defer db.Close()
	for index, record := range records {
		value, err := JobLoaderAsh(record)
		if err != nil {
			fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
			continue
		}
		_, err = db.Exec("UPDATE JOBS_ASH SET is_listed = $1 , department_name = $2 , team_names = $3 , job_url = $4 where job_id = $5", value.IsListed, value.DepartmentName, value.TeamNames, value.JobURL, value.JobID)
		if err != nil {
			fmt.Println("update failed at index:", index, ErrorHandler(err, "you brought this on yourself"))
			continue
		}
	}

}
func Job_and_search_loader_green(records []map[string]string, tablename string, filepath string) error {

	db, err := ConnectDb() //awful
	if err != nil {
		ErrorHandler(err, "db conn error")
	}
	defer db.Close()
	var meta_data []string

	if strings.HasPrefix(filepath, "deadlink") {

		if err != nil {
			fmt.Println("record at index: has not been saved")
		}
		meta_data := strings.Split(strings.Split(strings.Split(filepath, "deadlinks-")[1], ".csv")[0], "_")

		timestamp, err := parseTimestamp(meta_data[1])
		if err != nil {
			fmt.Println("bad timestamp parse")
			return err
		}
		for _, record := range records {

			origin := record["origin"]

			switch origin {
			case "link":
				job_id, _ := strconv.Atoi(record["job_id"])
				db.Exec("UPDATE REDIRECT_LINK SET status_green ='done' WHERE job_id = $1", job_id)

			case "green":
				job_id, _ := strconv.Atoi(record["job_id"])
				// db.Exec("UPDATE job_lifecycle_green SET first_seen_closed_at = $1, job_state = $2 WHERE job_id = $3", timestamp, true, job_id)
				db.Exec("UPDATE job_lifecycle_green SET first_seen_closed_at = $1, job_state = $2 WHERE job_id = $3", timestamp, false, job_id)
			default:
				db.Exec("UPDATE REDIRECT_DEED SET visited = TRUE WHERE job_id = $1", record["job_id"])
			}
		}
		return nil
	} else if strings.HasPrefix(filepath, "processedJobsGreen") {
		meta_data = strings.Split(strings.Split(strings.Split(filepath, "processedJobsGreen-")[1], ".csv")[0], "_")
	}
	// } else {
	// 	//TODO FIX THIS shoulg this e GreenJobsBy company ?
	// 	meta_data = strings.Split(strings.Split(strings.Split(filepath, "AshJobsByCompany-")[1], ".csv")[0], "_")
	// }

	workflowid := meta_data[0]
	timestamp, err := parseTimestamp(meta_data[1])
	if err != nil {
		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
	}
	InsertTime := timestamp
	DuplicateCount := 0
	SearchWorkflow := models.SearchWorkflowGreen{
		Workflow_id:      workflowid,
		Run_at:           InsertTime,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	_, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_GREEN")
	if err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}
	FailedCount := 0
	LinkFailedCount := 0
	for index, record := range records {
		value, err := JobLoaderGreen(record)
		if err != nil {
			fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
			continue
		}
		//err = Green_DepartmentUpdate(db, value, timestamp)

		// if err != nil {
		// 	fmt.Println("bad insert on company update")
		// 	continue
		// }
		//skipped, _ := AddNewRow(value, tablename)
		skipped, err := AddNewRow(value, tablename)

		if err != nil {
			fmt.Println("Error occured ", ErrorHandler(err, "yep"))
			FailedCount++
			continue
		}
		DuplicateCount += skipped
		if value.OriginLinkID != nil {
			if _, err := db.Exec(
				`UPDATE redirect_link SET status_green = 'done' WHERE job_id = $1 AND status_green = 'in_progress'`,
				*value.OriginLinkID,
			); err != nil {
				fmt.Println("failed to update redirect_link for job_id", *value.OriginLinkID, ErrorHandler(err, "redirect update failed"))
			}
		} else if value.Origin_deed_id != nil {
			if _, err := db.Exec(
				`UPDATE redirect_deed SET VISITED = TRUE WHERE job_id = $1 `,
				*value.Origin_deed_id,
			); err != nil {
				fmt.Println("failed to update redirect_green for job_id", *value.Origin_deed_id, ErrorHandler(err, "redirect update failed"))
			}
		}
		JobSearchWorkflow := models.JOB_SEARCH_TERM_GREEN{
			Job_id:      value.JobID,
			Workflow_id: workflowid,
			Is_new_job:  skipped == 0,
		}
		_, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_GREEN")
		if err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%d: %v", workflowid, value.JobID, err)
		}

	}
	//UpdateSearchWorkflowCounts(workflowid, len(records), len(records)-DuplicateCount, tablename)
	if FailedCount > 0 || LinkFailedCount > 0 {
		log.Printf("workflow %s: %d records failed, %d link inserts failed", workflowid, FailedCount, LinkFailedCount)
	}

	if err := RecountSearchWorkflow(db, "search_workflow_green", "job_search_term_green", workflowid); err != nil {
		return ErrorHandler(err, "recount failed")
	}

	return nil
}

func ModelLoader(tablename string, record map[string]string) (interface{}, error) {

	switch tablename {
	case "COMPANY":
		return CompanyLoader(record)
	case "COMPANY_DEED":
		return CompanyDeedLoader(record)
	case "COMPANY_GREEN":
		return Company_GreenLoader(record)
	case "COMPANY_ASH":
		return Company_AshLoader(record)
	// case "COMPANY_WORK":
	// 	return Company_WorkLoader(record)

	case "COMPANY_METADATA":
		return Company_MetadataLoader(record)
	case "COMPANY_METADATA_DEED":
		return Company_MetadataDeedLoader(record)

	// case "JOBS_ASH":
	// 	return JobLoaderAsh(record)
	// case "JOBS":
	// 	return JobLoader(record)
	// case "JOB_METADATA":
	// 	return Jobs_MetadataLoader(record)
	case "JOB_DESCRIPTION":
		return Jobs_DescriptionLoader(record)
	case "JOB_DESCRIPTION_DEED":
		return Jobs_DescriptionDeedLoader(record)

	case "JOB_DESCRIPTIONS_ASH":
		return Jobs_DescriptionAshLoader(record)

	case "JOB_DESCRIPTIONS_GREEN":
		return Jobs_DescriptionGreenLoader(record)

	case "JOB_DESCRIPTIONS_WORK":
		return Jobs_DescriptionWorkLoader(record)

	case "JOB_DESCRIPTIONS_LEV":
		return Jobs_DescriptionLevLoader(record)

	case "JOB_DESCRIPTIONS_ORAC":
		return Jobs_DescriptionOracLoader(record)

	case "JOB_DESCRIPTIONS_BAMBI":
		return Jobs_DescriptionBambiLoader(record)

	case "JOB_DESCRIPTIONS_WORKAB":
		return Jobs_DescriptionWorkabLoader(record)

	case "JOB_DESCRIPTIONS_RIP":
		return Jobs_DescriptionRipLoader(record)

	case "JOB_DESCRIPTIONS_TAILOR":
		return Jobs_DescriptionTailorLoader(record)

	case "JOB_DESCRIPTIONS_RECRUIT":
		return Jobs_DescriptionRecruitLoader(record)

	case "JOB_DESCRIPTIONS_BREZ":
		return Jobs_DescriptionBrezLoader(record)

	case "JOB_DESCRIPTIONS_PIN":
		return Jobs_DescriptionPinLoader(record)

	case "JOB_DESCRIPTIONS_JAZZ":
		return Jobs_DescriptionJazzLoader(record)

	case "JOB_DESCRIPTIONS_ZOHO":
		return Jobs_DescriptionZohoLoader(record)

	case "JOB_DESCRIPTIONS_DOV":
		return Jobs_DescriptionDoverLoader(record)

	case "JOB_DESCRIPTIONS_GEM":
		return Jobs_DescriptionGemLoader(record)

	case "JOB_DESCRIPTIONS_HOME":
		return Jobs_DescriptionHomeLoader(record)

	case "JOB_DESCRIPTIONS_JOBVITE":
		return Jobs_DescriptionJobviteLoader(record)

	case "JOB_DESCRIPTIONS_PERS":
		return Jobs_DescriptionPersonioLoader(record)

	case "JOB_DESCRIPTIONS_MANA":
		return Jobs_DescriptionManatalLoader(record)

	case "JOB_DESCRIPTIONS_ICIM":
		return Jobs_DescriptionIcimLoader(record)

		// case "JOB_DESCRIPTIONS_SMART":
		// 	return Jobs_DescriptionSmartLoader(record)

	case "JOB_DESCRIPTIONS_REED":
		return Jobs_DescriptionReedLoader(record)

	case "COMPANY_DETAIL":
		return CompanyDetailLoader(record)

	case "REDIRECT_DEED":
		return RedirectDeedLoader(record)

	default:
		return nil, nil
	}
}

func Jobs_DescriptionLoader(record map[string]string) (models.JobDescription, error) {

	job_id, err := strconv.Atoi(record["job_id"])

	if err != nil {
		return models.JobDescription{}, ErrorHandler(err, "whoops")
	}

	Job_Description := models.JobDescription{
		JobId:          job_id,
		JobDescription: record["job_description"],
		Encodings:      json.RawMessage(record["encodings"]),
	}
	return Job_Description, nil
}

func TeamAshLoader(record map[string]string) (models.COMPANY_ASH_TEAM, error) {

	Ashteam := models.COMPANY_ASH_TEAM{
		TeamId:           record["teamId"],
		TeamName:         record["teamName"],
		DepartmentId:     record["departmentId"],
		ParentTeamId:     NullableString(record["parentTeamId"]),
		TeamExternalName: NullableString(record["teamExternalName"]),
	}
	return Ashteam, nil
}
func Jobs_DescriptionDeedLoader(record map[string]string) (models.JobDescription_DEED, error) {

	job_id := record["job_id"]

	Job_Description := models.JobDescription_DEED{
		JobId:          job_id,
		JobDescription: record["job_description"],
	}
	return Job_Description, nil
}
func Jobs_DescriptionAshLoader(record map[string]string) (models.JobDescription_Ash, error) {

	job_id := record["job_id"]

	Job_Description := models.JobDescription_Ash{
		JobId:          job_id,
		JobDescription: record["descriptionHtml"],
	}
	return Job_Description, nil
}

func Jobs_DescriptionGreenLoader(record map[string]string) (models.JobDescription_Green, error) {

	job_id, err := strconv.Atoi(record["job_id"])

	if err != nil {
		return models.JobDescription_Green{}, ErrorHandler(err, "whoops")
	}

	Job_Description := models.JobDescription_Green{
		JobId:                    job_id,
		JobDescription:           record["job_description"],
		JobDescriptionConclusion: NullableString(record["job_description_conclusion"]),
		Company_about:            NullableString(record["company_about"]),
	}
	return Job_Description, nil
}

func Jobs_DescriptionWorkLoader(record map[string]string) (models.JobDescription_Work, error) {

	job_id := record["job_id"]

	Job_Description := models.JobDescription_Work{
		JobId:          job_id,
		JobDescription: record["jobDescription"],
	}
	return Job_Description, nil
}

func Jobs_DescriptionBambiLoader(record map[string]string) (models.JobDescription_Bambi, error) {

	job_id := record["job_id"]
	if job_id == "" {
		return models.JobDescription_Bambi{}, fmt.Errorf("missing job_id in %v", record)
	}

	Job_Description := models.JobDescription_Bambi{
		JobId:             job_id,
		Description:       record["description"],
		EmploymentStatus:  record["employment_status"],
		MinimumExperience: record["minimum_experience"],
	}
	return Job_Description, nil
}

func Jobs_DescriptionWorkabLoader(record map[string]string) (models.JobDescription_Workab, error) {

	job_id := record["job_id"]
	if job_id == "" {
		return models.JobDescription_Workab{}, fmt.Errorf("missing job_id in %v", record)
	}
	if record["description"] == "" && record["requirements"] == "" && record["benefits"] == "" {
		return models.JobDescription_Workab{}, fmt.Errorf("no description/requirements/benefits for job %s", job_id)
	}

	Job_Description := models.JobDescription_Workab{
		JobId:        job_id,
		Description:  record["description"],
		Requirements: record["requirements"],
		Benefits:     record["benefits"],
	}
	return Job_Description, nil
}
func Jobs_DescriptionLevLoader(record map[string]string) (models.JobDescription_Lev, error) {
	reqs := strings.TrimSpace(record["requirements"])

	var reqJSON json.RawMessage
	switch {
	case reqs == "":
		reqJSON = json.RawMessage("[]") // or "null" if the column allows NULL
	case json.Valid([]byte(reqs)):
		reqJSON = json.RawMessage(reqs)
	default:
		return models.JobDescription_Lev{}, fmt.Errorf("job %s: requirements is not valid JSON", record["job_id"])
	}

	return models.JobDescription_Lev{
		JobId:           record["job_id"],
		JobDescription:  record["jobDescription"],
		Requirements:    reqJSON,
		AdditionalPlain: record["additionalPlain"],
	}, nil
}

func Jobs_DescriptionOracLoader(record map[string]string) (models.JobDescription_Orac, error) {

	job_id := record["job_id"]

	Job_Description := models.JobDescription_Orac{
		JobId:               job_id,
		ShortJobDescription: record["shortjobDescription"],
		JobDescription:      record["jobDescription"],
	}
	return Job_Description, nil
}

func Jobs_DescriptionSmartLoader(record map[string]string) (models.JobDescription_Smart, error) {

	job_id := record["job_id"]

	Job_Description := models.JobDescription_Smart{
		JobId:                 job_id,
		JobDescription:        record["job_description"],
		Qualifications:        record["qualifications"],
		Additionalinformation: record["additional_information"],
	}
	return Job_Description, nil
}

func Jobs_MetadataLoader(record map[string]string) (models.Jobs_metadata, error) {

	job_id, err := strconv.Atoi(record["job_id"])

	if err != nil {
		return models.Jobs_metadata{}, ErrorHandler(err, "uh oh")
	}

	Jobs_metadata := models.Jobs_metadata{
		JobId:           job_id,
		ApplicantsCount: record["applicants_count"],
		CompanyApplyUrl: record["company_apply_url"],
		JobState:        record["job_state"],
	}

	return Jobs_metadata, nil
}
func Jobs_MetadataLoaderFill(records []map[string]string) {

	//sorry
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("errgh", ErrorHandler(err, "you brought this on yourself"))
	}

	defer db.Close()
	for index, record := range records {

		value, err := Jobs_MetadataLoader(record)
		if err != nil {
			fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
			continue
		}

		skipped, err := AddNewRow(value, "JOB_METADATA")
		if err != nil {
			fmt.Println("failed to insert JOB_METADATA for job_id", value.JobId, ErrorHandler(err, "yep"))
			continue
		}

		if skipped == 0 {
			if strings.Contains(value.CompanyApplyUrl, "ashby") {
				if _, err := db.Exec(
					`INSERT INTO redirect_link (job_id) VALUES ($1)`,
					value.JobId,
				); err != nil {
					fmt.Println("Failed to insert redirect_link for job_id", value.JobId, ErrorHandler(err, "yep"))
					continue
				}
			}
			if strings.Contains(value.CompanyApplyUrl, "greenhouse") {
				if _, err := db.Exec(
					`INSERT INTO redirect_link (job_id) VALUES ($1)`,
					value.JobId,
				); err != nil {
					fmt.Println("Failed to insert redirect_deed for job_id", value.JobId, ErrorHandler(err, "yep"))
					continue
				}
			}
			if strings.Contains(value.CompanyApplyUrl, "lever.co") {
				if _, err := db.Exec(
					`INSERT INTO LEV_LINK (job_id_link ,job_url) VALUES ($1, $2) ON CONFLICT (job_id_link) DO NOTHING`,
					value.JobId, value.CompanyApplyUrl,
				); err != nil {
					fmt.Println("Failed to insert redirect_deed for job_id", value.JobId, ErrorHandler(err, "yep"))
					continue
				}
			}
			if strings.Contains(value.CompanyApplyUrl, "workday") {
				if _, err := db.Exec(
					`INSERT INTO WORK_LINK (job_id_link ,job_url) VALUES ($1, $2) ON CONFLICT (job_id_link) DO NOTHING`,
					value.JobId, value.CompanyApplyUrl,
				); err != nil {
					fmt.Println("Failed to insert redirect_deed for job_id", value.JobId, ErrorHandler(err, "yep"))
					continue
				}
			}
			if strings.Contains(value.CompanyApplyUrl, "oracle") {
				if _, err := db.Exec(
					`INSERT INTO ORAC_LINK (job_id_link ,job_url) VALUES ($1, $2) ON CONFLICT (job_id_link) DO NOTHING`,
					value.JobId, value.CompanyApplyUrl,
				); err != nil {
					fmt.Println("Failed to insert redirect_deed for job_id", value.JobId, ErrorHandler(err, "yep"))
					continue
				}
			}
			if strings.Contains(value.CompanyApplyUrl, "workable") {
				if _, err := db.Exec(
					`INSERT INTO WORKAB_LINK (job_id_link ,job_url) VALUES ($1, $2) ON CONFLICT (job_id_link) DO NOTHING`,
					value.JobId, value.CompanyApplyUrl,
				); err != nil {
					fmt.Println("Failed to insert redirect_deed for job_id", value.JobId, ErrorHandler(err, "yep"))
					continue
				}
			}
			if strings.Contains(value.CompanyApplyUrl, "bamboo") {
				if _, err := db.Exec(
					`INSERT INTO BAMBI_LINK (job_id_link ,job_url) VALUES ($1, $2) ON CONFLICT (job_id_link) DO NOTHING`,
					value.JobId, value.CompanyApplyUrl,
				); err != nil {
					fmt.Println("Failed to insert redirect_deed for job_id", value.JobId, ErrorHandler(err, "yep"))
					continue
				}
			}
			if strings.Contains(value.CompanyApplyUrl, "jobs.smartrecruiters") {
				if _, err := db.Exec(
					`INSERT INTO SMART_LINK (job_id_link ,job_url) VALUES ($1, $2) ON CONFLICT (job_id_link) DO NOTHING`,
					value.JobId, value.CompanyApplyUrl,
				); err != nil {
					fmt.Println("Failed to insert redirect_deed for job_id", value.JobId, ErrorHandler(err, "yep"))
					continue
				}
			}
		}
	}
}
func Company_MetadataLoader(record map[string]string) (models.Company_Metadata, error) {

	employeeCount, err := strconv.Atoi(record["employee_count"])

	if err != nil {
		return models.Company_Metadata{}, ErrorHandler(err, "uh oh error parsing employee count ")
	}

	Company_id, err := strconv.Atoi(record["company_id"])

	if err != nil {
		return models.Company_Metadata{}, ErrorHandler(err, "uh oh error parsing company id")
	}

	Company_metadata := models.Company_Metadata{
		CompanyId:          Company_id,
		Industry:           record["industry"],
		Name:               record["company_name"],
		Description:        record["company_about"],
		EmployeeCount:      employeeCount,
		EmployeeCountRange: record["employee_count_range"],
	}

	return Company_metadata, nil
}

func NullableString(s string) *string {

	if s == "" {
		return nil
	}

	return &s
}

func Company_MetadataDeedLoader(record map[string]string) (models.CompanyDeed_Metadata, error) {

	Company_metadata := models.CompanyDeed_Metadata{
		CompanyId:            record["company_id"],
		Name:                 record["company_name"],
		Employee_count_range: NullableString(record["company_size"]),
		Industry:             NullableString(record["industry"]),
		Revenue:              NullableString(record["revenue"]),
		Description:          NullableString(record["description"]),
		Url:                  NullableString(record["company_url"]),
	}

	return Company_metadata, nil
}

func Company_AshLoader(record map[string]string) (models.COMPANY_ASH, error) {

	for k, v := range record {
		fmt.Printf("key=%q value=%q\n", k, v)
	}
	Company_Ash := models.COMPANY_ASH{
		CompanyId:         record["organizationId"],
		Name:              record["companyName"],
		Public_website:    NullableString(record["publicWebsite"]),
		CustomJobsPageUrl: NullableString(record["customJobsPageUrl"]),
		Timezone:          NullableString(record["timezone"]),
		Company_url:       NullableString(record["company_url"]),
	}

	return Company_Ash, nil
}

func Company_GreenLoader(record map[string]string) (models.COMPANY_GREEN, error) {

	company_id, err := strconv.Atoi(record["company_id"])

	if err != nil {
		fmt.Println("timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		return models.COMPANY_GREEN{}, ErrorHandler(err, "whoops")
	}
	Company_Green := models.COMPANY_GREEN{
		CompanyId:         company_id,
		CompanyName:       record["company_name"],
		JobBoardPublicUrl: NullableString(record["job_board_public_url"]),
		DomainUrl:         NullableString(record["domainurl"]),
		Company_url:       NullableString(record["company_url"]),
		CompanyAbout:      NullableString(record["company_about"]),
	}

	return Company_Green, nil
}

func toJSONB(s string) *json.RawMessage {
	if s == "" {
		return nil
	}
	if !json.Valid([]byte(s)) {
		log.Printf("invalid JSON, skipping: %q", s)
		return nil
	}
	raw := json.RawMessage(s)
	return &raw
}
func CompanyDetailLoader(record map[string]string) (models.CompanyDetail, error) {

	staffCount, err := strconv.Atoi(record["staff_count"])
	if err != nil {
		return models.CompanyDetail{}, ErrorHandler(err, "uh oh error parsing employee count ")
	}

	companyId, err := strconv.Atoi(record["company_id"])
	if err != nil {
		return models.CompanyDetail{}, ErrorHandler(err, "uh oh error parsing company id")
	}

	ms, err := strconv.ParseInt(record["created_at"], 10, 64)
	if err != nil {
		return models.CompanyDetail{}, ErrorHandler(err, "uh oh error parsing created_at")
	}
	createdAt := time.Unix(ms/1000, 0).UTC()

	companyDetail := models.CompanyDetail{
		CompanyId:   companyId,
		Name:        record["company_name"],
		CompanySlug: record["company_slug"],
		CompanyUrl:  record["company_url"],
		// Specialties:         json.RawMessage(record["specialties"]),
		// Locations:           json.RawMessage(record["locations"]),
		Specialties:         toJSONB(record["specialties"]),
		Locations:           toJSONB(record["locations"]),
		ExtendedDescription: record["extended_description"],
		StaffCount:          staffCount,
		HeadquarterCity:     record["headquarter_city"],
		Created_at:          createdAt,
	}

	return companyDetail, nil
}

func CompanyLoader(record map[string]string) (models.COMPANY, error) {

	var company_id int

	if record["company_id"] == "N/A" {
		company_id = -1

		record["company"] = "Unknown / individual"
		//return models.COMPANY{}, ErrorHandler(nil, "nil value")
	} else {

		var err error
		company_id, err = strconv.Atoi(record["company_id"])
		if err != nil {
			return models.COMPANY{}, ErrorHandler(err, "uh oh Company id fail parse")

		}
	}

	company := models.COMPANY{
		CompanyId: company_id,
		Name:      record["company"],
		Logo:      record["logo"],
	}

	return company, nil
}

func CompanyDeedLoader(record map[string]string) (models.COMPANY_DEED, error) {

	company_id := record["company_id"]

	company := models.COMPANY_DEED{
		CompanyId:    company_id,
		Name:         record["company_name"],
		Employer_url: record["employer_url"],
	}
	return company, nil
}

func RedirectDeedLoader(record map[string]string) (models.RedirectDeed, error) {

	redirect := models.RedirectDeed{
		JobId:   record["job_id"],
		Job_url: record["job_url"],
	}
	return redirect, nil
}

func JobLoader(record map[string]string) (models.JOBS, error) {

	//companyid, _ := GetCompanyByIdFromName(record["company"])
	job_id, err := strconv.Atoi(urlHelper(record["job_url"]))
	if err != nil {
		return models.JOBS{}, ErrorHandler(err, "uh oh jobid id fail parse")
	}

	var Company_id int

	_, err2 := strconv.Atoi(record["company_id"])
	if err2 != nil {
		//could be a solo person posting the job
		Company_id = -1
	} else {
		Company_id, err = strconv.Atoi(record["company_id"])
		if err != nil {
			return models.JOBS{}, ErrorHandler(err, "uh oh Company id fail parse")

		}
	}

	easy_apply, err := strconv.ParseBool(record["easy_apply"])

	if err != nil {
		return models.JOBS{}, ErrorHandler(err, "uh oh easy apply fail bool parse")
	}

	promoted, err := strconv.ParseBool(record["promoted"])

	if err != nil {
		return models.JOBS{}, ErrorHandler(err, "uh oh prmoted fail bool parse")
	}

	datePosted := record["posted_date"]
	fmt.Println(datePosted, "value")
	time1, err := time.Parse("2006-01-02", datePosted)

	if err != nil {
		return models.JOBS{}, ErrorHandler(err, "something happened with the date")
	}

	job := models.JOBS{
		Job_id:      job_id,
		Title:       record["title"],
		Location:    record["location"],
		Salary:      record["salary"],
		Date_Posted: time1,
		Job_url:     record["job_url"],
		Search_term: record["search_term"],
		Easy_apply:  easy_apply,
		Promoted:    promoted,
		Expiry_Date: time.Now(),
		Company_id:  Company_id,
	}

	return job, nil

}

func scrapeTimeFromFile(path, prefix string) (time.Time, error) {
	name := filepath.Base(path)
	if !strings.HasPrefix(name, prefix+"-") {
		return time.Time{}, fmt.Errorf("unexpected filename %q (want prefix %q)", name, prefix)
	}
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(name, prefix+"-"), ".csv"), "_")
	if len(parts) < 2 {
		return time.Time{}, fmt.Errorf("no timestamp in %q", name)
	}
	return parseTimestamp(parts[len(parts)-1])
}

func parseBoolDefault(s string, def bool) (bool, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return def, nil
	}
	return strconv.ParseBool(s)
}

func parseIntDefault(s string, def int) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return v
}

var daysAgoRe = regexp.MustCompile(`^(\d+)\+?\s*days?\s+ago$`)

func parseJobDate(s string, ref time.Time) (t time.Time, isMin bool, ok bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case s == "":
		return time.Time{}, false, false
	case s == "just posted" || s == "today":
		return ref, false, true
	}
	if m := daysAgoRe.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		return ref.AddDate(0, 0, -n), strings.Contains(s, "+"), true
	}
	if ms, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.UnixMilli(ms).UTC(), false, true
	}
	return time.Time{}, false, false
}

func JobLoaderDeed(record map[string]string, scrapedAt time.Time) (models.JOBS_DEED, error) {

	job_id := strings.TrimSpace(record["job_id"])
	if job_id == "" {
		return models.JOBS_DEED{}, ErrorHandler(errors.New("empty job_id"), "uh oh missing job id")
	}

	organic_apply := parseIntDefault(record["organic_apply"], -1)

	indeed_applyable, err := parseBoolDefault(record["indeedApplyable"], false)
	if err != nil {
		return models.JOBS_DEED{}, ErrorHandler(err, "uh oh indeedApplyable fail bool parse")
	}

	date_published, _, _ := parseJobDate(record["date_published"], scrapedAt)
	date_advertised, _, _ := parseJobDate(record["date_advertised"], scrapedAt)

	job := models.JOBS_DEED{
		Job_id:          job_id,
		Title:           record["title"],
		Date_published:  date_published,
		Date_advertised: date_advertised,
		Job_url:         record["job_url"],
		Search_term:     record["search_term"],
		Organic_apply:   organic_apply,
		Company_id:      record["company_id"],
		Salary:          record["salary"],
		Location:        record["location"],
		IndeedApplyable: indeed_applyable,
		Taxonomy:        NullableJSON(record["taxonomy"]),
	}

	return job, nil
}
func parseNullBool(s string) (sql.NullBool, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return sql.NullBool{Valid: false}, nil
	}
	b, err := strconv.ParseBool(s)
	return sql.NullBool{Bool: b, Valid: err == nil}, err
}

func NullableJSON(s string) *json.RawMessage {
	if s == "" {
		return nil
	}
	rm := json.RawMessage(s)
	return &rm
}

// add boolean to determine what to pass
func JobLoaderAsh(record map[string]string) (models.JobAsh, error) {

	raw, ok := record["isListed"]
	var is_listed bool
	if ok && strings.TrimSpace(raw) != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return models.JobAsh{}, ErrorHandler(err, "uh oh is_listed fail bool parse")
		}
		is_listed = v
	} else {
		is_listed = true
	}

	// "2026-04-16" -> YYYY-MM-DD
	//datePub, err := time.Parse("2006-01-02", record["publishedDate"])

	// if err != nil {
	// 	return models.JobAsh{}, ErrorHandler(err, "uh oh published_date fail time parse")
	// }

	// "2026-05-19T15:40:48.707Z" -> RFC3339 with milliseconds
	//updatedAt, err := time.Parse(time.RFC3339Nano, record["updatedAt"])
	// if err != nil {
	// 	return models.JobAsh{}, ErrorHandler(err, "uh oh updated_at fail time parse")
	// }
	var originLinkID *int64
	var originDeedID *string
	var originAsh *string
	origin := record["origin"]

	switch origin {
	case "link":
		raw := strings.TrimSpace(record["origin_link_id"])
		if raw != "" {
			v, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				log.Printf("invalid origin_link_id %q: %v", raw, err)
			} else {
				originLinkID = &v
			}
		}
	case "deed":
		raw := strings.TrimSpace(record["origin_deed_id"])
		if raw != "" {
			originDeedID = &raw
		}
	default:
		green := "green"
		originAsh = &green
	}
	job := models.JobAsh{
		JobID:    record["job_id"],
		Title:    record["title"],
		IsListed: &is_listed,
		// PublishedDate:  datePub,
		// UpdatedAt:      updatedAt,
		JobURL:           record["job_url"],
		TeamNames:        NullableJSON(record["teamNames"]),
		TeamName:         NullableString(record["teamName"]),
		Team_id:          NullableString(record["teamId"]),
		ParentTeam_id:    NullableString(record["parentTeamId"]),
		TeamExternalName: NullableString(record["teamExternalName"]),
		DepartmentName:   NullableString(record["DepartmentName"]),
		LocationName:     NullableString(record["locationName"]),
		EmploymentType:   NullableString(record["employmentType"]),
		WorkplaceType:    NullableString(record["workplaceType"]),
		Salary:           NullableString(record["salary"]),
		CompanyID:        record["organizationId"],
		OriginLinkID:     originLinkID,
		Origin_deed_id:   originDeedID,
		Origin_ash:       originAsh,
	}
	return job, nil

}

func JobLoaderGreen(record map[string]string) (models.JobGreen, error) {

	job_id, err := strconv.Atoi(record["job_id"])

	if err != nil {
		fmt.Println("jobid conversion went wrong", ErrorHandler(err, "you brought this on yourself"))
		return models.JobGreen{}, ErrorHandler(err, "whoops")
	}

	company_id, err := strconv.Atoi(record["company_id"])

	if err != nil {
		fmt.Println("companyid extraction went wrong", ErrorHandler(err, "you brought this on yourself"))
		return models.JobGreen{}, ErrorHandler(err, "whoops")
	}

	// "2026-05-19T15:40:48.707Z" -> RFC3339 with milliseconds
	datePub, err := time.Parse(time.RFC3339Nano, record["publishedDate"])
	if err != nil {
		return models.JobGreen{}, ErrorHandler(err, "uh oh updated_at fail time parse")
	}
	var originLinkID *int64
	var originDeedID *string
	var origin_green *string
	origin := record["origin"]

	switch origin {
	case "link":
		raw := strings.TrimSpace(record["origin_link_id"])
		if raw != "" {
			v, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				log.Printf("invalid origin_link_id %q: %v", raw, err)
			} else {
				originLinkID = &v
			}
		}
	case "green":
		raw := strings.TrimSpace(record["origin_deed_id"])
		if raw != "" {
			originDeedID = &raw
		}
	default:
		raw := strings.TrimSpace(record["origin_deed_id"])
		if raw != "" {
			origin_green = &raw
		}
	}

	var departmentId *int64
	rawDept := strings.TrimSpace(record["department_id"])
	if rawDept != "" {
		v, err := strconv.ParseInt(rawDept, 10, 64)
		if err != nil {
			log.Printf("invalid department_id %q: %v", rawDept, err)
		} else {
			departmentId = &v
		}
	}

	var departmentPath *json.RawMessage
	rawPath := strings.TrimSpace(record["department_path"])
	if rawPath != "" {
		rm := json.RawMessage(rawPath)
		departmentPath = &rm
	}

	job := models.JobGreen{
		JobID:          job_id,
		Title:          record["title"],
		LocationName:   NullableString(record["locationName"]),
		CompanyID:      company_id,
		Company_name:   record["company_name"],
		JobURL:         record["job_url"],
		RedirectURL:    NullableString(record["redirect_url"]),
		PublishedDate:  datePub,
		DepartmentPath: departmentPath,
		Salary:         NullableString(record["salary"]),
		OriginLinkID:   originLinkID,
		Origin_deed_id: originDeedID,
		Origin_green:   origin_green,
		DepartmentId:   departmentId,
	}
	return job, nil
}

func JobLoaderWork(record map[string]string, companyid int) (models.JobWork, error) {

	datePosted := record["datePosted"]
	fmt.Println(datePosted, "value")
	time1, err := time.Parse("2006-01-02", datePosted)

	if err != nil {
		return models.JobWork{}, ErrorHandler(err, "something happened with the date")
	}

	endDate := record["endDate"]
	var time2 sql.NullTime
	if endDate != "" {
		parsed, err := time.Parse("2006-01-02", endDate)
		if err != nil {
			fmt.Println("failed to parse end date, storing as NULL:", err)
		} else {
			time2 = sql.NullTime{Time: parsed, Valid: true}
		}
	}

	job := models.JobWork{
		JobID:                   record["job_id"],
		Title:                   record["title"],
		CompanyID:               companyid,
		Company_name:            record["companyName"],
		JobURL:                  record["externalUrl"],
		JobCategoryId:           NullableString(record["jobCategoryId"]),
		Location:                NullableString(record["location"]),
		JobRequisitionLocation:  NullableString(record["jobRequisitionLocation"]),
		Country:                 NullableString(record["country"]),
		Date_published:          time1,
		PostedOn:                NullableString(record["postedOn"]),
		TimeLeftToApply:         NullableString(record["timeLeftToApply"]),
		EndDate:                 time2,
		JobPostingEndDateAsText: NullableString(record["jobPostingEndDateAsText"]),
		HiringOrganization:      NullableString(record["hiringOrganization"]),
	}
	return job, nil
}
func JobLoaderPartial(record map[string]string, companyid int) (models.JobWork, error) {
	if record["job_id"] == "" || record["title"] == "" {
		return models.JobWork{}, fmt.Errorf("partial record missing job_id/title")
	}

	jobURL := record["job_url"]
	if jobURL == "" {
		jobURL = record["public_url"]
	}

	return models.JobWork{
		JobID:          record["job_id"],
		Title:          record["title"],
		ApiEndpoint:    record["apiendpoint"],
		CompanyID:      companyid,
		Company_name:   record["companyName"],
		JobURL:         jobURL,
		JobCategoryId:  NullableString(record["jobCategoryId"]),
		Location:       NullableString(record["locationsText"]),
		Date_published: time.Now().UTC().Truncate(24 * time.Hour), // no datePosted available
		// everything else stays NULL / zero
	}, nil
}
func JobLoaderBambiPartial(record map[string]string, companyid int) (models.Job_Bambi, error) {
	if record["job_id"] == "" || record["title"] == "" {
		return models.Job_Bambi{}, fmt.Errorf("partial record missing job_id/title: %v", record)
	}
	if record["job_url"] == "" {
		return models.Job_Bambi{}, fmt.Errorf("partial record missing job_url: %v", record)
	}

	companyID := record["company_id"]
	if companyID == "" {
		companyID = strconv.Itoa(companyid)
	}

	deptID, err := nullableInt64(record["departmentid"])
	if err != nil {
		return models.Job_Bambi{}, fmt.Errorf("bad departmentid for job %s: %w", record["job_id"], err)
	}

	return models.Job_Bambi{
		JobID:        record["job_id"],
		Title:        record["title"],
		CompanyID:    companyID,
		DepartmentID: deptID,
		CompanyName:  record["company_name"],
		JobURL:       record["job_url"],
		APIEndpoint:  record["api_endpoint"],
		Location:     record["location"],
		IsRemote:     record["isremote"],
	}, nil
}
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullInt(s string) (any, error) {
	if s == "" {
		return nil, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func InsertJobBambiPartial(db *sql.DB, job models.Job_Bambi) error {
	companyID, err := strconv.ParseInt(job.CompanyID, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid company_id %q for job %s: %w", job.CompanyID, job.JobID, err)
	}

	_, err = db.Exec(`
		INSERT INTO jobs_bambi
			(job_id, title, company_id, departmentid, company_name, job_url, api_endpoint, location, isremote)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (job_id) DO NOTHING;`,
		job.JobID, job.Title, companyID, job.DepartmentID, job.CompanyName, job.JobURL,
		nullIfEmpty(job.APIEndpoint), nullIfEmpty(job.Location), nullIfEmpty(job.IsRemote))
	return err
}

func JobLoaderLev(record map[string]string, companyid int) (models.JobLev, error) {

	createdAt := record["createdAt"]

	ms, err := strconv.ParseFloat(createdAt, 64)
	if err != nil {
		return models.JobLev{}, fmt.Errorf("bad createdAt %q: %w", createdAt, err)
	}
	time1 := time.UnixMilli(int64(ms)).UTC()

	job := models.JobLev{
		JobID:        record["job_id"],
		Title:        record["title"],
		CompanyID:    companyid,
		Company_name: record["companyName"],
		JobURL:       record["job_url"],
		JobType:      record["jobType"],
		Location:     record["location"],
		Country:      record["country"],
		CreatedAt:    time1,
		SalaryRange:  NullableJSON(record["salaryRange"]),
	}

	return job, nil
}

func toInt64(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64) // empty or bad -> 0
	return n
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func JobLoaderOrac(record map[string]string, companyID int64) (models.JobOrac, error) {

	if record["job_id"] == "" || record["title"] == "" || record["job_url"] == "" {
		return models.JobOrac{}, fmt.Errorf("missing job_id/title/job_url in %v", record)
	}

	job := models.JobOrac{
		JobID:             record["job_id"],
		Title:             record["title"],
		CompanyID:         companyID,
		Company_name:      record["company_name"],
		JobURL:            record["job_url"],
		ApiURL:            record["api_url"],
		PostedAt:          strPtr(record["posted_at"]),
		PostedEndDate:     strPtr(record["posted_end_date"]),
		StudyLevel:        record["study_level"],
		Business_unit_id:  toInt64(record["business_unit_id"]),
		Legal_employer_id: toInt64(record["legal_employer_id"]),
		JobType:           record["jobType"],
		JobFamily:         record["job_family"],
		JobFunction:       record["job_function"],
		WorkplaceType:     record["workplace_type"],
		PrimaryLocation:   record["primary_location"],
		Location:          strPtr(record["work_location"]),
		Country:           record["country"],
		Organization_id:   toInt64(record["organization_id"]),
	}

	return job, nil
}

func JobLoaderSmart(record map[string]string, companyID int64) (models.JobSmart, error) {
	if record["job_id"] == "" || record["title"] == "" || record["job_url"] == "" {
		return models.JobSmart{}, fmt.Errorf("missing job_id/title/job_url in %v", record)
	}

	job := models.JobSmart{
		JobID:           record["job_id"],
		Title:           record["title"],
		CompanyID:       companyID,
		RefNumber:       record["refNumber"],
		CompanyName:     record["companyName"],
		Location:        jsonOrNil(record["location"]),
		Industry:        record["industry"],
		DepartmentID:    strPtr(record["departmentId"]),
		JobURL:          record["job_url"],
		ApiEndpoint:     record["api_endpoint"],
		Function:        record["function"],
		ReleasedDate:    strPtr(record["releasedDate"]),
		ExperienceLevel: record["experienceLevel"],
	}

	return job, nil
}

// jsonOrNil returns nil for empty or invalid JSON so the JSONB insert doesn't fail.
func jsonOrNil(s string) *string {
	if s == "" || !json.Valid([]byte(s)) {
		return nil
	}
	return &s
}

// func Green_DepartmentUpdate(db *sql.DB, value models.JobGreen, timestamp time.Time) error {
// 	_, err := db.Exec("UPDATE COMPANY_GREEN SET last_scanned_at = $1 WHERE company_id = $2", timestamp, value.CompanyID)
// 	if err != nil {
// 		fmt.Println("update last_scanned_at failed", err)
// 		return err
// 	}

// 	if value.DepartmentPath == nil {
// 		return nil
// 	}

// 	rawPath := *value.DepartmentPath

// 	var nodes []models.DeptNode
// 	if err := json.Unmarshal(rawPath, &nodes); err != nil {
// 		fmt.Println("bad department_path json:", err, "raw:", string(rawPath))
// 		return errors.New("bad json")
// 	}

// 	for _, node := range nodes {
// 		if err := upsertDepartment(db, node, nil, int64(value.CompanyID)); err != nil {
// 			fmt.Println(err)
// 		}
// 	}

// 	return nil
// }

func Green_DepartmentUpdate(records []map[string]string, filepath string) error {

	meta_data := strings.Split(strings.Split(strings.Split(filepath, "departmentGreen-")[1], ".csv")[0], "_")

	timestamp, err := parseTimestamp(meta_data[1])
	if err != nil {
		fmt.Println("Error handling the timestamp")
		return err
	}
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()
	for index, record := range records {

		companyID, err := strconv.Atoi(record["company_id"])
		if err != nil {
			fmt.Println("record at index department not saed", index, ErrorHandler(err, "you brought this on yourself"))
			continue
		}

		_, err = db.Exec("UPDATE COMPANY_GREEN SET last_scanned_at = $1 WHERE company_id = $2", timestamp, companyID)
		if err != nil {
			fmt.Println("update last_scanned_at failed", err)
			return err
		}

		rawPath := record["departments"]

		var nodes []models.DeptNode
		if err := json.Unmarshal([]byte(rawPath), &nodes); err != nil {
			fmt.Println("bad department_path json:", err, "raw:", rawPath)
			return errors.New("bad json")
		}

		for _, node := range nodes {
			if err := upsertDepartment(db, node, nil, int64(companyID)); err != nil {
				fmt.Println(err)
			}
		}

	}

	return nil
}

func Jobs_LifecycleLoader(records []map[string]string, tablename string, filepath string) {

	meta_data := strings.Split(strings.Split(strings.Split(filepath, "job_metadata-")[1], ".csv")[0], "_")

	timestamp, err := parseTimestamp(meta_data[1])

	if err != nil {
		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
	}

	for index, record := range records {

		value, err := Jobs_Lifecyclemodel(record, timestamp)

		if err != nil {
			fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
			continue
		}
		AddNewRow(value, "JOB_LIFECYCLE")

	}

}

func Jobs_LifecycleAshLoader(records []map[string]string, tablename string, filepath string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
	}
	defer db.Close()
	if strings.HasPrefix(filepath, "processedJobsAsh") {
		meta_data := strings.Split(strings.Split(strings.Split(filepath, "processedJobsAsh-")[1], ".csv")[0], "_")

		timestamp, err := parseTimestamp(meta_data[1])

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}

		for index, record := range records {

			value, err := Jobs_LifecycleAshmodel(record, timestamp)
			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			_, err = db.Exec(`
			INSERT INTO job_lifecycle_ash
				(job_id, job_state, first_seen_at, last_seen_listed_at, next_scan_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (job_id) DO UPDATE
			SET last_seen_listed_at = EXCLUDED.last_seen_listed_at`,
				value.JobId, value.Job_state, value.FirstSeenAt, value.LastSeenListedAt, value.NextScanAt)
			if err != nil {
				fmt.Println("upsert failed for job", value.JobId, err)
			}
			//AddNewRow(value, "JOB_LIFECYCLE_ASH")

		}
	} else if strings.HasPrefix(filepath, "AshJobsByCompany") {
		meta_data := strings.Split(strings.Split(strings.Split(filepath, "AshJobsByCompany-")[1], ".csv")[0], "_")

		timestamp, err := parseTimestamp(meta_data[1])

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		for index, record := range records {

			value, err := Jobs_LifecycleAshmodel(record, timestamp)
			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			//AddNewRow(value, "JOB_LIFECYCLE_ASH")
			_, err = db.Exec(`
			INSERT INTO job_lifecycle_ash
				(job_id, job_state, first_seen_at, last_seen_listed_at, next_scan_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (job_id) DO UPDATE
			SET last_seen_listed_at = EXCLUDED.last_seen_listed_at`,
				value.JobId, value.Job_state, value.FirstSeenAt, value.LastSeenListedAt, value.NextScanAt)
			if err != nil {
				fmt.Println("upsert failed for job", value.JobId, err)
			}

		}
	} else if strings.HasPrefix(filepath, "updatedJobsAsh") {
		meta_data := strings.Split(strings.Split(strings.Split(filepath, "updatedJobsAsh-")[1], ".csv")[0], "_")

		timestamp, err := parseTimestamp(meta_data[1])

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		for _, record := range records {
			db.Exec("UDPATE JOB_LIFECYCLE_ASH SET last_seen_listed_at = $1 where job_id = $2", timestamp, record["job_id"])
		}
	} else {
		fmt.Println("please implement")

		//meta_data := strings.Split(strings.Split(strings.Split(filepath, "redirectlinksInd-")[1], ".csv")[0], "_")
		// timestampStr, err := extractTimestampStr(filepath)
		// if err != nil {
		// 	fmt.Println("could not extract timestamp from filepath", ErrorHandler(err, "you brought this on yourself"))
		// 	return // or continue
		// }
		// timestamp, err := parseTimestamp(timestampStr)
		// if err != nil {
		// 	fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		// }
		// db, err := ConnectDb()
		// if err != nil {
		// 	fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
		// }
		// defer db.Close()

		// for index, record := range records {

		// 	if err != nil {
		// 		fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
		// 		continue
		// 	}
		// 	fmt.Println("this is job state", record["job_state"])
		// 	if strings.EqualFold(strings.TrimSpace(record["job_state"]), "true") {

		// 		_, err = db.Exec("UPDATE JOB_LIFECYCLE_DEED SET first_seen_closed_at = $1, job_state = $2 WHERE job_id = $3", timestamp, record["job_state"], record["job_id"])

		// 		if err != nil {
		// 			//http.Error(w, " error updating Student ", http.StatusInternalServerError)
		// 			fmt.Println("record at index ", index, " for expired job_lifecycle not saved", ErrorHandler(err, "Db query JobLifecycle update error"))
		// 		}

		// 	} else {

		// 		_, err = db.Exec("UPDATE JOB_LIFECYCLE_DEED SET last_seen_listed_at = $1 WHERE job_id = $2", timestamp, record["job_id"])

		// 		if err != nil {
		// 			//http.Error(w, " error updating Student ", http.StatusInternalServerError)
		// 			fmt.Println("record at index ", index, " for still live job_lifecycle not saved", ErrorHandler(err, "Db query JobLifecycle update error"))
		// 		}
		// 	}
		// }

	}

}
func Jobs_LifecycleGreenLoader(records []map[string]string, tablename string, filepath string) {

	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
	}
	defer db.Close()
	if strings.HasPrefix(filepath, "processedJobsGreen") {
		meta_data := strings.Split(strings.Split(strings.Split(filepath, "processedJobsGreen-")[1], ".csv")[0], "_")

		timestamp, err := parseTimestamp(meta_data[1])

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		//TODO HANDLE DUPALICATES TO UPDATE LAST SEEN AND ALSO JOBSTATE
		for index, record := range records {

			value, err := Jobs_LifecycleGreenmodel(record, timestamp)
			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			//AddNewRow(value, "JOB_LIFECYCLE_GREEN")
			_, err = db.Exec(`
			INSERT INTO job_lifecycle_green
				(job_id, job_state, first_seen_at, last_seen_listed_at, next_scan_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (job_id) DO UPDATE
			SET last_seen_listed_at = EXCLUDED.last_seen_listed_at`,
				value.JobId, true, value.FirstSeenAt, value.LastSeenListedAt, value.NextScanAt)
		}
	} else {
		fmt.Println("please implement")
	}
	// } else if strings.HasPrefix(filepath, "AshJobsByCompany") {
	// 	meta_data := strings.Split(strings.Split(strings.Split(filepath, "AshJobsByCompany-")[1], ".csv")[0], "_")

	// 	timestamp, err := parseTimestamp(meta_data[1])

	// 	if err != nil {
	// 		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
	// 	}
	// 	for index, record := range records {

	// 		value, err := Jobs_LifecycleAshmodel(record, timestamp)
	// 		if err != nil {
	// 			fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
	// 			continue
	// 		}
	// 		AddNewRow(value, "JOB_LIFECYCLE_ASH")

	// 	}

}

// TODO do a diff on deadlinks vs new jobs vs current jobs to derive last seen listed at
func Jobs_LifecycleLevLoader(records []map[string]string, tablename string, filepath string) error {

	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
		return ErrorHandler(err, "whoops")
	}
	defer db.Close()
	if strings.HasPrefix(filepath, "processedJobslever") {
		_, time, err := parseFilename(filepath)

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		timestamp, err := parseTimestamp(time)
		if err != nil {
			fmt.Println("bad timestamp parse")
			return err
		}
		//TODO HANDLE DUPALICATES TO UPDATE LAST SEEN AND ALSO JOBSTATE
		for index, record := range records {

			value, err := Jobs_LifecycleLevmodel(record, timestamp)
			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			//AddNewRow(value, "JOB_LIFECYCLE_LEV")
			_, err = db.Exec(`
	INSERT INTO job_lifecycle_lev
		(job_id, job_state, first_seen_at, last_seen_listed_at, next_scan_at)
	VALUES ($1, $2, $3, $4, $5)
	ON CONFLICT (job_id) DO UPDATE
	SET last_seen_listed_at = EXCLUDED.last_seen_listed_at`,
				value.JobId, value.Job_state, value.FirstSeenAt, value.LastSeenListedAt, value.NextScanAt)
			if err != nil {
				fmt.Println("upsert failed for job", value.JobId, err)
			}
		}
	} else {
		fmt.Println("please implement")
	}
	// } else if strings.HasPrefix(filepath, "AshJobsByCompany") {
	// 	meta_data := strings.Split(strings.Split(strings.Split(filepath, "AshJobsByCompany-")[1], ".csv")[0], "_")

	// 	timestamp, err := parseTimestamp(meta_data[1])

	// 	if err != nil {
	// 		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
	// 	}
	// 	for index, record := range records {

	// 		value, err := Jobs_LifecycleAshmodel(record, timestamp)
	// 		if err != nil {
	// 			fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
	// 			continue
	// 		}
	// 		AddNewRow(value, "JOB_LIFECYCLE_ASH")

	// 	}
	return nil

}

func Jobs_LifecycleWorkLoader(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
	}
	defer db.Close()
	if strings.HasPrefix(filepath, "processedJobs") || strings.HasPrefix(filepath, "output-processedJobs") {
		_, time, err := parseFilename(filepath)

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		timestamp, err := parseTimestamp(time)
		if err != nil {
			fmt.Println("bad timestamp parse")
			return err
		}
		//TODO HANDLE DUPALICATES TO UPDATE LAST SEEN AND ALSO JOBSTATE
		for index, record := range records {

			value, err := Jobs_LifecycleWorkmodel(record, timestamp)
			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			//AddNewRow(value, "JOB_LIFECYCLE_WORK")
			_, err = db.Exec(`
				INSERT INTO JOB_LIFECYCLE_WORK
					(job_id, job_state, first_seen_at, last_seen_listed_at, next_scan_at)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (job_id) DO UPDATE
				SET last_seen_listed_at = EXCLUDED.last_seen_listed_at`,
				value.JobId, value.Job_state, value.FirstSeenAt, value.LastSeenListedAt, value.NextScanAt)
			if err != nil {
				fmt.Println("upsert failed for job", value.JobId, err)
			}

		}
	} else {
		//DEADLINKS
		//fmt.Println("please implement")
		_, time, err := parseFilename(filepath)

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		timestamp, err := parseTimestamp(time)
		if err != nil {
			fmt.Println("bad timestamp parse")
			return err
		}
		for _, record := range records {

			_, err = db.Exec("UPDATE JOB_LIFECYCLE_WORK SET first_seen_closed_at = $1, job_state = $2 WHERE job_id = $3", timestamp, false, record["job_id"])
		}
	}
	// } else if strings.HasPrefix(filepath, "AshJobsByCompany") {
	// 	meta_data := strings.Split(strings.Split(strings.Split(filepath, "AshJobsByCompany-")[1], ".csv")[0], "_")

	// 	timestamp, err := parseTimestamp(meta_data[1])

	// 	if err != nil {
	// 		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
	// 	}
	// 	for index, record := range records {

	// 		value, err := Jobs_LifecycleAshmodel(record, timestamp)
	// 		if err != nil {
	// 			fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
	// 			continue
	// 		}
	// 		AddNewRow(value, "JOB_LIFECYCLE_ASH")

	// 	}
	return nil

}

func Jobs_LifecycleOracLoader(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
	}
	defer db.Close()

	if strings.HasPrefix(filepath, "processedJobsOracLifecycleGcp") {

		_, ts, err := parseFilename(filepath) // not "time": that shadows the time package
		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		timestamp, err := parseTimestamp(ts)
		if err != nil {
			fmt.Println("bad timestamp parse")
			return err
		}
		if len(records) == 0 {
			return nil
		}

		// One company per file: every row has the same company_id (3rd column, JOB_FIELDS order).
		// If records still includes the CSV header, use records[1][2] and loop over records[1:].
		companyID := records[0]["company_id"]

		// 1. jobs the DB thinks are still open for this company
		known := map[string]struct{}{}
		rows, err := db.Query(`
		SELECT j.job_id
		FROM JOBS_ORAC j
		JOIN JOB_LIFECYCLE_ORAC l ON l.job_id = j.job_id
		WHERE j.company_id = $1 AND l.job_state = true`, companyID)
		if err != nil {
			return ErrorHandler(err, "loading known jobs for company "+companyID)
		}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return err
			}
			known[id] = struct{}{}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}

		// 2. everything in the CSV is live: upsert it and tick it off
		for index, record := range records {
			value, err := Jobs_LifecycleOracmodel(record, timestamp)
			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			delete(known, value.JobId) // seen -> not dead

			_, err = db.Exec(`
			INSERT INTO JOB_LIFECYCLE_ORAC
				(job_id, job_state, first_seen_at, last_seen_listed_at, next_scan_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (job_id) DO UPDATE
			SET last_seen_listed_at = EXCLUDED.last_seen_listed_at`,
				// add ", job_state = true" above if a reappearing closed job should reopen
				value.JobId, value.Job_state, value.FirstSeenAt, value.LastSeenListedAt, value.NextScanAt)
			if err != nil {
				fmt.Println("upsert failed for job", value.JobId, err)
			}
		}

		// 3. open in the DB but no longer listed: closed
		dead := make([]string, 0, len(known))
		for id := range known {
			dead = append(dead, id)
		}
		fmt.Printf("company %s: %d listed, %d closed\n", companyID, len(records), len(dead))

		if len(dead) > 0 {
			_, err = db.Exec(`
			UPDATE JOB_LIFECYCLE_ORAC
			SET first_seen_closed_at = COALESCE(first_seen_closed_at, $1),
			    job_state = $2
			WHERE job_id = ANY($3)`,
				timestamp, false, pq.Array(dead)) // github.com/lib/pq; with pgx pass dead directly
			if err != nil {
				fmt.Println("marking closed failed for company", companyID, err)
			}
		}
	} else if strings.HasPrefix(filepath, "processedJobs") {
		_, time, err := parseFilename(filepath)

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		timestamp, err := parseTimestamp(time)
		if err != nil {
			fmt.Println("bad timestamp parse")
			return err
		}
		//TODO HANDLE DUPALICATES TO UPDATE LAST SEEN AND ALSO JOBSTATE
		for index, record := range records {

			value, err := Jobs_LifecycleOracmodel(record, timestamp)
			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			//AddNewRow(value, "JOB_LIFECYCLE_WORK")
			_, err = db.Exec(`
				INSERT INTO JOB_LIFECYCLE_ORAC
					(job_id, job_state, first_seen_at, last_seen_listed_at, next_scan_at)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (job_id) DO UPDATE
				SET last_seen_listed_at = EXCLUDED.last_seen_listed_at`,
				value.JobId, value.Job_state, value.FirstSeenAt, value.LastSeenListedAt, value.NextScanAt)
			if err != nil {
				fmt.Println("upsert failed for job", value.JobId, err)
			}

		}
	} else {
		//DEADLINKS
		fmt.Println("please implement")
		_, time, err := parseFilename(filepath)

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		timestamp, err := parseTimestamp(time)
		if err != nil {
			fmt.Println("bad timestamp parse")
			return err
		}
		for _, record := range records {

			_, err = db.Exec("UPDATE JOB_LIFECYCLE_ORAC SET first_seen_closed_at = $1, job_state = $2 WHERE job_id = $3", timestamp, false, record["job_id"])
		}
	}
	// } else if strings.HasPrefix(filepath, "AshJobsByCompany") {
	// 	meta_data := strings.Split(strings.Split(strings.Split(filepath, "AshJobsByCompany-")[1], ".csv")[0], "_")

	// 	timestamp, err := parseTimestamp(meta_data[1])

	// 	if err != nil {
	// 		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
	// 	}
	// 	for index, record := range records {

	// 		value, err := Jobs_LifecycleAshmodel(record, timestamp)
	// 		if err != nil {
	// 			fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
	// 			continue
	// 		}
	// 		AddNewRow(value, "JOB_LIFECYCLE_ASH")

	// 	}
	return nil

}

func Jobs_LifecycleSmartLoader(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
	}
	defer db.Close()
	if strings.HasPrefix(filepath, "processedJobs") {
		_, time, err := parseFilename(filepath)

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		timestamp, err := parseTimestamp(time)
		if err != nil {
			fmt.Println("bad timestamp parse")
			return err
		}
		//TODO HANDLE DUPALICATES TO UPDATE LAST SEEN AND ALSO JOBSTATE
		for index, record := range records {

			value, err := Jobs_LifecycleSmartmodel(record, timestamp)
			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			//AddNewRow(value, "JOB_LIFECYCLE_WORK")
			_, err = db.Exec(`
				INSERT INTO JOB_LIFECYCLE_SMART
					(job_id, job_state, first_seen_at, last_seen_listed_at, next_scan_at)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (job_id) DO UPDATE
				SET last_seen_listed_at = EXCLUDED.last_seen_listed_at`,
				value.JobId, value.Job_state, value.FirstSeenAt, value.LastSeenListedAt, value.NextScanAt)
			if err != nil {
				fmt.Println("upsert failed for job", value.JobId, err)
			}

		}
	} else {
		//DEADLINKS

		_, time, err := parseFilename(filepath)

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		timestamp, err := parseTimestamp(time)
		if err != nil {
			fmt.Println("bad timestamp parse")
			return err
		}
		for _, record := range records {

			_, err = db.Exec("UPDATE JOB_LIFECYCLE_SMART SET first_seen_closed_at = $1, job_state = $2 WHERE job_id = $3", timestamp, false, record["job_id"])
		}
	}
	// } else if strings.HasPrefix(filepath, "AshJobsByCompany") {
	// 	meta_data := strings.Split(strings.Split(strings.Split(filepath, "AshJobsByCompany-")[1], ".csv")[0], "_")

	// 	timestamp, err := parseTimestamp(meta_data[1])

	// 	if err != nil {
	// 		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
	// 	}
	// 	for index, record := range records {

	// 		value, err := Jobs_LifecycleAshmodel(record, timestamp)
	// 		if err != nil {
	// 			fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
	// 			continue
	// 		}
	// 		AddNewRow(value, "JOB_LIFECYCLE_ASH")

	// 	}
	return nil

}

func Jobs_LifecycleBambiLoader(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn gone wrong")
	}

	defer db.Close()

	_, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	if strings.HasPrefix(filepath, "processedJobs") {
		//TODO HANDLE DUPALICATES TO UPDATE LAST SEEN AND ALSO JOBSTATE
		for index, record := range records {

			value, err := Jobs_LifecycleBambimodel(record, timestamp)
			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			_, err = db.Exec(`
				INSERT INTO JOB_LIFECYCLE_BAMBI
					(job_id, job_state, first_seen_at, last_seen_listed_at, next_scan_at)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (job_id) DO UPDATE
				SET last_seen_listed_at = EXCLUDED.last_seen_listed_at`,
				value.JobId, value.Job_state, value.FirstSeenAt, value.LastSeenListedAt, value.NextScanAt)
			if err != nil {
				fmt.Println("upsert failed for job", value.JobId, err)
			}

		}
	} else if strings.HasPrefix(filepath, "deadlinks") {
		//DEADLINKS
		for index, record := range records {

			_, err = db.Exec("UPDATE JOB_LIFECYCLE_BAMBI SET first_seen_closed_at = $1, job_state = $2 WHERE job_id = $3", timestamp, false, record["job_id"])
			if err != nil {
				fmt.Println("deadlink update failed at index", index, record["job_id"], err)
			}
		}
	} else if strings.HasPrefix(filepath, "output") {
		//OUTPUT - nothing to do for lifecycle yet
		fmt.Println("output file, skipping lifecycle:", filepath)
	}

	return nil

}

func Jobs_LifecycleWorkabLoader(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn gone wrong")
	}
	defer db.Close()

	_, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	if strings.HasPrefix(filepath, "processedJobs") {
		//TODO HANDLE DUPALICATES TO UPDATE LAST SEEN AND ALSO JOBSTATE
		for index, record := range records {

			value, err := Jobs_LifecycleWorkabmodel(record, timestamp)
			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			_, err = db.Exec(`
				INSERT INTO JOB_LIFECYCLE_WORKAB
					(job_id, job_state, first_seen_at, last_seen_listed_at, next_scan_at)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (job_id) DO UPDATE
				SET last_seen_listed_at = EXCLUDED.last_seen_listed_at`,
				value.JobId, value.Job_state, value.FirstSeenAt, value.LastSeenListedAt, value.NextScanAt)
			if err != nil {
				fmt.Println("upsert failed for job", value.JobId, err)
			}

		}
	} else if strings.HasPrefix(filepath, "deadlinks") {
		//DEADLINKS
		for index, record := range records {

			_, err = db.Exec("UPDATE JOB_LIFECYCLE_WORKAB SET first_seen_closed_at = $1, job_state = $2 WHERE job_id = $3", timestamp, false, record["job_id"])
			if err != nil {
				fmt.Println("deadlink update failed at index", index, record["job_id"], err)
			}
		}
	} else if strings.HasPrefix(filepath, "output") {
		//OUTPUT - nothing to do for lifecycle yet
		fmt.Println("output file, skipping lifecycle:", filepath)
	}

	return nil

}
func Jobs_LifecycleDeedLoader(records []map[string]string, tablename string, filepath string) {

	if strings.HasPrefix(filepath, "processedJobsInd") {
		meta_data := strings.Split(strings.Split(strings.Split(filepath, "processedJobsInd-")[1], ".csv")[0], "_")

		timestamp, err := parseTimestamp(meta_data[1])

		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}

		for index, record := range records {

			value, err := Jobs_LifecycleDeedmodel(record, timestamp)

			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			AddNewRow(value, "JOB_LIFECYCLE_DEED")

		}
	} else {
		//meta_data := strings.Split(strings.Split(strings.Split(filepath, "redirectlinksInd-")[1], ".csv")[0], "_")
		timestampStr, err := extractTimestampStr(filepath)
		if err != nil {
			fmt.Println("could not extract timestamp from filepath", ErrorHandler(err, "you brought this on yourself"))
			return // or continue
		}
		timestamp, err := parseTimestamp(timestampStr)
		if err != nil {
			fmt.Println("workflowid extraction or timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		db, err := ConnectDb()
		if err != nil {
			fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
		}
		defer db.Close()

		for index, record := range records {

			if err != nil {
				fmt.Println("record at index of job metadata for lifecycle: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			// fmt.Println("this is job state", record["job_state"])
			if strings.EqualFold(strings.TrimSpace(record["job_state"]), "true") {
				jobState := "True"
				_, err = db.Exec("UPDATE JOB_LIFECYCLE_DEED SET first_seen_closed_at = $1, job_state = $2 WHERE job_id = $3", timestamp, jobState, record["job_id"])

				if err != nil {
					//http.Error(w, " error updating Student ", http.StatusInternalServerError)
					fmt.Println("record at index ", index, " for expired job_lifecycle not saved", ErrorHandler(err, "Db query JobLifecycle update error"))
				}

			} else {

				_, err = db.Exec("UPDATE JOB_LIFECYCLE_DEED SET last_seen_listed_at = $1 WHERE job_id = $2", timestamp, record["job_id"])

				if err != nil {
					//http.Error(w, " error updating Student ", http.StatusInternalServerError)
					fmt.Println("record at index ", index, " for still live job_lifecycle not saved", ErrorHandler(err, "Db query JobLifecycle update error"))
				}
			}
		}

	}

}

func Jobs_Lifecyclemodel(record map[string]string, timestamp time.Time) (models.JobLifeCycle, error) {

	job_id, err := strconv.Atoi(record["job_id"])

	if err != nil {
		fmt.Println("timestamp extraction wrong", ErrorHandler(err, "you brought this on yourself"))
		return models.JobLifeCycle{}, ErrorHandler(err, "whoops")
	}
	nextScan := timestamp.AddDate(0, 0, 7)
	Job_lifeCycle := models.JobLifeCycle{
		JobId:            job_id,
		JobState:         record["job_state"],
		FirstSeenAt:      timestamp,
		LastSeenListedAt: timestamp,
		NextScanAt:       &nextScan,
		SuspendedCount:   0,
	}

	return Job_lifeCycle, nil

}

func Jobs_LifecycleDeedmodel(record map[string]string, timestamp time.Time) (models.JobLifeCycleDeed, error) {

	nextScan := timestamp.AddDate(0, 0, 7)
	Job_lifeCycle := models.JobLifeCycleDeed{
		JobId:            record["job_id"],
		JobState:         record["job_state"],
		FirstSeenAt:      timestamp,
		LastSeenListedAt: timestamp,
		NextScanAt:       &nextScan,
	}

	return Job_lifeCycle, nil

}
func parseBoolOrDefault(s string, def bool) bool {
	if s == "" {
		return def
	}
	v, err := strconv.ParseBool(s)
	if err != nil {
		return def // or handle/log the error, your call
	}
	return v
}
func Jobs_LifecycleAshmodel(record map[string]string, timestamp time.Time) (models.JobLifeCycleAsh, error) {

	nextScan := timestamp.AddDate(0, 0, 7)
	Job_lifeCycle := models.JobLifeCycleAsh{
		JobId:            record["job_id"],
		Job_state:        parseBoolOrDefault(record["isListed"], true),
		FirstSeenAt:      timestamp,
		LastSeenListedAt: timestamp,
		NextScanAt:       &nextScan,
	}

	return Job_lifeCycle, nil

}

func Jobs_LifecycleGreenmodel(record map[string]string, timestamp time.Time) (models.JobLifeCycleGreen, error) {

	nextScan := timestamp.AddDate(0, 0, 7)
	job_id, err := strconv.Atoi(record["job_id"])
	if err != nil {
		fmt.Println("something wrong", ErrorHandler(err, "you brought this on yourself"))
		return models.JobLifeCycleGreen{}, ErrorHandler(err, "whoops")
	}

	//TODO  jobstate is default true will have to update on consequrn riuns
	Job_lifeCycle := models.JobLifeCycleGreen{
		JobId:            job_id,
		FirstSeenAt:      timestamp,
		LastSeenListedAt: timestamp,
		NextScanAt:       &nextScan,
	}

	return Job_lifeCycle, nil

}
func Jobs_LifecycleWorkmodel(record map[string]string, timestamp time.Time) (models.JobLifeCycleWork, error) {

	nextScan := timestamp.AddDate(0, 0, 7)
	Job_lifeCycle := models.JobLifeCycleWork{
		JobId:            record["job_id"],
		Job_state:        parseBoolOrDefault("", true),
		FirstSeenAt:      timestamp,
		LastSeenListedAt: timestamp,
		NextScanAt:       &nextScan,
	}

	return Job_lifeCycle, nil

}

func Jobs_LifecycleOracmodel(record map[string]string, timestamp time.Time) (models.JobLifeCycleWork, error) {

	nextScan := timestamp.AddDate(0, 0, 7)
	Job_lifeCycle := models.JobLifeCycleWork{
		JobId:            record["job_id"],
		Job_state:        parseBoolOrDefault("", true),
		FirstSeenAt:      timestamp,
		LastSeenListedAt: timestamp,
		NextScanAt:       &nextScan,
	}

	return Job_lifeCycle, nil

}

func Jobs_LifecycleSmartmodel(record map[string]string, timestamp time.Time) (models.JobLifeCycleWork, error) {

	nextScan := timestamp.AddDate(0, 0, 7)
	Job_lifeCycle := models.JobLifeCycleWork{
		JobId:            record["job_id"],
		Job_state:        parseBoolOrDefault("", true),
		FirstSeenAt:      timestamp,
		LastSeenListedAt: timestamp,
		NextScanAt:       &nextScan,
	}

	return Job_lifeCycle, nil

}

func Jobs_LifecycleBambimodel(record map[string]string, timestamp time.Time) (models.JobLifeCycleBambi, error) {

	if record["job_id"] == "" {
		return models.JobLifeCycleBambi{}, fmt.Errorf("missing job_id in %v", record)
	}

	nextScan := timestamp.AddDate(0, 0, 7)
	Job_lifeCycle := models.JobLifeCycleBambi{
		JobId:            record["job_id"],
		Job_state:        parseBoolOrDefault("", true),
		FirstSeenAt:      timestamp,
		LastSeenListedAt: timestamp,
		NextScanAt:       &nextScan,
	}

	return Job_lifeCycle, nil

}

func Jobs_LifecycleWorkabmodel(record map[string]string, timestamp time.Time) (models.JobLifeCycleWorkab, error) {

	if record["job_id"] == "" {
		return models.JobLifeCycleWorkab{}, fmt.Errorf("missing job_id in %v", record)
	}

	nextScan := timestamp.AddDate(0, 0, 7)
	Job_lifeCycle := models.JobLifeCycleWorkab{
		JobId:            record["job_id"],
		Job_state:        parseBoolOrDefault("", true),
		FirstSeenAt:      timestamp,
		LastSeenListedAt: timestamp,
		NextScanAt:       &nextScan,
	}

	return Job_lifeCycle, nil

}

func Jobs_LifecycleLevmodel(record map[string]string, timestamp time.Time) (models.JobLifeCycleLev, error) {

	nextScan := timestamp.AddDate(0, 0, 7)
	Job_lifeCycle := models.JobLifeCycleLev{
		JobId:            record["job_id"],
		Job_state:        parseBoolOrDefault("", true),
		FirstSeenAt:      timestamp,
		LastSeenListedAt: timestamp,
		NextScanAt:       &nextScan,
	}

	return Job_lifeCycle, nil

}

func Jobs_LifeCycleLiveRolesUpdater(records []map[string]string, filepath string) error {
	// following this format live-roles-38418f82-1d77-4760-8ce4-e40d43917d75_2026-04-29-19-23-53+00-00.csv
	//meta_data := strings.Split(strings.Split(strings.Split(filepath, "job_metadata-")[1], ".csv")[0], "_")
	meta_data := strings.Split(strings.Split(filepath, ".csv")[0], "_")
	timestamp, err := parseTimestamp(meta_data[1])

	if err != nil {
		return ErrorHandler(err, "failed to parse timestamp")
	}

	file_strings := strings.SplitN(meta_data[0], "-", 3)

	file_type := file_strings[0]
	uuid := file_strings[2]
	//TODO store uuid's in db sep table as done work
	fmt.Println("Executing this file now", uuid)
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
		return ErrorHandler(err, "whoops")
	}
	defer db.Close()
	// we want to scan live roles to capture the last time they were seen being live.
	if file_type == "live" {

		for index, record := range records {

			job_id, err := strconv.Atoi(record["job_id"])

			if err != nil {
				fmt.Println("something wrong", ErrorHandler(err, "you brought this on yourself"))
				return ErrorHandler(err, "whoops")
			}

			_, err = db.Exec("UPDATE JOB_LIFECYCLE SET last_seen_listed_at = $1 WHERE job_id = $2", timestamp, job_id)

			if err != nil {
				//http.Error(w, " error updating Student ", http.StatusInternalServerError)
				fmt.Println("record at index ", index, " for live roles as not been saved", ErrorHandler(err, "Db query JobLifecycle update error"))
			}
		}
	} else {
		for index, record := range records {
			job_id, err := strconv.Atoi(record["job_id"])

			job_state := record["job_state"]

			if err != nil {
				fmt.Println("record extraction wrong", ErrorHandler(err, "you brought this on yourself"))
				return ErrorHandler(err, "whoops")
			}

			var suspended_count int
			err = db.QueryRow("SELECT suspended_count FROM JOB_LIFECYCLE WHERE job_id = $1", job_id).Scan(&suspended_count)

			if err != nil {
				if err == sql.ErrNoRows {
					fmt.Println("fetching record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
					continue
				}
			}

			if job_state == "CLOSED" {

				_, err = db.Exec("UPDATE JOB_LIFECYCLE SET first_seen_closed_at = $1 , job_state = $2 WHERE job_id = $3", timestamp, job_state, job_id)

				if err != nil {
					//http.Error(w, " error updating Student ", http.StatusInternalServerError)
					fmt.Println("record at index ", index, " for live roles as not been saved", ErrorHandler(err, "Db query JobLifecycle update error"))
				}

			}

			if job_state == "SUSPENDED" {
				suspended_count += 1
				_, err = db.Exec("UPDATE JOB_LIFECYCLE SET last_seen_listed_at = $1 , suspended_count = $2 ,job_state = $3  WHERE job_id = $4", timestamp, suspended_count, job_state, job_id)

				if err != nil {
					//http.Error(w, " error updating Student ", http.StatusInternalServerError)
					fmt.Println("record at index ", index, " for live roles as not been saved", ErrorHandler(err, "Db query JobLifecycle update error"))
				}
			}
		}

	}

	return nil
}

func Jobs_LifeCycleSuspendedRolesUpdater(records []map[string]string, filepath string) error {

	//meta_data := strings.Split(strings.Split(strings.Split(filepath, "job_metadata-")[1], ".csv")[0], "_")
	meta_data := strings.Split(strings.Split(filepath, ".csv")[0], "_")
	timestamp, err := parseTimestamp(meta_data[1])

	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn gone wrong", ErrorHandler(err, "you brought this on yourself"))
		return ErrorHandler(err, "whoops")
	}
	defer db.Close()

	for index, record := range records {
		job_id, err := strconv.Atoi(record["job_id"])

		job_state := record["job_state"]

		if err != nil {
			fmt.Println("record extraction wrong", ErrorHandler(err, "you brought this on yourself"))
			return ErrorHandler(err, "whoops")
		}

		var suspended_count int
		err = db.QueryRow("SELECT suspended_count FROM JOB_LIFECYCLE WHERE job_id = $1", job_id).Scan(suspended_count)

		if err != nil {
			if err == sql.ErrNoRows {
				fmt.Println("fetching record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
		}

		if job_state == "CLOSED" {

			_, err = db.Exec("UPDATE JOB_LIFECYCLE SET first_seen_closed_at = $1 , job_state = $2 WHERE job_id = $3", timestamp, job_state, job_id)

			if err != nil {
				//http.Error(w, " error updating Student ", http.StatusInternalServerError)
				fmt.Println("record at index ", index, " for live roles as not been saved", ErrorHandler(err, "Db query JobLifecycle update error"))
			}

		}

		if job_state == "LISTED" {
			_, err = db.Exec("UPDATE JOB_LIFECYCLE SET last_seen_listed_at = $1 ,job_state = $2  WHERE job_id = $3", timestamp, job_state, job_id)
			if err != nil {
				//http.Error(w, " error updating Student ", http.StatusInternalServerError)
				fmt.Println("record at index ", index, " for live roles as not been saved", ErrorHandler(err, "Db query JobLifecycle update error"))
			}
		}

	}

	return nil
}

func urlHelper(url string) string {

	parts := strings.Split(url, `/`)

	job_id := parts[len(parts)-1]
	return job_id
}

func getSearchTermIdHelper(searchTerm string, tablename string) (int, error) {
	db, err := ConnectDb()
	if err != nil {
		return -1, ErrorHandler(err, "db conn error")
	}
	defer db.Close()
	var searchtermtable string
	if tablename != "JOBS" {
		searchtermtable = "SEARCH_TERM_DEED"
	} else {
		searchtermtable = "SEARCH_TERM"
	}
	query := fmt.Sprintf("SELECT search_term_id FROM %s WHERE term = $1", searchtermtable)
	row := db.QueryRow(query, searchTerm)
	// row := db.QueryRow(`
	//     SELECT search_term_id FROM SEARCH_TERM
	//     WHERE term = $1
	// `, searchTerm)
	var search_term_id int
	if err := row.Scan(&search_term_id); err != nil {
		return -1, ErrorHandler(err, "row scan error")
	}
	return search_term_id, nil
}

func UpdateSearchWorkflowCounts(workflowid string, totalJobs int, netNew int, tablename string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()
	switch tablename {
	case "JOBS":
		_, err = db.Exec(`UPDATE SEARCH_WORKFLOW SET total_jobs_found = $1, net_new_jobs = $2 WHERE workflow_id = $3`, totalJobs, netNew, workflowid)
	case "JOBS_ASH":
		_, err = db.Exec(`UPDATE SEARCH_WORKFLOW_ASH SET total_jobs_found = $1, net_new_jobs = $2 WHERE workflow_id = $3`, totalJobs, netNew, workflowid)
	case "JOBS_GREEN":
		_, err = db.Exec(`UPDATE SEARCH_WORKFLOW_GREEN SET total_jobs_found = $1, net_new_jobs = $2 WHERE workflow_id = $3`, totalJobs, netNew, workflowid)
	case "JOBS_WORK":
		_, err = db.Exec(`UPDATE SEARCH_WORKFLOW_WORK SET total_jobs_found = $1, net_new_jobs = $2 WHERE workflow_id = $3`, totalJobs, netNew, workflowid)
	case "JOBS_LEV":
		_, err = db.Exec(`UPDATE SEARCH_WORKFLOW_LEV SET total_jobs_found = $1, net_new_jobs = $2 WHERE workflow_id = $3`, totalJobs, netNew, workflowid)
	case "JOBS_ORAC":
		_, err = db.Exec(`UPDATE SEARCH_WORKFLOW_ORAC SET total_jobs_found = $1, net_new_jobs = $2 WHERE workflow_id = $3`, totalJobs, netNew, workflowid)
	case "JOBS_SMART":
		_, err = db.Exec(`UPDATE SEARCH_WORKFLOW_SMART SET total_jobs_found = $1, net_new_jobs = $2 WHERE workflow_id = $3`, totalJobs, netNew, workflowid)
	case "JOBS_BAMBI":
		_, err = db.Exec(`UPDATE SEARCH_WORKFLOW_BAMBI SET total_jobs_found = $1, net_new_jobs = $2 WHERE workflow_id = $3`, totalJobs, netNew, workflowid)
	case "JOBS_WORKAB":
		_, err = db.Exec(`UPDATE SEARCH_WORKFLOW_WORKAB SET total_jobs_found = $1, net_new_jobs = $2 WHERE workflow_id = $3`, totalJobs, netNew, workflowid)
	default:
		_, err = db.Exec(`UPDATE SEARCH_WORKFLOW_DEED SET total_jobs_found = $1, net_new_jobs = $2 WHERE workflow_id = $3`, totalJobs, netNew, workflowid)
	}

	if err != nil {
		return ErrorHandler(err, "update search workflow counts error")
	}

	return nil
}

func RecountSearchWorkflow(db *sql.DB, workflowTable, linkTable, workflowID string) error {
	query := fmt.Sprintf(`
		UPDATE %s w
		SET total_jobs_found = s.total,
		    net_new_jobs     = s.new
		FROM (
			SELECT COUNT(*)                           AS total,
			       COUNT(*) FILTER (WHERE is_new_job) AS new
			FROM %s
			WHERE workflow_id = $1
		) s
		WHERE w.workflow_id = $1`, workflowTable, linkTable)

	_, err := db.Exec(query, workflowID)
	return err
}

func Team_loader_ash(records []map[string]string, filepath string) error {

	meta_data := strings.Split(strings.Split(strings.Split(filepath, "departmentsAsh-")[1], ".csv")[0], "_")

	timestamp, err := parseTimestamp(meta_data[1])
	if err != nil {
		fmt.Println("Error handling the timestamp")
		return err
	}

	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	for index, record := range records {

		companyID, ok := record["organizationId"]
		if !ok || companyID == "" {
			fmt.Println("record at index missing organizationId, skipping", index)
			continue
		}

		_, err = db.Exec("UPDATE COMPANY_ASH SET last_scanned_at = $1 WHERE company_id = $2", timestamp, companyID)
		if err != nil {
			fmt.Println("update last_scanned_at failed", index, err)
			return err
		}

		rawPath := record["departments"]

		var nodes []models.DeptNodeAsh
		if err := json.Unmarshal([]byte(rawPath), &nodes); err != nil {
			fmt.Println("bad departments json:", err, "raw:", rawPath)
			return errors.New("bad json")
		}

		byID := make(map[string]models.DeptNodeAsh, len(nodes))
		childrenOf := make(map[string][]string)
		var rootIDs []string

		for _, n := range nodes {
			byID[n.ID] = n
			if n.ParentTeamId == nil {
				rootIDs = append(rootIDs, n.ID)
			} else {
				childrenOf[*n.ParentTeamId] = append(childrenOf[*n.ParentTeamId], n.ID)
			}
		}

		//TODO backfill job to compare departementid to teamid .
		for _, rootID := range rootIDs {
			if err := walkTeamsAsh(db, rootID, byID, childrenOf, companyID); err != nil {
				fmt.Println(err)
			}
		}
	}

	return nil
}
func Company_WorkLoader(record map[string]string) (models.COMPANY_WORK, error) {
	for k, v := range record {
		fmt.Printf("key=%q value=%q\n", k, v)
	}

	company_work := models.COMPANY_WORK{
		Slug:             record["companyName"],
		WdayInstance:     record["wd_instance"],
		CompanyName:      record["companyName"],
		JobPostingSiteId: record["jobPostingSiteId"],
		PublicUrl:        record["public_url"],
	}
	return company_work, nil
}

func Company_OracLoader(record map[string]string) (models.COMPANY_ORAC, error) {
	for k, v := range record {
		fmt.Printf("key=%q value=%q\n", k, v)
	}

	company_work := models.COMPANY_ORAC{
		Orac_instance:     record["orac_instance"],
		CompanyName:       record["company_name"],
		Company_apply_url: record["company_apply_url"],
		SiteNumber:        record["site_number"],
	}
	return company_work, nil
}

func Company_SmartLoader(record map[string]string) (models.COMPANY_SMART, error) {
	name := record["companyName"]
	if name == "" {
		return models.COMPANY_SMART{}, fmt.Errorf("missing companyName in %v", record)
	}

	return models.COMPANY_SMART{
		CompanyName:       name,
		Company_apply_url: "https://jobs.smartrecruiters.com/" + name,
	}, nil
}

func Company_BambiLoader(record map[string]string) (models.COMPANY_BAMBI, error) {
	name := record["company_name"]
	endpoint := record["api_endpoint"]
	if name == "" || endpoint == "" {
		return models.COMPANY_BAMBI{}, fmt.Errorf("missing company_name or api_endpoint in %v", record)
	}

	id, err := strconv.Atoi(record["company_id"])
	if err != nil {
		return models.COMPANY_BAMBI{}, fmt.Errorf("invalid company_id in %v: %w", record, err)
	}

	return models.COMPANY_BAMBI{
		CompanyId:   id,
		CompanyName: name,
		ApiEndpoint: endpoint,
	}, nil
}
func Company_WorkabLoader(record map[string]string) (models.COMPANY_Workab, error) {

	return models.COMPANY_Workab{
		CompanyId:         record["company_id"],
		CompanyName:       record["company_name"],
		CompanyUrl:        record["company_url"],
		JobBoardPublicUrl: record["job_board_public_url"],
	}, nil
}

// func Company_LevLoader(record map[string]string) (models.COMPANY_LEV, error) {
// 	for k, v := range record {
// 		fmt.Printf("key=%q value=%q\n", k, v)
// 	}

// 	company_lev := models.COMPANY_LEV{
// 		CompanyName:      record["companyName"],
// 		Company_ApplyUrl: record["apiendpoint"],
// 	}
// 	return company_lev, nil
// }

// TODO REFACTOR INSERTS TO REDUCE ROUNDTRIPS i.e instead of insert every time contrstruct the query then send once.
func Company_Work(records []map[string]string, tablename string) {
	db, err := ConnectDb()

	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		fmt.Println(record)
		fmt.Println(" ")
		value, _ := Company_WorkLoader(record)

		_, err = db.Exec("INSERT INTO company_work (slug, wd_instance, company_name, job_posting_site_id,job_board_public_url) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (slug, wd_instance) DO UPDATE SET company_name = EXCLUDED.company_name;",
			value.Slug, value.WdayInstance, value.CompanyName, value.JobPostingSiteId, value.PublicUrl)

		if err != nil {
			fmt.Println("failed to insert for job_id", value.Slug, ErrorHandler(err, "redirect update failed"))
			continue
		}
	}
}

func Company_Orac(records []map[string]string, tablename string) {
	db, err := ConnectDb()

	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		fmt.Println(record)
		fmt.Println(" ")
		value, _ := Company_OracLoader(record)

		_, err = db.Exec("INSERT INTO company_orac (orac_instance, company_name, company_apply_url, site_number) VALUES ($1, $2, $3, $4) ON CONFLICT (orac_instance, site_number) DO UPDATE SET company_name = EXCLUDED.company_name;",
			value.Orac_instance, value.CompanyName, value.Company_apply_url, value.SiteNumber)

		if err != nil {
			fmt.Println("failed to insert for job_id", value.Orac_instance, ErrorHandler(err, "redirect update failed"))
			continue
		}
	}
}

// TODO make extraction do one COMPANY file THEN JOB PROCESS .
func Company_Smart(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error:", err)
		return
	}
	defer db.Close()

	for i, record := range records {
		value, err := Company_SmartLoader(record)
		if err != nil {
			fmt.Println(i, err)
			continue
		}

		_, err = db.Exec(`
			INSERT INTO company_smart (company_name, company_apply_url)
			VALUES ($1, $2)
			ON CONFLICT (company_name) DO UPDATE SET company_apply_url = EXCLUDED.company_apply_url;`,
			value.CompanyName, value.Company_apply_url)
		if err != nil {
			fmt.Println("failed to insert company", value.CompanyName, ErrorHandler(err, "company insert failed"))
		}
	}
}
func Company_Workab(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error:", err)
		return
	}
	defer db.Close()

	for i, record := range records {
		value, err := Company_WorkabLoader(record)
		if err != nil {
			fmt.Println(i, err)
			continue // skip bad rows until we find a good one
		}

		query := fmt.Sprintf(`
			INSERT INTO %s (company_id, company_name, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT DO NOTHING;`, tablename)

		res, err := db.Exec(query, value.CompanyId, value.CompanyName, value.CompanyUrl, value.JobBoardPublicUrl)
		if err != nil {
			fmt.Println("failed to insert company", value.CompanyName, ErrorHandler(err, "company insert failed"))
			return
		}

		if n, _ := res.RowsAffected(); n == 0 {
			fmt.Println("company already exists:", value.CompanyName)
		}
		return // done after the first valid record, inserted or already there
	}
}
func Company_Bambi(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error:", err)
		return
	}
	defer db.Close()

	for i, record := range records {
		value, err := Company_BambiLoader(record)
		if err != nil {
			fmt.Println(i, err)
			continue // skip bad rows until we find a good one
		}

		query := fmt.Sprintf(`
			INSERT INTO %s (company_id, company_name, job_board_public_url)
			VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING;`, tablename)

		res, err := db.Exec(query, value.CompanyId, value.CompanyName, value.ApiEndpoint)
		if err != nil {
			fmt.Println("failed to insert company", value.CompanyName, ErrorHandler(err, "company insert failed"))
			return
		}

		if n, _ := res.RowsAffected(); n == 0 {
			fmt.Println("company already exists:", value.CompanyName)
		}
		return // done after the first valid record, inserted or already there
	}
}
func Company_Lev(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		name := strings.TrimSpace(record["companyName"])
		applyUrl := record["apiendpoint"]
		if name == "" {
			continue
		}

		var companyId int
		err := db.QueryRow(`
			INSERT INTO company_lev (company_name, company_apply_url)
			VALUES ($1, $2)
			ON CONFLICT (company_name)
			DO UPDATE SET company_name = EXCLUDED.company_name
			RETURNING company_id;`,
			name, applyUrl).Scan(&companyId)

		if err != nil {
			fmt.Println("failed to upsert company", name, ErrorHandler(err, "company upsert failed"))
			continue
		}
		fmt.Println(name, "->", companyId)
	}
}

var uuidRegex = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

var icimUidPrefix = regexp.MustCompile(`^[0-9a-fA-F]{12}_`)

func parseFilename(filepath string) (uuid, timestamp string, err error) {
	loc := uuidRegex.FindStringIndex(filepath)
	if loc == nil {
		return "", "", fmt.Errorf("no UUID found in filename: %s", filepath)
	}

	uuid = filepath[loc[0]:loc[1]]

	// Everything after the UUID: "_sometimestamp.csv"
	rest := filepath[loc[1]:]
	rest = strings.TrimPrefix(rest, "_")
	rest = strings.TrimSuffix(rest, ".csv")
	timestamp = rest

	return uuid, timestamp, nil
}
func parseFilenameIcim(filepath string) (uuid, timestamp string, err error) {
	uuid, timestamp, err = parseFilename(filepath)
	if err != nil {
		return "", "", err
	}
	if m := icimUidPrefix.FindStringIndex(timestamp); m != nil {
		timestamp = timestamp[m[1]:]
	}
	return uuid, timestamp, nil
}
func GetCompanyWorkID(db *sql.DB, slug, wdInstance string) (int, error) {
	var companyID int
	err := db.QueryRow(
		"SELECT company_id FROM company_work WHERE slug = $1 AND wd_instance = $2",
		slug, wdInstance,
	).Scan(&companyID)

	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("no company found for slug=%q wd_instance=%q", slug, wdInstance)
		}
		return 0, fmt.Errorf("failed to query company_id: %w", err)
	}

	return companyID, nil
}

func GetCompanyLevID(db *sql.DB, company_name string) (int, error) {
	var companyID int
	err := db.QueryRow(
		"SELECT company_id FROM company_lev WHERE company_name = $1 ",
		company_name,
	).Scan(&companyID)

	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("no company found for slug=%q wd_instance=%q", company_name)
		}
		return 0, fmt.Errorf("failed to query company_id: %w", err)
	}

	return companyID, nil
}

func GetCompanyOracID(db *sql.DB, orac_instance string, site_number string) (int64, error) {
	var companyID int64
	err := db.QueryRow(
		"SELECT company_id FROM company_orac WHERE orac_instance = $1 AND site_number =$2",
		orac_instance, site_number,
	).Scan(&companyID)

	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("no company found for sitenumber=%q orac_instance=%q", orac_instance)
		}
		return 0, fmt.Errorf("failed to query company_id: %w", err)
	}

	return companyID, nil
}

func GetCompanySmartID(db *sql.DB, smart_companyname string) (int64, error) {
	var companyID int64
	err := db.QueryRow(
		"SELECT company_id FROM company_smart WHERE company_name = $1",
		smart_companyname,
	).Scan(&companyID)

	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("no company found for smart_companyname=%q", smart_companyname)
		}
		return 0, fmt.Errorf("failed to query company_id: %w", err)
	}

	return companyID, nil
}

func GetCompanyBambiID(db *sql.DB, company_id int) (int, error) {
	var companyID int
	err := db.QueryRow(
		"SELECT company_id FROM company_bambi WHERE company_id = $1",
		company_id,
	).Scan(&companyID)

	if err != nil {
		if err == sql.ErrNoRows {
			return 0, fmt.Errorf("no compsany found for slug=%q", company_id)
		}
		return 0, fmt.Errorf("failed to query company_id: %w", err)
	}

	return companyID, nil
}
func insertJobCategory(db *sql.DB, record map[string]string, companyID int) error {
	categoryID := record["jobCategoryId"]
	categoryName := record["jobCategory"]

	if categoryID == "" || categoryName == "" {

		return nil
	}

	_, err := db.Exec(`
		INSERT INTO job_category_work (jobCategoryId, jobCategory, company_id)
		VALUES ($1, $2, $3)
		ON CONFLICT (jobCategoryId) DO NOTHING;`,
		categoryID, categoryName, companyID)

	if err != nil {
		return fmt.Errorf("failed to insert job category %q: %w", categoryID, err)
	}

	return nil
}
func insertJobTeamLev(db *sql.DB, record map[string]string, companyID int) error {
	teamName := record["team"]
	department := record["department"]

	if teamName == "" {
		return nil
	}

	_, err := db.Exec(`
	INSERT INTO company_lev_team (team_name, company_id, department)
	VALUES ($1, $2, NULLIF($3, ''))
	ON CONFLICT (team_name, company_id) DO NOTHING;`,
		teamName, companyID, department)

	if err != nil {
		return fmt.Errorf("failed to insert team %q: %w", teamName, err)
	}

	return nil
}

func insertJobTeamOrac(db *sql.DB, companyID int64, departmentID int64) error {
	_, err := db.Exec(`
	INSERT INTO department_orac (department_id, company_id)
	VALUES ($1, $2)
	ON CONFLICT (company_id, department_id) DO NOTHING;`,
		departmentID, companyID)

	if err != nil {
		return fmt.Errorf("failed to insert department %d: %w", departmentID, err)
	}
	return nil
}

func insertJobTeamSmart(db *sql.DB, departmentID string, department string, companyID int64) error {
	_, err := db.Exec(`
	INSERT INTO department_smart (department_id, department_name ,company_id)
	VALUES ($1, $2 , $3)
	ON CONFLICT (company_id, department_id) DO NOTHING;`,
		departmentID, department, companyID)

	if err != nil {
		return fmt.Errorf("failed to insert department %s: %w", departmentID, err)
	}
	return nil
}

func Job_and_search_loader_work(records []map[string]string, tablename string, filepath string) error {

	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error") // was missing the return
	}
	defer db.Close()

	uuid, ts, err := parseFilename(filepath) // renamed from `time`, which shadows the time package
	if err != nil {
		fmt.Println("error:", err)
		return err
	}

	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	// creates the row with zeros; a duplicate is fine (same file again, or another file from the same run)
	SearchWorkflow := models.SearchWorkflowWork{
		Workflow_id:      uuid,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	_, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_WORK")
	if err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0

	for index, record := range records {

		company_id, err := GetCompanyWorkID(db, record["companyName"], record["wd_instance"])
		if err != nil {
			fmt.Println("could not find companyId at index", index, err)
			FailedCount++
			continue // was `return err`, which abandoned the rest of the file
		}

		err = insertJobCategory(db, record, company_id)
		if err != nil {
			fmt.Println("failed to insert job category at index", index, err)
			FailedCount++
			continue
		}

		value, err := JobLoaderPartial(record, company_id)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_WORK")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue // was `break`
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_WORK{
			Job_id:      value.JobID,
			Workflow_id: uuid,
			Is_new_job:  jobExisted == 0,
		}
		_, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_WORK")
		if err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", uuid, value.JobID, err)
		}
	}

	if FailedCount > 0 || LinkFailedCount > 0 {
		log.Printf("workflow %s: %d records failed, %d link inserts failed", uuid, FailedCount, LinkFailedCount)
	}

	if err := RecountSearchWorkflow(db, "search_workflow_work", "job_search_term_work", uuid); err != nil {
		return ErrorHandler(err, "recount failed")
	}

	return nil
}

func LoadFullJobs(records []map[string]string) error {

	db, err := ConnectDb() //awful
	if err != nil {
		ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	for index, record := range records {
		companyID, err := GetCompanyWorkID(db, record["companyName"], record["wd_instance"])
		if err != nil {
			return fmt.Errorf("could not find companyId: %w", err)
		}

		value, err := JobLoaderWork(record, companyID) // same as before: record -> model
		if err != nil {
			fmt.Println("record not updated at index", index, err)
			continue
		}

		updated, err := UpdateJobWork(db, value) // model -> UPDATE
		if err != nil {
			return fmt.Errorf("update job %s: %w", value.JobID, err)
		}
		if !updated {
			fmt.Println("no partial row for job", value.JobID, "- skipped")
		}
	}
	return nil
}
func UpdateJobWork(db *sql.DB, j models.JobWork) (bool, error) {
	res, err := db.Exec(`
    INSERT INTO jobs_work (
        job_id, title, company_id, company_name, job_url, jobcategoryid, location,
        jobrequisitionlocation, country, dateposted, postedon, timelefttoapply,
        enddate, jobpostingenddateastext, hiringorganization
    ) VALUES ($1,$2,$14,$15,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
    ON CONFLICT (job_id) DO UPDATE SET
        title                   = EXCLUDED.title,
        job_url                 = EXCLUDED.job_url,
        jobcategoryid           = COALESCE(EXCLUDED.jobcategoryid, jobs_work.jobcategoryid),
        location                = COALESCE(EXCLUDED.location, jobs_work.location),
        jobrequisitionlocation  = EXCLUDED.jobrequisitionlocation,
        country                 = EXCLUDED.country,
        dateposted              = EXCLUDED.dateposted,
        postedon                = EXCLUDED.postedon,
        timelefttoapply         = EXCLUDED.timelefttoapply,
        enddate                 = EXCLUDED.enddate,
        jobpostingenddateastext = EXCLUDED.jobpostingenddateastext,
        hiringorganization      = EXCLUDED.hiringorganization`,
		j.JobID, j.Title, j.JobURL, j.JobCategoryId, j.Location,
		j.JobRequisitionLocation, j.Country, j.Date_published, j.PostedOn,
		j.TimeLeftToApply, j.EndDate, j.JobPostingEndDateAsText,
		j.HiringOrganization, j.CompanyID, j.Company_name,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func nullableInt64(s string) (*int64, error) {
	if s == "" {
		return nil, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func nullableTime(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, s); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("unrecognised date %q", s)
}

func UpsertDepartmentBambi(db *sql.DB, departmentID int, companyID int, name string, parentID *int64) error {
	_, err := db.Exec(`
		INSERT INTO department_bambi (department_id, company_id, department_name, parent_id)
		VALUES ($1, $2, NULLIF($3, ''), $4)
		ON CONFLICT (department_id) DO UPDATE SET
			company_id      = EXCLUDED.company_id,
			department_name = COALESCE(EXCLUDED.department_name, department_bambi.department_name),
			parent_id       = COALESCE(EXCLUDED.parent_id, department_bambi.parent_id);`,
		departmentID, companyID, name, parentID)
	return err
}

func EnsureDepartmentBambi(db *sql.DB, departmentID int64, companyID int) error {
	_, err := db.Exec(`
		INSERT INTO department_bambi (department_id, company_id)
		VALUES ($1, $2)
		ON CONFLICT (department_id) DO NOTHING;`,
		departmentID, companyID)
	return err
}

func Job_and_search_loader_bambi(records []map[string]string, tablename string, filepath string) error {

	db, err := ConnectDb() //awful
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	if strings.HasPrefix(filepath, "department") {

		for index, record := range records {
			Company_id, err := strconv.Atoi(record["company_id"])
			if err != nil {
				fmt.Println("record at index department not saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			Department_id, err := strconv.Atoi(record["department_id"])
			if err != nil {
				fmt.Println("record at index department not saved", index, ErrorHandler(err, "you brought this on yourself"))
				continue
			}
			Parent_id, err := nullableInt64(record["parent_id"])
			if err != nil {
				fmt.Println("bad parent_id, storing NULL at index", index, err)
				Parent_id = nil
			}

			err = UpsertDepartmentBambi(db, Department_id, Company_id, record["department_name"], Parent_id)
			if err != nil {
				fmt.Println("department upsert failed", index, ErrorHandler(err, "yep"))
			}
		}
		return nil
	}

	uuid, ts, err := parseFilename(filepath)

	if err != nil {
		fmt.Println("error:", err)
		return err
	}

	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	InsertTime := timestamp
	DuplicateCount := 0
	FailedCount := 0
	SearchWorkflow := models.SearchWorkflowBambi{
		Workflow_id:      uuid,
		Run_at:           InsertTime,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	_, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_BAMBI")
	if err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	LinkFailedCount := 0

	for index, record := range records {
		Company_id, err := strconv.Atoi(record["company_id"])
		if err != nil {
			fmt.Println("record at index: bad company_id", index, ErrorHandler(err, "you brought this on yourself"))
			FailedCount++
			continue
		}
		company_id, err := GetCompanyBambiID(db, Company_id)
		if err != nil {
			fmt.Println(err, "error could not find companyId", index)
			FailedCount++
			continue
		}

		value, err := JobLoaderBambiPartial(record, company_id)
		if err != nil {
			fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
			FailedCount++
			continue
		}

		// department id + company id only, so the job FK is satisfied
		if value.DepartmentID != nil {
			err = EnsureDepartmentBambi(db, *value.DepartmentID, Company_id)
			if err != nil {
				fmt.Println("department ensure failed", value.JobID, ErrorHandler(err, "yep"))
				FailedCount++
				continue
			}
		}

		skipped, err := AddNewRow(value, "JOBS_BAMBI")

		if err != nil {
			fmt.Println("Error occured ", ErrorHandler(err, "yep"))
			FailedCount++
			continue
		}
		DuplicateCount += skipped

		JobSearchWorkflow := models.JOB_SEARCH_TERM_BAMBI{
			Job_id:      value.JobID,
			Workflow_id: uuid,
			Is_new_job:  skipped == 0,
		}
		_, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_BAMBI")
		if err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", uuid, value.JobID, err)
		}
	}
	if FailedCount > 0 || LinkFailedCount > 0 {
		log.Printf("workflow %s: %d records failed, %d link inserts failed", uuid, FailedCount, LinkFailedCount)
	}

	if err := RecountSearchWorkflow(db, "search_workflow_bambi", "job_search_term_bambi", uuid); err != nil {
		return ErrorHandler(err, "recount failed")
	}

	return nil
}
func UpdateJobBambi(db *sql.DB, j models.Job_Bambi) (bool, error) {
	res, err := db.Exec(`
    INSERT INTO jobs_bambi (
        job_id, title, company_id, departmentid, company_name, job_url,
        api_endpoint, location, isremote, compensation, dateposted, postedon
    ) VALUES (
        $1, $2, $3::bigint, NULLIF($4, '')::bigint, $5, $6,
        NULLIF($7, ''), NULLIF($8, ''), NULLIF($9, ''), NULLIF($10, ''),
        NULLIF($11, '')::timestamptz, NULLIF($12, '')
    )
    ON CONFLICT (job_id) DO UPDATE SET
        title        = EXCLUDED.title,
        job_url      = EXCLUDED.job_url,
        departmentid = COALESCE(EXCLUDED.departmentid, jobs_bambi.departmentid),
        api_endpoint = COALESCE(EXCLUDED.api_endpoint, jobs_bambi.api_endpoint),
        location     = COALESCE(EXCLUDED.location, jobs_bambi.location),
        isremote     = COALESCE(EXCLUDED.isremote, jobs_bambi.isremote),
        compensation = EXCLUDED.compensation,
        dateposted   = EXCLUDED.dateposted,
        postedon     = EXCLUDED.postedon`,
		j.JobID, j.Title, j.CompanyID, j.DepartmentID, j.CompanyName, j.JobURL,
		j.APIEndpoint, j.Location, j.IsRemote, j.Compensation, j.DatePosted, j.PostedOn,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func JobLoaderBambiFull(record map[string]string, companyid int) (models.Job_Bambi, error) {
	value, err := JobLoaderBambiPartial(record, companyid)
	if err != nil {
		return models.Job_Bambi{}, err
	}

	datePosted, err := nullableTime(record["dateposted"])
	if err != nil {
		return models.Job_Bambi{}, fmt.Errorf("bad dateposted for job %s: %w", record["job_id"], err)
	}

	value.Compensation = record["compensation"]
	value.DatePosted = datePosted
	value.PostedOn = record["postedon"]

	return value, nil
}

func LoadFullJobsBambi(records []map[string]string) error {

	db, err := ConnectDb() //awful
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	for index, record := range records {
		Company_id, err := strconv.Atoi(record["company_id"])
		if err != nil {
			fmt.Println("record at index: bad company_id", index, ErrorHandler(err, "you brought this on yourself"))
			continue
		}
		companyID, err := GetCompanyBambiID(db, Company_id)
		if err != nil {
			fmt.Println("could not find companyId", index, err)
			continue
		}

		value, err := JobLoaderBambiFull(record, companyID) // record -> model
		if err != nil {
			fmt.Println("record not updated at index", index, err)
			continue
		}

		updated, err := UpdateJobBambi(db, value) // model -> upsert
		if err != nil {
			return fmt.Errorf("update job %s: %w", value.JobID, err)
		}
		if !updated {
			fmt.Println("job not updated", value.JobID)
		}
	}
	return nil
}

func JobLoaderWorkabPartial(record map[string]string) (models.Job_Workab, error) {
	if record["job_id"] == "" || record["title"] == "" {
		return models.Job_Workab{}, fmt.Errorf("partial record missing job_id/title: %v", record)
	}
	if record["job_url"] == "" {
		return models.Job_Workab{}, fmt.Errorf("partial record missing job_url: %v", record)
	}
	if record["company_id"] == "" || record["company_name"] == "" {
		return models.Job_Workab{}, fmt.Errorf("partial record missing company_id/company_name: %v", record)
	}

	var published *time.Time
	if p := record["published"]; p != "" {
		t, err := time.Parse(time.RFC3339, p)
		if err != nil {
			return models.Job_Workab{}, fmt.Errorf("bad published %q for job %s: %w", p, record["job_id"], err)
		}
		published = &t
	}

	var department *string
	if d := record["department"]; d != "" {
		if !json.Valid([]byte(d)) {
			return models.Job_Workab{}, fmt.Errorf("bad department json %q for job %s", d, record["job_id"])
		}
		department = &d
	}

	return models.Job_Workab{
		JobID:       record["job_id"],
		Title:       record["title"],
		CompanyID:   record["company_id"],
		CompanyName: record["company_name"],
		JobURL:      record["job_url"],
		APIEndpoint: record["api_endpoint"],
		Location:    record["location"],
		Department:  department,
		Workplace:   record["workplace"],
		Published:   published,
		// Compensation, Description, Requirements, Benefits stay empty
	}, nil
}

func JobLoaderWorkabFull(record map[string]string) (models.Job_Workab, error) {
	value, err := JobLoaderWorkabPartial(record) // same checks + published/department parsing
	if err != nil {
		return models.Job_Workab{}, err
	}

	value.Compensation = record["compensation"]

	return value, nil
}

func UpdateJobWorkab(db *sql.DB, j models.Job_Workab) (bool, error) {
	res, err := db.Exec(`
    INSERT INTO jobs_workab (
        job_id, title, company_id, company_name, job_url, api_endpoint,
        location, department, compensation, workplace, published
    ) VALUES (
        $1, $2, $3, $4, $5, NULLIF($6, ''),
        NULLIF($7, ''), $8::jsonb, NULLIF($9, ''), NULLIF($10, ''), $11
    )
    ON CONFLICT (job_id) DO UPDATE SET
        title        = EXCLUDED.title,
        job_url      = EXCLUDED.job_url,
        api_endpoint = COALESCE(EXCLUDED.api_endpoint, jobs_workab.api_endpoint),
        location     = COALESCE(EXCLUDED.location, jobs_workab.location),
        department   = COALESCE(EXCLUDED.department, jobs_workab.department),
        workplace    = COALESCE(EXCLUDED.workplace, jobs_workab.workplace),
        published    = COALESCE(EXCLUDED.published, jobs_workab.published),
        compensation = EXCLUDED.compensation`,
		j.JobID, j.Title, j.CompanyID, j.CompanyName, j.JobURL, j.APIEndpoint,
		j.Location, j.Department, j.Compensation, j.Workplace, j.Published,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func LoadFullJobsWorkab(records []map[string]string) error {

	db, err := ConnectDb() //awful
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	for index, record := range records {

		value, err := JobLoaderWorkabFull(record) // record -> model
		if err != nil {
			fmt.Println("record not updated at index", index, err)
			continue
		}

		updated, err := UpdateJobWorkab(db, value) // model -> upsert
		if err != nil {
			fmt.Println("update failed for job", value.JobID, ErrorHandler(err, "you brought this on yourself"))
			continue
		}
		if !updated {
			fmt.Println("job not updated", value.JobID)
		}
	}
	return nil
}
func Job_and_search_loader_workab(records []map[string]string, tablename string, filepath string) error {

	db, err := ConnectDb() //awful
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	uuid, ts, err := parseFilename(filepath)

	if err != nil {
		fmt.Println("error:", err)
		return err
	}

	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	InsertTime := timestamp
	DuplicateCount := 0
	FailedCount := 0
	LinkFailedCount := 0
	SearchWorkflow := models.SearchWorkflowWorkab{
		Workflow_id:      uuid,
		Run_at:           InsertTime,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	_, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_WORKAB")
	if err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	for index, record := range records {

		value, err := JobLoaderWorkabPartial(record)
		if err != nil {
			fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
			FailedCount++
			continue
		}

		skipped, err := AddNewRow(value, "JOBS_WORKAB")

		if err != nil {
			fmt.Println("Error occured ", ErrorHandler(err, "yep"))
			FailedCount++
			continue
		}
		DuplicateCount += skipped

		JobSearchWorkflow := models.JOB_SEARCH_TERM_WORKAB{
			Job_id:      value.JobID,
			Workflow_id: uuid,
			Is_new_job:  skipped == 0,
		}
		_, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_WORKAB")
		if err != nil {
			LinkFailedCount++
			fmt.Println("search term insert failed", value.JobID, ErrorHandler(err, "yep"))

		}
	}
	//Saved := len(records) - FailedCount
	//UpdateSearchWorkflowCounts(uuid, Saved, Saved-DuplicateCount, "JOBS_WORKAB")
	if FailedCount > 0 || LinkFailedCount > 0 {
		log.Printf("workflow %s: %d records failed, %d link inserts failed", uuid, FailedCount, LinkFailedCount)
	}

	if err := RecountSearchWorkflow(db, "search_workflow_workab", "job_search_term_workab", uuid); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Job_and_search_loader_lev(records []map[string]string, tablename string, filepath string) error {

	db, err := ConnectDb() //awful
	if err != nil {
		ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	uuid, time, err := parseFilename(filepath)

	if err != nil {
		fmt.Println("error:", err)
		return err
	}

	timestamp, err := parseTimestamp(time)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}
	if strings.HasPrefix(filepath, "deadlink") {
		for _, record := range records {
			db.Exec("UPDATE JOB_LIFECYCLE_LEV SET first_seen_closed_at = $1 , job_state = $2 where job_id = $3", timestamp, false, record["job_id"])

		}
		return nil
	}
	InsertTime := timestamp
	DuplicateCount := 0
	FailedCount := 0
	LinkFailedCount := 0
	SearchWorkflow := models.SearchWorkflowLev{
		Workflow_id:      uuid,
		Run_at:           InsertTime,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	_, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_LEV")
	if err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	for index, record := range records {

		company_id, err := GetCompanyLevID(db, record["companyName"])
		if err != nil {
			fmt.Println(err, "error could not find companyId")
			FailedCount++
			return err
		}
		err = insertJobTeamLev(db, record, company_id)

		if err != nil {
			fmt.Println("failed to insert Actual values from job category:", err)
			FailedCount++
			continue
		}
		value, err := JobLoaderLev(record, company_id)
		if err != nil {
			fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
			FailedCount++
			continue
		}

		skipped, err := AddNewRow(value, tablename)

		if err != nil {
			fmt.Println("Error occured ", ErrorHandler(err, "yep"))
			break
		}
		DuplicateCount += skipped

		JobSearchWorkflow := models.JOB_SEARCH_TERM_LEV{
			Job_id:      value.JobID,
			Workflow_id: uuid,
			Is_new_job:  skipped == 0,
		}
		_, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_LEV")
		if err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", uuid, value.JobID, err)
		}
	}
	//UpdateSearchWorkflowCounts(uuid, len(records), len(records)-DuplicateCount, tablename)
	if FailedCount > 0 || LinkFailedCount > 0 {
		log.Printf("workflow %s: %d records failed, %d link inserts failed", uuid, FailedCount, LinkFailedCount)
	}

	if err := RecountSearchWorkflow(db, "search_workflow_lev", "job_search_term_lev", uuid); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Job_and_search_loader_orac(records []map[string]string, tablename string, filepath string) error {

	db, err := ConnectDb() //awful
	if err != nil {
		ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	uuid, time, err := parseFilename(filepath)

	if err != nil {
		fmt.Println("error:", err)
		return err
	}

	timestamp, err := parseTimestamp(time)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}
	if strings.HasPrefix(filepath, "deadlink") {
		for _, record := range records {
			db.Exec("UPDATE JOB_LIFECYCLE_ORAC SET first_seen_closed_at = $1 , job_state = $2 where job_id = $3", timestamp, false, record["job_id"])

		}
		return nil
	}
	InsertTime := timestamp
	DuplicateCount := 0
	SearchWorkflow := models.SearchWorkflowOrac{
		Workflow_id:      uuid,
		Run_at:           InsertTime,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	_, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_ORAC")
	if err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}
	FailedCount := 0
	LinkFailedCount := 0

	for index, record := range records {

		company_id, err := GetCompanyOracID(db, record["orac_instance"], record["site_number"])

		if err != nil {
			fmt.Println(err, "error could not find companyId")
			return err
		}

		if orgStr := record["organization_id"]; orgStr != "" {
			orgID, err := strconv.ParseInt(orgStr, 10, 64)
			if err == nil {
				if err := insertJobTeamOrac(db, company_id, orgID); err != nil {
					fmt.Println(err)
				}
			}
		}

		//value, err := JobLoaderLev(record, company_id)
		value, err := JobLoaderOrac(record, company_id)
		if err != nil {
			fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
			FailedCount++
			continue
		}

		skipped, err := AddNewRow(value, tablename)

		if err != nil {
			fmt.Println("Error occured ", ErrorHandler(err, "yep"))
			FailedCount++
			break
		}
		DuplicateCount += skipped

		JobSearchWorkflow := models.JOB_SEARCH_TERM_ORAC{
			Job_id:      value.JobID,
			Workflow_id: uuid,
			Is_new_job:  skipped == 0,
		}
		_, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_ORAC")
		if err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", uuid, value.JobID, err)
		}
	}
	//UpdateSearchWorkflowCounts(uuid, len(records), len(records)-DuplicateCount, tablename)
	if FailedCount > 0 || LinkFailedCount > 0 {
		log.Printf("workflow %s: %d records failed, %d link inserts failed", uuid, FailedCount, LinkFailedCount)
	}

	if err := RecountSearchWorkflow(db, "search_workflow_orac", "job_search_term_orac", uuid); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Job_and_search_loader_SMART(records []map[string]string, tablename string, filepath string) error {

	db, err := ConnectDb() //awful
	if err != nil {
		ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	uuid, time, err := parseFilename(filepath)

	if err != nil {
		fmt.Println("error:", err)
		return err
	}

	timestamp, err := parseTimestamp(time)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}
	if strings.HasPrefix(filepath, "deadlink") {
		for _, record := range records {
			db.Exec("UPDATE JOB_LIFECYCLE_SMART SET first_seen_closed_at = $1 , job_state = $2 where job_id = $3", timestamp, false, record["job_id"])

		}
		return nil
	}
	InsertTime := timestamp
	DuplicateCount := 0
	SearchWorkflow := models.SearchWorkflowSmart{
		Workflow_id:      uuid,
		Run_at:           InsertTime,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	_, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_SMART")
	if err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}
	FailedCount := 0
	LinkFailedCount := 0

	for index, record := range records {

		company_id, err := GetCompanySmartID(db, record["companyName"])

		if err != nil {
			fmt.Println(err, "error could not find companyId")

			return err
		}

		if deptStr := record["departmentId"]; deptStr != "" {

			dept := record["department"]

			if err := insertJobTeamSmart(db, deptStr, dept, company_id); err != nil {
				fmt.Println(err)
			}

		}

		//value, err := JobLoaderLev(record, company_id)
		value, err := JobLoaderSmart(record, company_id)
		if err != nil {
			fmt.Println("record at index: has not been saved", index, ErrorHandler(err, "you brought this on yourself"))
			FailedCount++
			continue
		}

		skipped, err := AddNewRow(value, tablename)

		if err != nil {
			fmt.Println("Error occured ", ErrorHandler(err, "yep"))
			FailedCount++
			continue
		}
		DuplicateCount += skipped

		JobSearchWorkflow := models.JOB_SEARCH_TERM_SMART{
			Job_id:      value.JobID,
			Workflow_id: uuid,
			Is_new_job:  skipped == 0,
		}
		_, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_SMART")
		if err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", uuid, value.JobID, err)
		}
	}
	//UpdateSearchWorkflowCounts(uuid, len(records), len(records)-DuplicateCount, tablename)
	if FailedCount > 0 || LinkFailedCount > 0 {
		log.Printf("workflow %s: %d records failed, %d link inserts failed", uuid, FailedCount, LinkFailedCount)
	}

	if err := RecountSearchWorkflow(db, "search_workflow_smart", "job_search_term_smart", uuid); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Job_description_loader_SMART(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return fmt.Errorf("db conn: %w", err)
	}
	defer db.Close()

	uuid, ts, err := parseFilename(filepath)
	if err != nil {
		return fmt.Errorf("parse filename %q: %w", filepath, err)
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		return fmt.Errorf("parse timestamp %q: %w", ts, err)
	}
	_, _ = uuid, timestamp // remove once you actually use them

	// Fill the company description only if the company doesn't have one yet.
	companyStmt, err := db.Prepare(`
		UPDATE company_smart c
		SET    company_description = $1
		FROM   jobs_smart j
		WHERE  j.job_id = $2
		  AND  c.company_id = j.company_id
		  AND  (c.company_description IS NULL OR c.company_description = '')`)
	if err != nil {
		return err
	}
	defer companyStmt.Close()

	// Fill compensation only where it's currently NULL.
	compStmt, err := db.Prepare(`
		UPDATE jobs_smart
		SET    compensation = $1
		WHERE  job_id = $2
		  AND  compensation IS NULL`)
	if err != nil {
		return err
	}
	defer compStmt.Close()

	for i, record := range records {
		jobID := strings.TrimSpace(record["job_id"])
		if jobID == "" {
			continue
		}

		// Insert into the description table
		jobDescription, err := Jobs_DescriptionSmartLoader(record)

		if err != nil {

			return fmt.Errorf("loader on job id  %d job %s description insert: %w", i, jobID, err)
		}
		if _, err := AddNewRow(jobDescription, tablename); err != nil {
			return fmt.Errorf("row %d job %s description insert: %w", i, jobID, err)
		}

		// Update company description
		if desc := strings.TrimSpace(record["company_description"]); desc != "" {
			if _, err := companyStmt.Exec(desc, jobID); err != nil {
				return fmt.Errorf("row %d job %s company update: %w", i, jobID, err)
			}
		}

		// Update compensation
		if comp := strings.TrimSpace(record["compensation"]); comp != "" {
			if !json.Valid([]byte(comp)) {
				fmt.Printf("row %d job %s: invalid compensation JSON, skipping\n", i, jobID)
			} else if _, err := compStmt.Exec(comp, jobID); err != nil {
				return fmt.Errorf("row %d job %s compensation update: %w", i, jobID, err)
			}
		}
	}

	return nil
}

func ns(s string) sql.NullString {
	s = strings.TrimSpace(s)
	return sql.NullString{String: s, Valid: s != ""}
}

// nsJSON: "" or invalid JSON -> NULL (logged), for jsonb columns.
func nsJSON(s, field, id string) sql.NullString {
	s = strings.TrimSpace(s)
	if s == "" {
		return sql.NullString{}
	}
	if !json.Valid([]byte(s)) {
		log.Printf("%s %s: invalid JSON, storing NULL", id, field)
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
func Company_RipLoader(record map[string]string) (models.COMPANY_RIP, error) {
	v := models.COMPANY_RIP{
		Slug:         strings.TrimSpace(record["slug"]),
		CompanyName:  strings.TrimSpace(record["company_name"]),
		CompanyAbout: record["company_about"],
		CompanyUrl:   record["company_url"],
		PublicUrl:    record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	return v, nil
}
func Department_RipLoader(record map[string]string, companyID int) (models.DEPARTMENT_RIP, error) {
	v := models.DEPARTMENT_RIP{
		Slug:           strings.TrimSpace(record["slug"]),
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}
func JobLoaderRip(record map[string]string, companyID int, deptID sql.NullInt64) (models.JOBS_RIP, error) {
	id := strings.TrimSpace(record["job_id"])
	v := models.JOBS_RIP{
		JobID:          id,
		Slug:           strings.TrimSpace(record["slug"]),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		DepartmentID:   deptID,
		Department:     ns(record["department"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employment_type"]),
		Location:       nsJSON(record["location"], "location", id),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(record["published_date"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}
func Jobs_DescriptionRipLoader(record map[string]string) (models.JobDescription_Rip, error) {
	id := strings.TrimSpace(record["job_id"])
	if id == "" {
		return models.JobDescription_Rip{}, fmt.Errorf("description row missing job_id")
	}
	return models.JobDescription_Rip{
		JobId:           id,
		DescriptionHtml: record["description_html"],
	}, nil
}
func GetCompanyRipID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_rip WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

// insertDepartmentRip: get-or-create by (company_id, name) -> department_id.
// Custom because the job needs the id back even when the department already exists.
func insertDepartmentRip(db *sql.DB, companyID int, name string) (sql.NullInt64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return sql.NullInt64{}, nil
	}
	var id int64
	err := db.QueryRow(`
		INSERT INTO department_rip (company_id, department_name)
		VALUES ($1, $2)
		ON CONFLICT (company_id, department_name)
		DO UPDATE SET department_name = EXCLUDED.department_name
		RETURNING department_id`, companyID, name).Scan(&id)
	if err != nil {
		return sql.NullInt64{}, err
	}
	return sql.NullInt64{Int64: id, Valid: true}, nil
}
func Company_Rip(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_RipLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_rip (slug, company_name, company_about, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_about        = COALESCE(EXCLUDED.company_about, company_rip.company_about),
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyAbout),
			ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func Department_Rip(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyRipID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_RipLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO department_rip (company_id, department_name, department_tree)
			VALUES ($1, $2, $3::jsonb)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				department_tree = COALESCE(EXCLUDED.department_tree, department_rip.department_tree)`,
			value.CompanyID, value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}
func Job_and_search_loader_rip(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	uuid, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowRip{
		Workflow_id:      uuid,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_RIP"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyRipID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		deptID, err := insertDepartmentRip(db, companyID, record["department"])
		if err != nil {
			fmt.Println("failed to insert department at index", index, err)
			FailedCount++
			continue
		}

		value, err := JobLoaderRip(record, companyID, deptID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_RIP")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleRip{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_RIP"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_RIP{
			Job_id:      value.JobID,
			Workflow_id: uuid,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_RIP"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", uuid, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		uuid, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_rip", "job_search_term_rip", uuid); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func fileTime(filepath string) (time.Time, error) {
	_, ts, err := parseFilename(filepath)
	if err != nil {
		return time.Time{}, err
	}
	return parseTimestamp(ts)
}
func fileTimeIcim(filepath string) (time.Time, error) {
	_, ts, err := parseFilenameIcim(filepath)
	if err != nil {
		return time.Time{}, err
	}
	return parseTimestamp(ts)
}

func Live_Rip(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_rip
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

func Jobs_LifecycleRip(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleRip{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt, // when the scrape ran (from the filename)
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

func Jobs_LifecyclePin(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCyclePin{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt, // when the scrape ran (from the filename)
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

func Jobs_LifecycleZoho(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleZoho{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

func Jobs_LifecycleJazz(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleJazz{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

func DeadLinks_Rip(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "rip" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_rip
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func Company_PinLoader(record map[string]string) (models.COMPANY_PIN, error) {
	v := models.COMPANY_PIN{
		Slug:         strings.TrimSpace(record["slug"]),
		CompanyName:  strings.TrimSpace(record["company_name"]),
		CompanyAbout: record["company_about"],
		CompanyUrl:   record["company_url"],
		PublicUrl:    record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	return v, nil
}

func Company_Pin(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_PinLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		// was company_rip.company_about -> "missing FROM-clause entry for table company_rip"
		_, err = db.Exec(`
			INSERT INTO company_pin (slug, company_name, company_about, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_about        = COALESCE(EXCLUDED.company_about, company_pin.company_about),
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyAbout),
			ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func GetCompanyPinID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_pin WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

func Department_PinLoader(record map[string]string, companyID int) (models.DEPARTMENT_PIN, error) {
	v := models.DEPARTMENT_PIN{
		Slug:           strings.TrimSpace(record["slug"]),
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func Department_Pin(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyPinID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_PinLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		// slug now written too; no ::jsonb cast (department_tree is TEXT; the JSON is
		// already validated by nsJSON). The job loader may have created the row first
		// with no tree/slug, so fill those in on conflict.
		_, err = db.Exec(`
			INSERT INTO department_pin (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_pin.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_pin.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

// was returning models.JOBS_RIP
func JobLoaderPin(record map[string]string, companyID int, deptID sql.NullInt64) (models.JOBS_PIN, error) {
	id := strings.ToLower(strings.TrimSpace(record["job_id"])) // lambda compares lowercase UUIDs
	v := models.JOBS_PIN{
		JobID:          id,
		PostingID:      ns(record["posting_id"]),
		Slug:           strings.TrimSpace(record["slug"]),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		DepartmentID:   deptID,
		Department:     ns(record["department"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employment_type"]),
		WorkplaceType:  ns(record["workplace_type"]),
		Location:       nsJSON(record["location"], "location", id),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(record["published_date"]),
		Deadline:       ns(record["deadline"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}

func insertDepartmentPin(db *sql.DB, companyID int, slug, name string) (sql.NullInt64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return sql.NullInt64{}, nil
	}
	var id int64
	// the no-op update is there so RETURNING gives the id on conflict too
	err := db.QueryRow(`
		INSERT INTO department_pin (company_id, slug, department_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (company_id, department_name)
		DO UPDATE SET department_name = EXCLUDED.department_name
		RETURNING department_id`, companyID, ns(slug), name).Scan(&id)
	if err != nil {
		return sql.NullInt64{}, err
	}
	return sql.NullInt64{Int64: id, Valid: true}, nil
}

func Job_and_search_loader_pin(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath) // renamed from `uuid`: shadows the package if imported
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowPin{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_PIN"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyPinID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		deptID, err := insertDepartmentPin(db, companyID, slug, record["department"])
		if err != nil {
			fmt.Println("failed to insert department at index", index, err)
			FailedCount++
			continue
		}

		value, err := JobLoaderPin(record, companyID, deptID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_PIN")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCyclePin{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_PIN"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_PIN{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_PIN"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_pin", "job_search_term_pin", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Jobs_DescriptionPinLoader(record map[string]string) (models.JobDescription_Pin, error) {

	return models.JobDescription_Pin{
		JobId:           record["job_id"],
		DescriptionHtml: record["description_html"],
	}, nil
}

func DeadLinks_Pin(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "pin" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_pin
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}
func Company_JazzLoader(record map[string]string) (models.COMPANY_JAZZ, error) {
	v := models.COMPANY_JAZZ{
		Slug:        strings.ToLower(strings.TrimSpace(record["slug"])), // subdomain: DNS, case-insensitive
		CustomerID:  strings.TrimSpace(record["customer_id"]),
		CompanyName: strings.TrimSpace(record["company_name"]),
		CompanyUrl:  record["company_url"],
		PublicUrl:   record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	if len(v.CompanyName) > 128 { // company_name is VARCHAR(128)
		v.CompanyName = v.CompanyName[:128]
	}
	return v, nil
}

func Company_Jazz(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_JazzLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		// customer_id only comes through when a job page had a logo, so never blank it out.
		_, err = db.Exec(`
			INSERT INTO company_jazz (slug, customer_id, company_name, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET
				customer_id          = COALESCE(EXCLUDED.customer_id, company_jazz.customer_id),
				company_name         = EXCLUDED.company_name,
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, ns(value.CustomerID), value.CompanyName,
			ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func GetCompanyJazzID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_jazz WHERE slug = $1`,
		strings.ToLower(strings.TrimSpace(slug))).Scan(&id)
	return id, err
}

func nb(s string) sql.NullBool {
	b, err := strconv.ParseBool(strings.TrimSpace(s))
	if err != nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: b, Valid: true}
}

func Company_ZohoLoader(record map[string]string) (models.COMPANY_ZOHO, error) {
	v := models.COMPANY_ZOHO{
		Slug:         strings.TrimSpace(record["slug"]),
		CompanyName:  strings.TrimSpace(record["company_name"]),
		CompanyAbout: record["company_about"],
		CompanyUrl:   record["company_url"],
		PublicUrl:    record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	return v, nil
}

func Company_Zoho(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_ZohoLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_zoho (slug, company_name, company_about, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_about        = COALESCE(EXCLUDED.company_about, company_zoho.company_about),
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyAbout),
			ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func GetCompanyZohoID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_zoho WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

func JobLoaderZoho(record map[string]string, companyID int) (models.JOBS_ZOHO, error) {
	id := strings.TrimSpace(record["job_id"]) // numeric string; no lowercasing needed
	v := models.JOBS_ZOHO{
		JobID:         id,
		Slug:          strings.TrimSpace(record["slug"]),
		CompanyID:     companyID,
		JobOpeningID:  ns(record["job_opening_id"]),
		Title:         strings.TrimSpace(record["title"]),
		CompanyName:   strings.TrimSpace(record["company_name"]),
		JobUrl:        strings.TrimSpace(record["job_url"]),
		JobType:       ns(record["job_type"]),
		Industry:      ns(record["industry"]),
		City:          ns(record["city"]),
		State:         ns(record["state"]),
		Country:       ns(record["country"]),
		ZipCode:       ns(record["zip_code"]),
		Location:      ns(record["location"]),
		Remote:        nb(record["remote"]),
		Salary:        ns(record["salary"]),
		PublishedDate: ns(record["published_date"]),
		ExtraFields:   nsJSON(record["extra_fields"], "extra_fields", id),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}

func Job_and_search_loader_zoho(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowZoho{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_ZOHO"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{}

	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyZohoID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		value, err := JobLoaderZoho(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_ZOHO")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleZoho{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_ZOHO"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		link := models.JOB_SEARCH_TERM_ZOHO{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(link, "JOB_SEARCH_TERM_ZOHO"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_zoho", "job_search_term_zoho", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Jobs_DescriptionZohoLoader(record map[string]string) (models.JobDescription_Zoho, error) {
	v := models.JobDescription_Zoho{
		JobId:           strings.TrimSpace(record["job_id"]),
		DescriptionHtml: record["description_html"],
	}
	if v.JobId == "" {
		return v, fmt.Errorf("description row missing job_id")
	}
	return v, nil
}
func Live_Zoho(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_zoho
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

func DeadLinks_Zoho(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "zoho" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_zoho
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func Company_TailorLoader(record map[string]string) (models.COMPANY_TAILOR, error) {
	v := models.COMPANY_TAILOR{
		Slug:        strings.TrimSpace(record["slug"]),
		CompanyName: strings.TrimSpace(record["company_name"]),
		CompanyUrl:  record["company_url"],
		PublicUrl:   record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	return v, nil
}

func JobLoaderTailor(record map[string]string, companyID int) (models.JOBS_TAILOR, error) {
	id := strings.TrimSpace(record["job_id"])
	v := models.JOBS_TAILOR{
		JobID:          id,
		Slug:           strings.TrimSpace(record["slug"]),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employmentType"]),
		Location:       nsJSON(record["location"], "location", id),
		PublishedDate:  ns(record["published_date"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}

func Jobs_DescriptionTailorLoader(record map[string]string) (models.JobDescription_Tailor, error) {
	id := strings.TrimSpace(record["job_id"])
	if id == "" {
		return models.JobDescription_Tailor{}, fmt.Errorf("description row missing job_id")
	}
	return models.JobDescription_Tailor{
		JobId:       id,
		ContentHtml: record["content_html"],
	}, nil
}
func GetCompanyTailorID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_tailor WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

func Company_Tailor(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_TailorLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_tailor (slug, company_name, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func Department_JazzLoader(record map[string]string, companyID int) (models.DEPARTMENT_JAZZ, error) {
	v := models.DEPARTMENT_JAZZ{
		Slug:           strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func Department_Jazz(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyJazzID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_JazzLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO department_jazz (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_jazz.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_jazz.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

var employmentTypes = map[string]string{
	"FULL_TIME":  "Full Time",
	"PART_TIME":  "Part Time",
	"CONTRACTOR": "Contract",
	"CONTRACT":   "Contract",
	"TEMPORARY":  "Temporary",
	"INTERN":     "Internship",
	"INTERNSHIP": "Internship",
	"PER_DIEM":   "Per Diem",
	"VOLUNTEER":  "Volunteer",
	"SEASONAL":   "Seasonal",
	"OTHER":      "Other",
}

func normEmploymentType(s string) string {
	s = strings.TrimSpace(s)
	key := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(s, " ", "_"), "-", "_"))
	if v, ok := employmentTypes[key]; ok {
		return v
	}
	return s
}

func JobLoaderJazz(record map[string]string, companyID int) (models.JOBS_JAZZ, error) {
	// NOT lowercased: JazzHR board ids are mixed-case (eOp8Vh876S) and the lambda's
	// lifecycle diff compares them exactly. Lowercasing would mark every job dead + new.
	id := strings.TrimSpace(record["job_id"])
	slug := strings.ToLower(strings.TrimSpace(record["slug"]))
	v := models.JOBS_JAZZ{
		JobID:          id,
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		Slug:           slug,
		JazzJobID:      ns(strings.TrimSpace(record["jazz_job_id"])),
		Location:       nsJSON(record["location"], "location", id),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		ApiEndpoint:    ns("https://app.jazz.co/feeds/export/jobs/" + slug),
		Department:     ns(strings.TrimSpace(record["department"])),
		EmploymentType: ns(normEmploymentType(record["employment_type"])),
		Experience:     ns(strings.TrimSpace(record["experience"])),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(strings.TrimSpace(record["published_date"])),
	}
	if len(v.CompanyName) > 128 {
		v.CompanyName = v.CompanyName[:128]
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}

func ensureDepartmentJazz(db *sql.DB, companyID int, slug, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	_, err := db.Exec(`
		INSERT INTO department_jazz (company_id, slug, department_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (company_id, department_name) DO NOTHING`, companyID, ns(slug), name)
	return err
}

func Job_and_search_loader_jazz(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowJazz{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_JAZZ"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{}

	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyJazzID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		if err := ensureDepartmentJazz(db, companyID, slug, record["department"]); err != nil {
			// not fatal: the job row carries the department name itself
			log.Printf("department upsert failed at index %d: %v", index, err)
		}

		value, err := JobLoaderJazz(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_JAZZ")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleJazz{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_JAZZ"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_JAZZ{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_JAZZ"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_jazz", "job_search_term_jazz", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Jobs_DescriptionJazzLoader(record map[string]string) (models.JobDescription_Jazz, error) {
	v := models.JobDescription_Jazz{
		JobId:           strings.TrimSpace(record["job_id"]), // same case rule as jobs
		DescriptionHtml: record["description_html"],
	}
	if v.JobId == "" {
		return v, fmt.Errorf("description row missing job_id")
	}
	return v, nil
}

// Jobs: AddNewRow for jobs, workflow and search-term rows.
func Job_and_search_loader_tailor(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	uuid, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowTailor{
		Workflow_id:      uuid,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_TAILOR"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{}

	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyTailorID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		value, err := JobLoaderTailor(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_TAILOR")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}
		if jobExisted != 0 {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_TAILOR{
			Job_id:      value.JobID,
			Workflow_id: uuid,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_TAILOR"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", uuid, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		uuid, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_tailor", "job_search_term_tailor", uuid); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

// processedJobsTailor second pass (JOB_LIFECYCLE_TAILOR). Run after JOBS_TAILOR.
func Jobs_LifecycleTailor(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleTailor{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

// liveTailor-<workflow_id>_<ts>.csv (lifecycle): job_id
func Live_Tailor(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_tailor
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=tailor rows.
func DeadLinks_Tailor(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "tailor" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_tailor
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func parseJobIDRecruit(s string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("job_id %q is not a number", s)
	}
	return id, nil
}

// nsInt: "" or non-number -> NULL
func nsInt(s string) sql.NullInt64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return sql.NullInt64{Int64: n, Valid: err == nil}
}

// nsBool: "True"/"False"/"true"/"1"... -> bool, "" -> NULL
func nsBool(s string) sql.NullBool {
	b, err := strconv.ParseBool(strings.TrimSpace(s))
	return sql.NullBool{Bool: b, Valid: err == nil}
}

func Company_RecruitLoader(record map[string]string) (models.COMPANY_RECRUIT, error) {
	v := models.COMPANY_RECRUIT{
		Slug:        strings.TrimSpace(record["slug"]),
		CompanyName: strings.TrimSpace(record["company_name"]),
		CompanyUrl:  record["company_url"],
		PublicUrl:   record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	return v, nil
}

func JobLoaderRecruit(record map[string]string, companyID int) (models.JOBS_RECRUIT, error) {
	id, err := parseJobIDRecruit(record["job_id"])
	if err != nil {
		return models.JOBS_RECRUIT{}, err
	}
	sid := strconv.FormatInt(id, 10)
	v := models.JOBS_RECRUIT{
		JobID:              id,
		Slug:               strings.TrimSpace(record["slug"]),
		Position:           nsInt(record["position"]),
		Title:              strings.TrimSpace(record["title"]),
		CompanyID:          companyID,
		Department:         ns(record["department"]),
		Country:            ns(record["country"]),
		City:               ns(record["city"]),
		CompanyName:        strings.TrimSpace(record["company_name"]),
		JobUrl:             strings.TrimSpace(record["job_url"]),
		ExperienceCode:     ns(record["experience_code"]),
		EmploymentTypeCode: ns(record["employment_type_code"]),
		Tags:               nsJSON(record["tags"], "tags", sid),
		CategoryCode:       ns(record["category_code"]),
		Status:             ns(record["status"]),
		PrimaryLocation:    ns(record["primary_location"]),
		Location:           nsJSON(record["location"], "location", sid),
		Remote:             nsBool(record["remote"]),
		Salary:             nsJSON(record["salary"], "salary", sid),
		PublishedDate:      ns(record["published_date"]),
		UpdatedAt:          ns(record["updated_at"]),
	}
	if v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing title/job_url/company_name: %v", record)
	}
	return v, nil
}

func Jobs_DescriptionRecruitLoader(record map[string]string) (models.JobDescription_Recruit, error) {
	id, err := parseJobIDRecruit(record["job_id"])
	if err != nil {
		return models.JobDescription_Recruit{}, err
	}
	return models.JobDescription_Recruit{
		JobId:        id,
		Description:  ns(record["description"]),
		Requirements: ns(record["requirements"]),
	}, nil
}
func GetCompanyRecruitID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_recruit WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

// Company: custom upsert, same pattern as Company_Work / Company_Rip.
func Company_Recruit(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_RecruitLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_recruit (slug, company_name, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

// Jobs: AddNewRow for jobs, workflow and search-term rows.
func Job_and_search_loader_recruit(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	uuid, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowRecruit{
		Workflow_id:      uuid,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_RECRUIT"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{}

	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyRecruitID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		value, err := JobLoaderRecruit(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_RECRUIT")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}
		if jobExisted != 0 {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_RECRUIT{
			Job_id:      value.JobID,
			Workflow_id: uuid,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_RECRUIT"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%d: %v", uuid, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		uuid, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_recruit", "job_search_term_recruit", uuid); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

// processedJobsRecruit second pass (JOB_LIFECYCLE_RECRUIT). Run after JOBS_RECRUIT.
func Jobs_LifecycleRecruit(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id, err := parseJobIDRecruit(record["job_id"])
		if err != nil {
			failed++
			log.Printf("lifecycle: %v", err)
			continue
		}
		lifecycle := models.JobLifeCycleRecruit{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%d: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

// liveRecruit-<workflow_id>_<ts>.csv (lifecycle): job_id
func Live_Recruit(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id, err := parseJobIDRecruit(record["job_id"])
		if err != nil {
			fmt.Println("live:", err)
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_recruit
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=recruit rows.
func DeadLinks_Recruit(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "recruit" {
			continue
		}
		id, err := parseJobIDRecruit(record["job_id"])
		if err != nil {
			fmt.Println("dead:", err)
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_recruit
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func Company_BrezLoader(record map[string]string) (models.COMPANY_BREZ, error) {
	v := models.COMPANY_BREZ{
		Slug:        strings.TrimSpace(record["slug"]),
		CompanyName: strings.TrimSpace(record["company_name"]),
		CompanyUrl:  record["company_url"],
		PublicUrl:   record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	return v, nil
}

func JobLoaderBrez(record map[string]string, companyID int) (models.JOBS_BREZ, error) {
	id := strings.TrimSpace(record["job_id"])
	v := models.JOBS_BREZ{
		JobID:         id,
		Slug:          strings.TrimSpace(record["slug"]),
		Title:         strings.TrimSpace(record["title"]),
		CompanyID:     companyID,
		Department:    ns(record["department"]),
		CompanyName:   strings.TrimSpace(record["company_name"]),
		JobUrl:        strings.TrimSpace(record["job_url"]),
		Location:      nsJSON(record["location"], "location", id),
		Salary:        ns(record["salary"]),
		PublishedDate: ns(record["published_date"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}

func Jobs_DescriptionBrezLoader(record map[string]string) (models.JobDescription_Brez, error) {
	id := strings.TrimSpace(record["job_id"])
	if id == "" {
		return models.JobDescription_Brez{}, fmt.Errorf("description row missing job_id")
	}
	return models.JobDescription_Brez{
		JobId:           id,
		DescriptionHtml: record["description_html"],
	}, nil
}

func GetCompanyBrezID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_brez WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

// Company: custom upsert, same pattern as Company_Work / Company_Rip.
func Company_Brez(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_BrezLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_brez (slug, company_name, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}
func Job_and_search_loader_brez(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	uuid, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowBrez{
		Workflow_id:      uuid,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_BREZ"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{}

	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyBrezID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		value, err := JobLoaderBrez(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_BREZ")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}
		if jobExisted != 0 {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_BREZ{
			Job_id:      value.JobID,
			Workflow_id: uuid,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_BREZ"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", uuid, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		uuid, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_brez", "job_search_term_brez", uuid); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Jobs_LifecycleBrez(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleBrez{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

// liveBrez-<workflow_id>_<ts>.csv (lifecycle): job_id
func Live_Brez(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_brez
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=brez rows.
func DeadLinks_Brez(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "brez" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_brez
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func Company_HomeLoader(record map[string]string) (models.COMPANY_HOME, error) {
	v := models.COMPANY_HOME{
		Slug:         strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyName:  strings.TrimSpace(record["company_name"]),
		CompanyAbout: record["company_about"],
		CompanyUrl:   record["company_url"],
		PublicUrl:    record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	return v, nil
}

func Company_Home(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_HomeLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_home (slug, company_name, company_about, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_about        = COALESCE(EXCLUDED.company_about, company_home.company_about),
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyAbout),
			ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func GetCompanyHomeID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_home WHERE slug = $1`,
		strings.ToLower(slug)).Scan(&id)
	return id, err
}

func Department_HomeLoader(record map[string]string, companyID int) (models.DEPARTMENT_HOME, error) {
	v := models.DEPARTMENT_HOME{
		Slug:           strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func Department_Home(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyHomeID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_HomeLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		// department_tree is always empty for Homerun; kept for the shared shape.
		_, err = db.Exec(`
			INSERT INTO department_home (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_home.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_home.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

func salaryHome(raw, id string) sql.NullString {
	s := strings.TrimSpace(raw)
	if s == "" {
		return sql.NullString{}
	}
	if json.Valid([]byte(s)) {
		return nsJSON(s, "salary", id)
	}
	b, err := json.Marshal(map[string]string{"text": s})
	if err != nil {
		return sql.NullString{}
	}
	return sql.NullString{String: string(b), Valid: true}
}

func remoteHome(raw string) sql.NullBool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes":
		return sql.NullBool{Bool: true, Valid: true}
	case "false", "0", "no":
		return sql.NullBool{Bool: false, Valid: true}
	}
	return sql.NullBool{}
}

func JobLoaderHome(record map[string]string, companyID int) (models.JOBS_HOME, error) {
	id := strings.TrimSpace(record["job_id"]) // case-sensitive: do NOT lowercase
	v := models.JOBS_HOME{
		JobID:          id,
		Slug:           strings.ToLower(strings.TrimSpace(record["slug"])),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		Department:     ns(record["department"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employment_type"]),
		Location:       nsJSON(record["location"], "location", id),
		Salary:         salaryHome(record["salary"], id),
		PublishedDate:  ns(record["published_date"]),
		Remote:         remoteHome(record["remote"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}

func insertDepartmentHome(db *sql.DB, companyID int, slug, name string) (sql.NullInt64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return sql.NullInt64{}, nil
	}
	var id int64
	// the no-op update is there so RETURNING gives the id on conflict too
	err := db.QueryRow(`
		INSERT INTO department_home (company_id, slug, department_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (company_id, department_name)
		DO UPDATE SET department_name = EXCLUDED.department_name
		RETURNING department_id`, companyID, ns(slug), name).Scan(&id)
	if err != nil {
		return sql.NullInt64{}, err
	}
	return sql.NullInt64{Int64: id, Valid: true}, nil
}

func Job_and_search_loader_home(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowHome{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_HOME"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{}

	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyHomeID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		// Department row is still created (as PIN does); JOBS_HOME has no department_id to store.
		if _, err := insertDepartmentHome(db, companyID, slug, record["department"]); err != nil {
			fmt.Println("failed to insert department at index", index, err)
			FailedCount++
			continue
		}

		value, err := JobLoaderHome(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_HOME")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleHome{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_HOME"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_HOME{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_HOME"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_home", "job_search_term_home", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Jobs_DescriptionHomeLoader(record map[string]string) (models.JobDescription_Home, error) {
	return models.JobDescription_Home{
		JobId:           strings.TrimSpace(record["job_id"]), // case-sensitive, matches JOBS_HOME
		DescriptionHtml: record["description_html"],
	}, nil
}

func Jobs_LifecycleHome(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleHome{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt, // when the scrape ran (from the filename)
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

// liveHomerun-<workflow_id>_<ts>.csv (lifecycle): job_id
func Live_Home(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"]) // case-sensitive: do NOT lowercase
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_home
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=homerun rows
// (homerun_lambda.py writes origin "homerun"). Matches on job_id only; job_url is ignored,
// so the board-page fallback URL the lambda uses for dead jobs doesn't matter here.
func DeadLinks_Home(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "homerun" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_home
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func nbTrue(s string) sql.NullBool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "t", "1":
		return sql.NullBool{Bool: true, Valid: true}
	}
	return sql.NullBool{}
}

func Company_PersonioLoader(record map[string]string) (models.COMPANY_PERSONIO, error) {
	v := models.COMPANY_PERSONIO{
		Slug:         strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyName:  strings.TrimSpace(record["company_name"]),
		CompanyAbout: record["company_about"],
		CompanyUrl:   record["company_url"],
		PublicUrl:    record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	if r := []rune(v.CompanyName); len(r) > 128 { // company_name is VARCHAR(128)
		v.CompanyName = string(r[:128])
	}
	return v, nil
}

func Company_Personio(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_PersonioLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_pers (slug, company_name, company_about, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_about        = COALESCE(EXCLUDED.company_about, company_pers.company_about),
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyAbout),
			ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func GetCompanyPersonioID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_pers WHERE slug = $1`,
		strings.ToLower(slug)).Scan(&id)
	return id, err
}

func Department_PersonioLoader(record map[string]string, companyID int) (models.DEPARTMENT_PERSONIO, error) {
	v := models.DEPARTMENT_PERSONIO{
		Slug:           strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func Department_Personio(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyPersonioID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_PersonioLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		// Personio has no department tree (always empty), so nsJSON just yields NULL here.
		_, err = db.Exec(`
			INSERT INTO department_pers (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_pers.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_pers.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

func JobLoaderPersonio(record map[string]string, companyID int, deptID sql.NullInt64) (models.JOBS_PERSONIO, error) {
	id := strings.TrimSpace(record["job_id"]) // Personio's numeric position id, used as-is
	v := models.JOBS_PERSONIO{
		JobID:          id,
		PostingID:      ns(record["posting_id"]),
		Slug:           strings.ToLower(strings.TrimSpace(record["slug"])),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		DepartmentID:   deptID,
		Department:     ns(record["department"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employment_type"]),
		WorkplaceType:  ns(record["workplace_type"]),
		Location:       nsJSON(record["location"], "location", id),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(record["published_date"]),
		Deadline:       ns(record["deadline"]),
		Remote:         nbTrue(record["remote"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	if r := []rune(v.CompanyName); len(r) > 128 {
		v.CompanyName = string(r[:128])
	}
	return v, nil
}

func insertDepartmentPersonio(db *sql.DB, companyID int, slug, name string) (sql.NullInt64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return sql.NullInt64{}, nil
	}
	var id int64
	// the no-op update is there so RETURNING gives the id on conflict too
	err := db.QueryRow(`
		INSERT INTO department_pers (company_id, slug, department_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (company_id, department_name)
		DO UPDATE SET department_name = EXCLUDED.department_name
		RETURNING department_id`, companyID, ns(strings.ToLower(slug)), name).Scan(&id)
	if err != nil {
		return sql.NullInt64{}, err
	}
	return sql.NullInt64{Int64: id, Valid: true}, nil
}

func Job_and_search_loader_personio(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowPersonio{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_PERS"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyPersonioID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		deptID, err := insertDepartmentPersonio(db, companyID, slug, record["department"])
		if err != nil {
			fmt.Println("failed to insert department at index", index, err)
			FailedCount++
			continue
		}

		value, err := JobLoaderPersonio(record, companyID, deptID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_PERS")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCyclePersonio{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_PERS"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_PERSONIO{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_PERS"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_pers", "job_search_term_pers", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Jobs_DescriptionPersonioLoader(record map[string]string) (models.JobDescription_Personio, error) {

	return models.JobDescription_Personio{
		JobId:           strings.TrimSpace(record["job_id"]),
		DescriptionHtml: record["description_html"],
	}, nil
}

func Jobs_LifecyclePersonio(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	_, isDead := records[0]["origin"]
	updated, missing, failed := 0, 0, 0
	for index, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" || (isDead && strings.TrimSpace(record["origin"]) != "personio") {
			continue
		}
		var res sql.Result
		if isDead {
			// first_seen_closed_at is set once and kept on repeat dead reports
			res, err = db.Exec(`
				UPDATE job_lifecycle_pers SET
					job_state            = FALSE,
					first_seen_closed_at = COALESCE(first_seen_closed_at, NOW())
				WHERE job_id = $1`, id)
		} else {
			res, err = db.Exec(`
				UPDATE job_lifecycle_pers SET
					job_state            = TRUE,
					last_seen_listed_at  = NOW(),
					first_seen_closed_at = NULL
				WHERE job_id = $1`, id)
		}
		if err != nil {
			fmt.Println("lifecycle update failed at index", index, id, ErrorHandler(err, "lifecycle update"))
			failed++
			continue
		}
		if n, _ := res.RowsAffected(); n == 0 {
			missing++
			continue
		}
		updated++
	}
	log.Printf("%s %s: %d updated, %d not in lifecycle table, %d failed (dead=%v)",
		tablename, filepath, updated, missing, failed, isDead)
	return nil
}

// livePersonio-<workflow_id>_<ts>.csv (lifecycle): job_id
func Live_Personio(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_pers
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=personio rows.
func DeadLinks_Personio(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "personio" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_pers
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func nbDover(s string) sql.NullBool {
	b, err := strconv.ParseBool(strings.TrimSpace(s))
	if err != nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: b, Valid: true}
}

func Company_DoverLoader(record map[string]string) (models.COMPANY_DOVER, error) {
	v := models.COMPANY_DOVER{
		Slug:         strings.TrimSpace(record["slug"]),
		CompanyName:  strings.TrimSpace(record["company_name"]),
		CompanyAbout: record["company_about"],
		CompanyUrl:   record["company_url"],
		PublicUrl:    record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	return v, nil
}

func Company_Dover(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_DoverLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_dov (slug, company_name, company_about, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_about        = COALESCE(EXCLUDED.company_about, company_dov.company_about),
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyAbout),
			ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func GetCompanyDoverID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_dov WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

func Department_DoverLoader(record map[string]string, companyID int) (models.DEPARTMENT_DOVER, error) {
	v := models.DEPARTMENT_DOVER{
		Slug:           strings.TrimSpace(record["slug"]),
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func Department_Dover(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyDoverID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_DoverLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO department_dov (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_dov.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_dov.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

func JobLoaderDover(record map[string]string, companyID int) (models.JOBS_DOVER, error) {
	id := strings.TrimSpace(record["job_id"]) // natural Dover UUID, kept exactly as the API gave it
	v := models.JOBS_DOVER{
		JobID:          id,
		Slug:           strings.TrimSpace(record["slug"]),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		Department:     ns(record["department"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employment_type"]),
		Location:       nsJSON(record["location"], "location", id),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(record["published_date"]),
		Remote:         nbDover(record["remote"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}

func Job_and_search_loader_dover(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowDover{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_DOV"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyDoverID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		// No department step: Dover has no departments.

		value, err := JobLoaderDover(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_DOV")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleDover{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_DOV"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_DOVER{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_DOV"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_dov", "job_search_term_dov", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

// func nb(s string) sql.NullBool {
// 	if strings.EqualFold(strings.TrimSpace(s), "true") {
// 		return sql.NullBool{Bool: true, Valid: true}
// 	}
// 	return sql.NullBool{}
// }

// ---- descriptions -----------------------------------------------------------

func Jobs_DescriptionDoverLoader(record map[string]string) (models.JobDescription_Dover, error) {
	return models.JobDescription_Dover{
		JobId:           strings.TrimSpace(record["job_id"]), // same id handling as JobLoaderDover
		DescriptionHtml: record["description_html"],
	}, nil
}

func Jobs_LifecycleDover(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := strings.TrimSpace(record["job_id"]) // same id handling as JobLoaderDover
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleDover{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

// liveDover-<workflow_id>_<ts>.csv (lifecycle): job_id
func Live_Dover(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"]) // same id handling as JobLoaderDover
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_dov
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=dover rows
// (dover_lambda.py: ORIGIN = "dover").
func DeadLinks_Dover(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "dover" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_dov
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func nbGem(s string) sql.NullBool {
	b, err := strconv.ParseBool(strings.TrimSpace(s))
	if err != nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: b, Valid: true}
}

func Company_GemLoader(record map[string]string) (models.COMPANY_GEM, error) {
	v := models.COMPANY_GEM{
		Slug:         strings.TrimSpace(record["slug"]),
		CompanyName:  strings.TrimSpace(record["company_name"]),
		CompanyAbout: record["company_about"],
		CompanyUrl:   record["company_url"],
		PublicUrl:    record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	return v, nil
}

func Company_Gem(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_GemLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_gem (slug, company_name, company_about, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_about        = COALESCE(EXCLUDED.company_about, company_gem.company_about),
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyAbout),
			ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func insertDepartmentGem(db *sql.DB, companyID int, slug, name string) (sql.NullInt64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return sql.NullInt64{}, nil
	}
	var id int64
	// the no-op update is there so RETURNING gives the id on conflict too
	err := db.QueryRow(`
		INSERT INTO department_gem (company_id, slug, department_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (company_id, department_name)
		DO UPDATE SET department_name = EXCLUDED.department_name
		RETURNING department_id`, companyID, ns(slug), name).Scan(&id)
	if err != nil {
		return sql.NullInt64{}, err
	}
	return sql.NullInt64{Int64: id, Valid: true}, nil
}

func JobLoaderGem(record map[string]string, companyID int, deptID sql.NullInt64) (models.JOBS_GEM, error) {
	id := strings.TrimSpace(record["job_id"]) // natural Gem id (case-sensitive base64 or UUID), kept exactly as the API gave it
	v := models.JOBS_GEM{
		JobID:          id,
		Slug:           strings.TrimSpace(record["slug"]),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		DepartmentID:   deptID, // GEM: Gem has departments (as Pin)
		Department:     ns(record["department"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employment_type"]),
		WorkplaceType:  ns(record["workplace_type"]), // GEM: hybrid / in_office / remote (as Pin)
		Location:       nsJSON(record["location"], "location", id),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(record["published_date"]),
		Remote:         nbGem(record["remote"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}

func Job_and_search_loader_gem(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowGem{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_GEM"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyGemID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		deptID, err := insertDepartmentGem(db, companyID, slug, record["department"]) // GEM: department step (as Pin)
		if err != nil {
			fmt.Println("failed to insert department at index", index, err)
			FailedCount++
			continue
		}

		value, err := JobLoaderGem(record, companyID, deptID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_GEM")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleGem{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_GEM"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_GEM{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_GEM"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_gem", "job_search_term_gem", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}
func GetCompanyGemID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_gem WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

func Department_GemLoader(record map[string]string, companyID int) (models.DEPARTMENT_GEM, error) {
	v := models.DEPARTMENT_GEM{
		Slug:           strings.TrimSpace(record["slug"]),
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func Department_Gem(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyGemID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_GemLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO department_gem (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_gem.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_gem.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

func Jobs_DescriptionGemLoader(record map[string]string) (models.JobDescription_Gem, error) {
	return models.JobDescription_Gem{
		JobId:           strings.TrimSpace(record["job_id"]), // same id handling as JobLoaderGem
		DescriptionHtml: record["description_html"],
	}, nil
}

func Jobs_LifecycleGem(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := strings.TrimSpace(record["job_id"]) // same id handling as JobLoaderGem
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleGem{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

// liveGem-<workflow_id>_<ts>.csv (lifecycle): job_id
func Live_Gem(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_gem
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=gem rows.
func DeadLinks_Gem(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "gem" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_gem
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}
func nbJobvite(s string) sql.NullBool {
	b, err := strconv.ParseBool(strings.TrimSpace(s)) // lambda writes "True" or ""
	if err != nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: b, Valid: true}
}

func Company_JobviteLoader(record map[string]string) (models.COMPANY_JOBVITE, error) {
	v := models.COMPANY_JOBVITE{
		Slug:         strings.TrimSpace(record["slug"]),
		CompanyName:  strings.TrimSpace(record["company_name"]),
		CompanyAbout: record["company_about"],
		CompanyUrl:   record["company_url"],
		PublicUrl:    record["job_board_public_url"],
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug or company_name: %v", record)
	}
	return v, nil
}

func Company_Jobvite(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_JobviteLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_jobvite (slug, company_name, company_about, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_about        = COALESCE(EXCLUDED.company_about, company_jobvite.company_about),
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyAbout),
			ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func GetCompanyJobviteID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_jobvite WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

func Department_JobviteLoader(record map[string]string, companyID int) (models.DEPARTMENT_JOBVITE, error) {
	v := models.DEPARTMENT_JOBVITE{
		Slug:           strings.TrimSpace(record["slug"]),
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func Department_Jobvite(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyJobviteID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_JobviteLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO department_jobvite (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_jobvite.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_jobvite.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

// Jobvite has departments (unlike Dover), so jobs get a department_id like PIN does.
func insertDepartmentJobvite(db *sql.DB, companyID int, slug, name string) (sql.NullInt64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return sql.NullInt64{}, nil
	}
	var id int64
	// the no-op update is there so RETURNING gives the id on conflict too
	err := db.QueryRow(`
		INSERT INTO department_jobvite (company_id, slug, department_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (company_id, department_name)
		DO UPDATE SET department_name = EXCLUDED.department_name
		RETURNING department_id`, companyID, ns(slug), name).Scan(&id)
	if err != nil {
		return sql.NullInt64{}, err
	}
	return sql.NullInt64{Int64: id, Valid: true}, nil
}

func JobLoaderJobvite(record map[string]string, companyID int, deptID sql.NullInt64) (models.JOBS_JOBVITE, error) {
	id := strings.TrimSpace(record["job_id"]) // natural Jobvite id (oOoHAfwd), case-sensitive: kept exactly
	v := models.JOBS_JOBVITE{
		JobID:          id,
		Slug:           strings.TrimSpace(record["slug"]),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		DepartmentID:   deptID,
		Department:     ns(record["department"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employment_type"]),
		Location:       nsJSON(record["location"], "location", id),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(record["published_date"]),
		Industry:       ns(record["industry"]),
		Remote:         nbJobvite(record["remote"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}

func Job_and_search_loader_jobvite(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowJobvite{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_JOBVITE"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.TrimSpace(record["slug"])
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyJobviteID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		deptID, err := insertDepartmentJobvite(db, companyID, slug, record["department"])
		if err != nil {
			fmt.Println("failed to insert department at index", index, err)
			FailedCount++
			continue
		}

		value, err := JobLoaderJobvite(record, companyID, deptID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_JOBVITE")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleJobvite{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_JOBVITE"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_JOBVITE{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_JOBVITE"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_jobvite", "job_search_term_jobvite", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

// ---- descriptions -----------------------------------------------------------

func Jobs_DescriptionJobviteLoader(record map[string]string) (models.JobDescription_Jobvite, error) {
	return models.JobDescription_Jobvite{
		JobId:           strings.TrimSpace(record["job_id"]), // same id handling as JobLoaderJobvite
		DescriptionHtml: record["description_html"],
	}, nil
}

// ---- lifecycle (liveJobvite-<workflow_id>.csv: job_id) ----------------------

func Jobs_LifecycleJobvite(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := strings.TrimSpace(record["job_id"]) // same id handling as JobLoaderJobvite
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleJobvite{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

// liveJobvite-<workflow_id>_<ts>.csv (lifecycle): job_id
func Live_Jobvite(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"]) // same id handling as JobLoaderJobvite
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_jobvite
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=jobvite rows.
func DeadLinks_Jobvite(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "jobvite" { // ORIGIN in jobvite_lambda.py
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_jobvite
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func Company_ManatalLoader(record map[string]string) (models.COMPANY_MANATAL, error) {
	v := models.COMPANY_MANATAL{
		Slug:        strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyName: strings.TrimSpace(record["company_name"]),
		CompanyUrl:  strings.TrimSpace(record["company_url"]),
		PublicUrl:   strings.TrimSpace(record["job_board_public_url"]),
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug/company_name: %v", record)
	}
	return v, nil
}

func Company_Manatal(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_ManatalLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_mana (slug, company_name, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func GetCompanyManatalID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_mana WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

func Job_and_search_loader_manatal(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowManatal{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_MANA"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyManatalID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		value, err := JobLoaderManatal(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_MANA")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleManatal{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_MANA"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_MANATAL{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_MANA"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_mana", "job_search_term_mana", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func JobLoaderManatal(record map[string]string, companyID int) (models.JOBS_MANATAL, error) {
	// Kept as-is, never lowercased: www-board ids are case-sensitive hashes (they are
	// in the job URL); subdomain-board UUIDs already arrive lowercase from the Lambda.
	id := strings.TrimSpace(record["job_id"])
	v := models.JOBS_MANATAL{
		JobID:          id,
		Slug:           strings.ToLower(strings.TrimSpace(record["slug"])),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employment_type"]),
		Location:       nsJSON(record["location"], "location", id),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(record["published_date"]), // "2026-12-06" (www) or ISO timestamp (subdomain)
		Remote:         nbTrue(record["remote"]),     // "True" or empty; never False
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	if r := []rune(v.CompanyName); len(r) > 128 {
		v.CompanyName = string(r[:128])
	}
	return v, nil
}

func Jobs_DescriptionManatalLoader(record map[string]string) (models.JobDescription_Manatal, error) {

	return models.JobDescription_Manatal{
		JobId:           strings.TrimSpace(record["job_id"]),
		DescriptionHtml: record["description_html"],
	}, nil
}

func Jobs_LifecycleManatal(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	_, isDead := records[0]["origin"]
	updated, missing, failed := 0, 0, 0
	for index, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" || (isDead && strings.TrimSpace(record["origin"]) != "manatal") {
			continue
		}
		var res sql.Result
		if isDead {
			// first_seen_closed_at is set once and kept on repeat dead reports
			res, err = db.Exec(`
				UPDATE job_lifecycle_mana SET
					job_state            = FALSE,
					first_seen_closed_at = COALESCE(first_seen_closed_at, NOW())
				WHERE job_id = $1`, id)
		} else {
			res, err = db.Exec(`
				UPDATE job_lifecycle_mana SET
					job_state            = TRUE,
					last_seen_listed_at  = NOW(),
					first_seen_closed_at = NULL
				WHERE job_id = $1`, id)
		}
		if err != nil {
			fmt.Println("lifecycle update failed at index", index, id, ErrorHandler(err, "lifecycle update"))
			failed++
			continue
		}
		if n, _ := res.RowsAffected(); n == 0 {
			missing++
			continue
		}
		updated++
	}
	log.Printf("%s %s: %d updated, %d not in lifecycle table, %d failed (dead=%v)",
		tablename, filepath, updated, missing, failed, isDead)
	return nil
}

func Live_Manatal(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_mana
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

func DeadLinks_Manatal(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "manatal" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_mana
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func Company_Icim(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_IcimLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
            INSERT INTO company_icim (slug, company_name, job_board_public_url, board_state, job_count)
            VALUES ($1, $2, $3, $4, $5)
            ON CONFLICT (slug) DO UPDATE SET
                company_name         = EXCLUDED.company_name,
                job_board_public_url = EXCLUDED.job_board_public_url,
                board_state          = EXCLUDED.board_state,
                job_count            = EXCLUDED.job_count,
                last_scanned_at      = NOW()`,
			value.Slug, ns(value.CompanyName), ns(value.PublicUrl),
			ns(value.BoardState), value.JobCount)
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func GetCompanyIcimID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_ICIM WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

func Department_IcimLoader(record map[string]string, companyID int) (models.DEPARTMENT_ICIM, error) {
	v := models.DEPARTMENT_ICIM{
		Slug:           record["company_slug"],
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func Department_Icim(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["company_slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyIcimID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_IcimLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		// Keka has no department tree (always empty), so nsJSON just yields NULL here.
		_, err = db.Exec(`
			INSERT INTO department_icim (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_icim.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_icim.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

func Company_IcimLoader(record map[string]string) (models.COMPANY_ICIM, error) {
	v := models.COMPANY_ICIM{
		Slug:        strings.ToLower(strings.TrimSpace(record["company_slug"])),
		CompanyName: strings.TrimSpace(record["company_name"]),
		PublicUrl:   strings.TrimSpace(record["board_url"]),
		BoardState:  strings.TrimSpace(record["board_state"]),
	}
	if v.Slug == "" {
		return v, fmt.Errorf("company row missing company_slug: %v", record)
	}
	if jc := strings.TrimSpace(record["job_count"]); jc != "" {
		n, err := strconv.Atoi(jc)
		if err != nil {
			return v, fmt.Errorf("bad job_count %q for %s", jc, v.Slug)
		}
		v.JobCount = n
	}
	return v, nil
}

// ---------------------------------------------------------------- jobs

func Job_and_search_loader_icim(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilenameIcim(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowIcim{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_ICIM"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["company_slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyIcimID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		value, err := JobLoaderIcim(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_ICIM")
		if err != nil {
			fmt.Println("job insert failed", value.Slug, value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleIcim{
				Slug:             value.Slug,
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_ICIM"); err != nil {
				log.Printf("lifecycle insert failed slug=%s job=%s: %v", value.Slug, value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JobSearchTermIcim{
			Job_id:      value.JobID,
			Slug:        value.Slug,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_ICIM"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s slug=%s job=%s: %v", workflowID, value.Slug, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_icim", "job_search_term_icim", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func JobLoaderIcim(record map[string]string, companyID int) (models.JOBS_ICIM, error) {
	id := strings.TrimSpace(record["job_id"]) // iCIMS job id, unique per board only
	v := models.JOBS_ICIM{
		JobID:          id,
		Slug:           strings.ToLower(strings.TrimSpace(record["company_slug"])),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		Department:     ns(record["department"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["url"]),
		EmploymentType: ns(record["employment_type"]),
		Location:       nsJSON(record["location"], "location", id),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(record["published_date"]),
		Industry:       ns(record["industry"]),
		Remote:         nbTrue(record["remote"]),
	}
	if v.JobID == "" || v.Slug == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/company_slug/title/url/company_name: %v", record)
	}
	if r := []rune(v.CompanyName); len(r) > 128 {
		v.CompanyName = string(r[:128])
	}
	return v, nil
}

// ---------------------------------------------------------------- descriptions

func Job_Description_Icim(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Jobs_DescriptionIcimLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "description loader"))
			continue
		}
		_, err = db.Exec(`
            INSERT INTO job_description_icim (slug, job_id, description_html)
            VALUES ($1, $2, $3)
            ON CONFLICT (slug, job_id) DO UPDATE SET
                description_html = EXCLUDED.description_html`,
			value.Slug, value.JobId, value.DescriptionHtml)
		if err != nil {
			fmt.Println("failed to insert description", value.Slug, value.JobId, ErrorHandler(err, "description insert"))
			continue
		}
	}
}

func Jobs_DescriptionIcimLoader(record map[string]string) (models.JobDescription_Icim, error) {
	v := models.JobDescription_Icim{
		JobId:           strings.TrimSpace(record["job_id"]),
		Slug:            strings.ToLower(strings.TrimSpace(record["company_slug"])),
		DescriptionHtml: record["description_html"],
	}
	if v.JobId == "" || v.Slug == "" {
		return v, fmt.Errorf("description row missing job_id/company_slug")
	}
	return v, nil
}

func Jobs_LifecycleIcim(records []map[string]string, tablename string, filepath string) error {
	seenAt, err := fileTimeIcim(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return err
	}

	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	updated, missing, failed := 0, 0, 0
	for index, record := range records {
		id := strings.TrimSpace(record["job_id"])
		slug := strings.ToLower(strings.TrimSpace(record["company_slug"]))
		if id == "" || slug == "" {
			continue
		}
		res, err := db.Exec(`
            UPDATE job_lifecycle_icim SET
                job_state            = TRUE,
                last_seen_listed_at  = $3,
                first_seen_closed_at = NULL
            WHERE slug = $1 AND job_id = $2`, slug, id, seenAt)
		if err != nil {
			fmt.Println("lifecycle update failed at index", index, slug, id, ErrorHandler(err, "lifecycle update"))
			failed++
			continue
		}
		if n, _ := res.RowsAffected(); n == 0 {
			missing++
			continue
		}
		updated++
	}
	log.Printf("%s %s: %d updated, %d not in lifecycle table, %d failed",
		tablename, filepath, updated, missing, failed)
	return nil
}

func Company_Keka(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_KekaLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
            INSERT INTO company_kek (slug, company_name, company_url, job_board_public_url)
            VALUES ($1, $2, $3, $4)
            ON CONFLICT (slug) DO UPDATE SET
                company_name         = EXCLUDED.company_name,
                company_url          = EXCLUDED.company_url,
                job_board_public_url = EXCLUDED.job_board_public_url,
                last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func Company_KekaLoader(record map[string]string) (models.COMPANY_KEKA, error) {
	v := models.COMPANY_KEKA{
		Slug:        strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyName: strings.TrimSpace(record["company_name"]),
		CompanyUrl:  strings.TrimSpace(record["company_url"]),
		PublicUrl:   strings.TrimSpace(record["job_board_public_url"]),
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug/company_name: %v", record)
	}
	return v, nil
}

func GetCompanyKekaID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_kek WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

func Department_Keka(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyKekaID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_KekaLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		// Keka has no department tree (always empty), so nsJSON just yields NULL here.
		_, err = db.Exec(`
			INSERT INTO department_kek (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_kek.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_kek.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

func Department_KekaLoader(record map[string]string, companyID int) (models.DEPARTMENT_KEKA, error) {
	v := models.DEPARTMENT_KEKA{
		Slug:           strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func insertDepartmentKeka(db *sql.DB, companyID int, slug string, name string) (sql.NullInt64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return sql.NullInt64{}, nil
	}
	var id int64
	err := db.QueryRow(`
		INSERT INTO department_kek (company_id, slug, department_name)
		VALUES ($1, $2, $3)
		ON CONFLICT (company_id, department_name) DO UPDATE SET
			slug = COALESCE(department_kek.slug, EXCLUDED.slug)
		RETURNING department_id`, companyID, ns(slug), name).Scan(&id)
	if err != nil {
		return sql.NullInt64{}, err
	}
	return sql.NullInt64{Int64: id, Valid: true}, nil
}

func Job_and_search_loader_keka(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowKeka{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_KEK"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyKekaID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		deptID, err := insertDepartmentKeka(db, companyID, slug, record["department"])
		if err != nil {
			fmt.Println("failed to insert department at index", index, err)
			FailedCount++
			continue
		}

		value, err := JobLoaderKeka(record, companyID, deptID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_KEK")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleKeka{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_KEK"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_KEKA{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_KEK"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_kek", "job_search_term_kek", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func JobLoaderKeka(record map[string]string, companyID int, deptID sql.NullInt64) (models.JOBS_KEKA, error) {
	id := strings.TrimSpace(record["job_id"]) // Keka's numeric job id, used as-is
	v := models.JOBS_KEKA{
		JobID:          id,
		Slug:           strings.ToLower(strings.TrimSpace(record["slug"])),
		Title:          strings.TrimSpace(record["title"]),
		CompanyID:      companyID,
		DepartmentID:   deptID,
		Department:     ns(record["department"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employment_type"]),
		Experience:     ns(record["experience"]),
		Location:       nsJSON(record["location"], "location", id),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(record["published_date"]),
		JobNumber:      ns(record["job_number"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	if r := []rune(v.CompanyName); len(r) > 128 {
		v.CompanyName = string(r[:128])
	}
	return v, nil
}

func Jobs_Description_Keka(records []map[string]string, filepath string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	failed := 0
	for index, record := range records {
		value, err := Jobs_DescriptionKekaLoader(record)
		if err != nil {
			fmt.Println("description not saved at index", index, ErrorHandler(err, "description loader"))
			failed++
			continue
		}
		if _, err := db.Exec(`
            INSERT INTO job_description_kek (job_id, description_html)
            VALUES ($1, $2)
            ON CONFLICT (job_id) DO UPDATE SET description_html = EXCLUDED.description_html`,
			value.JobId, value.DescriptionHtml); err != nil {
			fmt.Println("description insert failed", value.JobId, ErrorHandler(err, "description insert"))
			failed++
		}
	}
	log.Printf("%s: %d descriptions, %d failed", filepath, len(records), failed)
}

func Jobs_DescriptionKekaLoader(record map[string]string) (models.JobDescription_Keka, error) {
	v := models.JobDescription_Keka{
		JobId:           strings.TrimSpace(record["job_id"]),
		DescriptionHtml: record["description_html"],
	}
	if v.JobId == "" || strings.TrimSpace(v.DescriptionHtml) == "" {
		return v, fmt.Errorf("description row missing job_id/description_html")
	}
	return v, nil
}

func Jobs_LifecycleKeka(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	_, isDead := records[0]["origin"]
	updated, missing, failed := 0, 0, 0
	for index, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		var res sql.Result
		if isDead {
			// first_seen_closed_at is set once and kept on repeat dead reports
			res, err = db.Exec(`
                UPDATE job_lifecycle_kek SET
                    job_state            = FALSE,
                    first_seen_closed_at = COALESCE(first_seen_closed_at, NOW())
                WHERE job_id = $1`, id)
		} else {
			res, err = db.Exec(`
                UPDATE job_lifecycle_kek SET
                    job_state            = TRUE,
                    last_seen_listed_at  = NOW(),
                    first_seen_closed_at = NULL
                WHERE job_id = $1`, id)
		}
		if err != nil {
			fmt.Println("lifecycle update failed at index", index, id, ErrorHandler(err, "lifecycle update"))
			failed++
			continue
		}
		if n, _ := res.RowsAffected(); n == 0 {
			missing++
			continue
		}
		updated++
	}
	log.Printf("%s %s: %d updated, %d not in lifecycle table, %d failed (dead=%v)",
		tablename, filepath, updated, missing, failed, isDead)
	return nil
}

func Live_Keka(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
            UPDATE job_lifecycle_kek
            SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
            WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=keka rows.
func DeadLinks_Keka(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {

		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
            UPDATE job_lifecycle_kek
            SET job_state = FALSE,
                first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
            WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func Company_HrmLoader(record map[string]string) (models.COMPANY_HRM, error) {
	v := models.COMPANY_HRM{
		Slug:        strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyName: strings.TrimSpace(record["company_name"]),
		CompanyUrl:  strings.TrimSpace(record["company_url"]),
		PublicUrl:   strings.TrimSpace(record["job_board_public_url"]),
	}
	if v.Slug == "" || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing slug/company_name: %v", record)
	}
	if r := []rune(v.CompanyName); len(r) > 128 {
		v.CompanyName = string(r[:128])
	}
	return v, nil
}

func Company_Hrm(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_HrmLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_hrm (slug, company_name, company_url, job_board_public_url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (slug) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				company_url          = EXCLUDED.company_url,
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func GetCompanyHrmID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_hrm WHERE slug = $1`,
		strings.ToLower(strings.TrimSpace(slug))).Scan(&id)
	return id, err
}

func Department_HRMLoader(record map[string]string, companyID int) (models.DEPARTMENT_HRM, error) {
	v := models.DEPARTMENT_HRM{
		Slug:           record["slug"],
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func Department_HRM(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyHrmID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_HRMLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		// Keka has no department tree (always empty), so nsJSON just yields NULL here.
		_, err = db.Exec(`
			INSERT INTO department_hrm (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_hrm.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_hrm.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

func JobLoaderHrm(record map[string]string, companyID int) (models.JOBS_HRM, error) {
	id := strings.ToLower(strings.TrimSpace(record["job_id"])) // ClearCompany GUID
	v := models.JOBS_HRM{
		JobID:         id,
		Slug:          strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyID:     companyID,
		Title:         strings.TrimSpace(record["title"]),
		CompanyName:   strings.TrimSpace(record["company_name"]),
		Department:    ns(record["department"]),
		JobUrl:        strings.TrimSpace(record["job_url"]),
		Location:      nsJSON(record["location"], "location", id),
		PublishedDate: ns(record["published_date"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	if r := []rune(v.CompanyName); len(r) > 128 {
		v.CompanyName = string(r[:128])
	}
	return v, nil
}

func Job_and_search_loader_hrm(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowHrm{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_HRM"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanyHrmID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		value, err := JobLoaderHrm(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_HRM")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleHrm{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_HRM"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_HRM{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_HRM"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_hrm", "job_search_term_hrm", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Jobs_DescriptionHrmLoader(record map[string]string) (models.JobDescription_Hrm, error) {
	return models.JobDescription_Hrm{
		JobId:           strings.ToLower(strings.TrimSpace(record["job_id"])),
		DescriptionHtml: record["description_html"],
	}, nil
}

func Job_Description_Hrm(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Jobs_DescriptionHrmLoader(record)
		if err != nil || value.JobId == "" {
			continue
		}
		if _, err := db.Exec(`
			INSERT INTO job_description_hrm (job_id, description_html)
			VALUES ($1, $2)
			ON CONFLICT (job_id) DO UPDATE SET description_html = EXCLUDED.description_html`,
			value.JobId, ns(value.DescriptionHtml)); err != nil {
			fmt.Println("description insert failed", value.JobId, ErrorHandler(err, "description insert"))
		}
	}
}

func Jobs_LifecycleHrm(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	_, isDead := records[0]["origin"]
	updated, missing, failed := 0, 0, 0
	for index, record := range records {
		id := strings.ToLower(strings.TrimSpace(record["job_id"]))
		if id == "" {
			continue
		}
		var res sql.Result
		if isDead {
			// first_seen_closed_at is set once and kept on repeat dead reports
			res, err = db.Exec(`
				UPDATE job_lifecycle_hrm SET
					job_state            = FALSE,
					first_seen_closed_at = COALESCE(first_seen_closed_at, NOW())
				WHERE job_id = $1`, id)
		} else {
			res, err = db.Exec(`
				UPDATE job_lifecycle_hrm SET
					job_state            = TRUE,
					last_seen_listed_at  = NOW(),
					first_seen_closed_at = NULL
				WHERE job_id = $1`, id)
		}
		if err != nil {
			fmt.Println("lifecycle update failed at index", index, id, ErrorHandler(err, "lifecycle update"))
			failed++
			continue
		}
		if n, _ := res.RowsAffected(); n == 0 {
			missing++
			continue
		}
		updated++
	}
	log.Printf("%s %s: %d updated, %d not in lifecycle table, %d failed (dead=%v)",
		tablename, filepath, updated, missing, failed, isDead)
	return nil
}

// liveHrm-<workflow_id>_<ts>.csv (lifecycle): job_id
func Live_Hrm(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.ToLower(strings.TrimSpace(record["job_id"]))
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_hrm
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=hrmdirect rows.
func DeadLinks_Hrm(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {

		id := strings.ToLower(strings.TrimSpace(record["job_id"]))
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_hrm
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func Company_SF(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_SFLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
            INSERT INTO company_sf (slug, company_name, company_url, job_board_public_url)
            VALUES ($1, $2, $3, $4)
            ON CONFLICT (slug) DO UPDATE SET
                company_name         = EXCLUDED.company_name,
                company_url          = EXCLUDED.company_url,
                job_board_public_url = EXCLUDED.job_board_public_url,
                last_scanned_at      = NOW()`,
			value.Slug, value.CompanyName, ns(value.CompanyUrl), ns(value.PublicUrl))
		if err != nil {
			fmt.Println("failed to insert company", value.Slug, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func Company_SFLoader(record map[string]string) (models.COMPANY_SF, error) {
	v := models.COMPANY_SF{
		Slug:        strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyName: strings.TrimSpace(record["company_name"]),
		CompanyUrl:  strings.TrimSpace(record["company_url"]),
		PublicUrl:   strings.TrimSpace(record["job_board_public_url"]),
	}
	if v.Slug == "" {
		return v, fmt.Errorf("company row missing slug: %v", record)
	}
	if v.CompanyName == "" {
		v.CompanyName = v.Slug // the Lambda falls back to the host too
	}
	if r := []rune(v.CompanyName); len(r) > 128 {
		v.CompanyName = string(r[:128])
	}
	return v, nil
}

func GetCompanySFID(db *sql.DB, slug string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_sf WHERE slug = $1`, slug).Scan(&id)
	return id, err
}

func Department_SfLoader(record map[string]string, companyID int) (models.DEPARTMENT_SF, error) {
	v := models.DEPARTMENT_SF{
		Slug:           record["slug"],
		CompanyID:      companyID,
		DepartmentName: strings.TrimSpace(record["department_name"]),
		DepartmentTree: record["department_tree"],
	}
	if v.DepartmentName == "" {
		return v, fmt.Errorf("department row missing department_name: %v", record)
	}
	return v, nil
}

func Department_SF(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	companyIDs := map[string]int{}
	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanySFID(db, slug)
			if err != nil {
				fmt.Println("could not find company for department at index", index, slug, err)
				continue
			}
			companyIDs[slug] = companyID
		}
		value, err := Department_SfLoader(record, companyID)
		if err != nil {
			fmt.Println(ErrorHandler(err, "department loader"))
			continue
		}
		// Keka has no department tree (always empty), so nsJSON just yields NULL here.
		_, err = db.Exec(`
			INSERT INTO department_sf (company_id, slug, department_name, department_tree)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id, department_name) DO UPDATE SET
				slug            = COALESCE(department_sf.slug, EXCLUDED.slug),
				department_tree = COALESCE(EXCLUDED.department_tree, department_sf.department_tree)`,
			value.CompanyID, ns(value.Slug), value.DepartmentName,
			nsJSON(value.DepartmentTree, "department_tree", value.DepartmentName))
		if err != nil {
			fmt.Println("failed to insert department", value.DepartmentName, ErrorHandler(err, "department insert"))
		}
	}
}

// processedJobsSF-<workflow_id>.csv:
// job_id, slug, title, company_name, department, job_url, employment_type,
// experience (unused), location, salary, published_date
func Job_and_search_loader_sf(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowSF{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_SF"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{} // one board per file usually: avoid a lookup per row

	for index, record := range records {
		slug := strings.ToLower(strings.TrimSpace(record["slug"]))
		companyID, ok := companyIDs[slug]
		if !ok {
			companyID, err = GetCompanySFID(db, slug)
			if err != nil {
				fmt.Println("could not find companyId at index", index, slug, err)
				FailedCount++
				continue
			}
			companyIDs[slug] = companyID
		}

		value, err := JobLoaderSF(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_SF")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleSF{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_SF"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		JobSearchWorkflow := models.JOB_SEARCH_TERM_SF{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(JobSearchWorkflow, "JOB_SEARCH_TERM_SF"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_sf", "job_search_term_sf", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func JobLoaderSF(record map[string]string, companyID int) (models.JOBS_SF, error) {
	id := strings.TrimSpace(record["job_id"]) // CSB numeric job id from the job URL, used as-is
	v := models.JOBS_SF{
		JobID:          id,
		Slug:           strings.ToLower(strings.TrimSpace(record["slug"])),
		CompanyID:      companyID,
		Title:          strings.TrimSpace(record["title"]),
		CompanyName:    strings.TrimSpace(record["company_name"]),
		Department:     ns(record["department"]),
		JobUrl:         strings.TrimSpace(record["job_url"]),
		EmploymentType: ns(record["employment_type"]),
		Location:       nsJSON(record["location"], "location", id),
		Salary:         nsJSON(record["salary"], "salary", id),
		PublishedDate:  ns(record["published_date"]),
	}
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	if r := []rune(v.CompanyName); len(r) > 128 {
		v.CompanyName = string(r[:128])
	}
	return v, nil
}

// jobDescriptionSF-<workflow_id>.csv: job_id, description_html
func JobDescription_SF(records []map[string]string, filepath string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	saved, failed := 0, 0
	for index, record := range records {
		value, err := Jobs_DescriptionSFLoader(record)
		if err != nil {
			fmt.Println("description not saved at index", index, ErrorHandler(err, "description loader"))
			failed++
			continue
		}
		if _, err := db.Exec(`
            INSERT INTO job_description_sf (job_id, description_html)
            VALUES ($1, $2)
            ON CONFLICT (job_id) DO UPDATE SET
                description_html = EXCLUDED.description_html`,
			value.JobId, value.DescriptionHtml); err != nil {
			fmt.Println("description insert failed", value.JobId, ErrorHandler(err, "description insert"))
			failed++
			continue
		}
		saved++
	}
	log.Printf("%s: %d descriptions saved, %d failed", filepath, saved, failed)
}

func Jobs_DescriptionSFLoader(record map[string]string) (models.JobDescription_SF, error) {
	v := models.JobDescription_SF{
		JobId:           strings.TrimSpace(record["job_id"]),
		DescriptionHtml: record["description_html"],
	}
	if v.JobId == "" || strings.TrimSpace(v.DescriptionHtml) == "" {
		return v, fmt.Errorf("description row missing job_id/description_html")
	}
	return v, nil
}

func Jobs_LifecycleSF(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	_, isDead := records[0]["origin"]
	updated, missing, failed := 0, 0, 0
	for index, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		var res sql.Result
		if isDead {
			// first_seen_closed_at is set once and kept on repeat dead reports
			res, err = db.Exec(`
                UPDATE job_lifecycle_sf SET
                    job_state            = FALSE,
                    first_seen_closed_at = COALESCE(first_seen_closed_at, NOW())
                WHERE job_id = $1`, id)
		} else {
			res, err = db.Exec(`
                UPDATE job_lifecycle_sf SET
                    job_state            = TRUE,
                    last_seen_listed_at  = NOW(),
                    first_seen_closed_at = NULL
                WHERE job_id = $1`, id)
		}
		if err != nil {
			fmt.Println("lifecycle update failed at index", index, id, ErrorHandler(err, "lifecycle update"))
			failed++
			continue
		}
		if n, _ := res.RowsAffected(); n == 0 {
			missing++
			continue
		}
		updated++
	}
	log.Printf("%s %s: %d updated, %d not in lifecycle table, %d failed (dead=%v)",
		tablename, filepath, updated, missing, failed, isDead)
	return nil
}

// liveSF-<workflow_id>_<ts>.csv (lifecycle): job_id
func Live_SF(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
            UPDATE job_lifecycle_sf
            SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
            WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

// deadlinks-<workflow_id>_<ts>.csv (shared across ATSs): only acts on origin=successfactors rows.
func DeadLinks_SF(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {

		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
            UPDATE job_lifecycle_sf
            SET job_state = FALSE,
                first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
            WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func Company_Cvlib(records []map[string]string, tablename string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_CvlibLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_cvlib (company_id, company_name, account_type, job_board_public_url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id) DO UPDATE SET
				company_name         = EXCLUDED.company_name,
				account_type         = COALESCE(EXCLUDED.account_type, company_cvlib.account_type),
				job_board_public_url = EXCLUDED.job_board_public_url,
				last_scanned_at      = NOW()`,
			value.CompanyID, value.CompanyName, value.AccountType, value.PublicUrl)
		if err != nil {
			fmt.Println("failed to insert company", value.CompanyID, ErrorHandler(err, "company insert"))
			continue
		}
	}
}

func Job_and_search_loader_cvlib(records []map[string]string, tablename string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowCvlib{
		Workflow_id:      workflowID,
		Search_term_id:   intCvlib(records[0]["search_term_id"]), // one search term per file
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_CVLIB"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	rows := expandCvlib(records)

	for index, record := range rows {
		value, err := JobLoaderCvlib(record)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		// an existing job is skipped, so the first search term stays
		jobExisted, err := AddNewRow(value, "JOBS_CVLIB")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleCvlib{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_CVLIB"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
		}

		link := models.JOB_SEARCH_TERM_CVLIB{
			Job_id:        value.JobID,
			Workflow_id:   workflowID,
			Is_new_job:    jobExisted == 0,
			Match_quality: matchQualityCvlib(record),
		}
		if _, err = AddNewRow(link, "JOB_SEARCH_TERM_CVLIB"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d csv rows, %d jobs, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), len(rows), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_cvlib", "job_search_term_cvlib", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Job_Descriptions_Cvlib(records []map[string]string, tablename string) {
	for _, record := range expandCvlib(records) {
		value := models.JOB_DESCRIPTIONS_CVLIB{
			JobID:              strings.TrimSpace(record["id"]),
			DescriptionSnippet: strings.TrimSpace(record["description"]),
		}
		if value.JobID == "" || value.DescriptionSnippet == "" {
			continue
		}
		if _, err := AddNewRow(value, tablename); err != nil {
			log.Printf("description insert failed job=%s: %v", value.JobID, err)
		}
	}
}

func Jobs_LifecycleCvlib(records []map[string]string, tablename string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}

	created, existed, failed := 0, 0, 0
	for _, record := range expandCvlib(records) {
		id := strings.TrimSpace(record["id"])
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleCvlib{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
}

// ---------------------------------------------------------------- csv row -> model

func Company_CvlibLoader(record map[string]string) (models.COMPANY_CVLIB, error) {
	id := intCvlib(record["account.id"])
	name := strings.TrimSpace(record["account.name"])
	if !id.Valid || name == "" {
		return models.COMPANY_CVLIB{}, fmt.Errorf("job %s has no account.id or account.name", record["id"])
	}
	return models.COMPANY_CVLIB{
		CompanyID:   int(id.Int64),
		CompanyName: name,
		AccountType: textCvlib(record["account.type"]),
		PublicUrl:   textCvlib(fmt.Sprintf("https://www.cv-library.co.uk/list-jobs/%d/%s", id.Int64, urlSlugCvlib(name))),
	}, nil
}

func JobLoaderCvlib(record map[string]string) (models.JOBS_CVLIB, error) {
	id := strings.TrimSpace(record["id"])
	title := strings.TrimSpace(record["title"])
	signature := strings.TrimSpace(record["job_signature"])
	if id == "" || title == "" || signature == "" {
		return models.JOBS_CVLIB{}, fmt.Errorf("missing id, title or job_signature (id=%q)", id)
	}
	company, err := Company_CvlibLoader(record)
	if err != nil {
		return models.JOBS_CVLIB{}, err
	}
	fromHome := strings.Contains(record["category"], "Work From Home")

	return models.JOBS_CVLIB{
		JobID:          id,
		JobSignature:   signature,
		Title:          title,
		CompanyID:      company.CompanyID,
		CompanyName:    company.CompanyName,
		Location:       locationCvlib(record),
		JobUrl:         fmt.Sprintf("https://www.cv-library.co.uk/job/%s/%s", id, urlSlugCvlib(title)),
		Department:     departmentCvlib(record["category_paths"]),
		EmploymentType: textCvlib(record["contract"]),
		Salary:         salaryCvlib(record),
		Applications:   intCvlib(record["applications"]),
		Flags:          listCvlib(record["flags"]),
		SearchTerm:     textCvlib(record["search_term"]),
		PublishedDate:  textCvlib(record["posted"]),
		Remote:         sql.NullBool{Bool: true, Valid: fromHome},
	}, nil
}

// ---------------------------------------------------------------- CV-Library fields

// expandCvlib gives one row per job id. CV-Library returns an advert once and lists
// its copies in other towns, each with its own id, in group.locations.
func expandCvlib(records []map[string]string) []map[string]string {
	seen := map[string]bool{}
	var out []map[string]string
	for _, record := range records {
		if !seen[record["id"]] {
			seen[record["id"]] = true
			out = append(out, record)
		}
	}

	for _, record := range records {
		raw := strings.TrimSpace(record["group.locations"])
		if raw == "" {
			continue
		}
		if !strings.HasPrefix(raw, "[") {
			raw = "[" + raw + "]"
		}
		var copies []struct {
			ID           string   `json:"id"`
			Flags        []string `json:"flags"`
			City         string   `json:"city"`
			County       string   `json:"county"`
			LocationName string   `json:"location_name"`
		}
		if err := json.Unmarshal([]byte(raw), &copies); err != nil {
			log.Printf("bad group.locations job=%s: %v", record["id"], err)
			continue
		}
		for _, c := range copies {
			if c.ID == "" || seen[c.ID] {
				continue
			}
			seen[c.ID] = true
			row := map[string]string{}
			for k, v := range record {
				// location and match quality belong to the main copy's town
				if !strings.HasPrefix(k, "location.") && !strings.HasPrefix(k, "match_quality.") {
					row[k] = v
				}
			}
			row["id"] = c.ID
			row["applications"] = ""
			row["flags"] = strings.Join(c.Flags, ",")
			row["location.display_name"] = c.LocationName
			row["location.city"] = c.City
			row["location.county"] = c.County
			out = append(out, row)
		}
	}
	return out
}

func locationCvlib(record map[string]string) sql.NullString {
	m := map[string]any{}
	for key, col := range map[string]string{
		"name": "location.display_name", "city": "location.city",
		"county": "location.county", "state": "location.state",
	} {
		if v := strings.TrimSpace(record[col]); v != "" {
			m[key] = v
		}
	}
	return jsonCvlib(m)
}

func salaryCvlib(record map[string]string) sql.NullString {
	m := map[string]any{}
	for _, key := range []string{"min", "max", "annual_min", "annual_max"} {
		if f, err := strconv.ParseFloat(record["salary."+key], 64); err == nil {
			m[key] = f
		}
	}
	if len(m) > 0 {
		m["currency"] = record["salary.currency"]
		m["period"] = record["salary.period"]
	}
	return jsonCvlib(m)
}

// matchQualityCvlib rebuilds the nested JSON from the match_quality.* columns.
func matchQualityCvlib(record map[string]string) sql.NullString {
	root := map[string]any{}
	for col, raw := range record {
		path, ok := strings.CutPrefix(col, "match_quality.")
		if !ok || raw == "" {
			continue
		}
		parts := strings.Split(path, ".")
		last := len(parts) - 1
		node := root
		for _, part := range parts[:last] {
			if _, ok := node[part].(map[string]any); !ok {
				node[part] = map[string]any{}
			}
			node = node[part].(map[string]any)
		}
		node[parts[last]] = raw
		if f, err := strconv.ParseFloat(raw, 64); err == nil && parts[last] == "score" {
			node[parts[last]] = f
		} else if parts[last] == "matched" {
			node[parts[last]] = strings.EqualFold(raw, "true")
		}
	}
	return jsonCvlib(root)
}

// departmentCvlib: "it/ai_engineer, it, engineering/..." -> "IT"
func departmentCvlib(paths string) sql.NullString {
	main, _, _ := strings.Cut(paths, ",")
	main, _, _ = strings.Cut(strings.TrimSpace(main), "/")
	if main == "it" || main == "hr" {
		return textCvlib(strings.ToUpper(main))
	}
	words := strings.Fields(strings.ReplaceAll(main, "_", " "))
	for i, w := range words {
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return textCvlib(strings.Join(words, " "))
}

// ---------------------------------------------------------------- blank -> NULL

func textCvlib(s string) sql.NullString {
	s = strings.TrimSpace(s)
	return sql.NullString{String: s, Valid: s != ""}
}

func intCvlib(s string) sql.NullInt64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return sql.NullInt64{Int64: int64(f), Valid: err == nil}
}

func listCvlib(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func jsonCvlib(m map[string]any) sql.NullString {
	b, err := json.Marshal(m)
	return sql.NullString{String: string(b), Valid: err == nil && len(m) > 0}
}

var nonAlnumCvlib = regexp.MustCompile(`[^A-Za-z0-9]+`)

func urlSlugCvlib(s string) string {
	return strings.Trim(nonAlnumCvlib.ReplaceAllString(s, "-"), "-")
}

// LoadAdzu returns handled=false when tablename is not one of the ADZU tables.
func LoadAdzu(records []map[string]string, tablename string, filepath string) (handled bool, err error) {
	if len(records) == 0 {
		return false, nil
	}
	switch tablename {
	case "COMPANY_ADZU":
		return true, Company_Adzu(records)
	case "JOBS_ADZU":
		return true, Job_and_search_loader_adzu(records, filepath)
	case "JOB_LIFECYCLE_ADZU":
		return true, Jobs_LifecycleAdzu(records, tablename, filepath)
	}
	return false, nil
}

// ---------- companies ----------

func Company_Adzu(records []map[string]string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	seen := map[string]bool{}
	failed := 0
	for index, record := range records {
		value, err := Company_AdzuLoader(record)
		if err != nil {
			fmt.Println("company not saved at index", index, ErrorHandler(err, "company loader"))
			failed++
			continue
		}
		// Blank values never overwrite something we already have.
		_, err = db.Exec(`
			INSERT INTO company_adzu
				(company_name, adzuna_company, company_slug, company_jobs, company_reviews, employer_url)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (lower(company_name)) DO UPDATE SET
				adzuna_company  = COALESCE(EXCLUDED.adzuna_company,  company_adzu.adzuna_company),
				company_slug    = COALESCE(EXCLUDED.company_slug,    company_adzu.company_slug),
				company_jobs    = COALESCE(EXCLUDED.company_jobs,    company_adzu.company_jobs),
				company_reviews = COALESCE(EXCLUDED.company_reviews, company_adzu.company_reviews),
				employer_url    = COALESCE(EXCLUDED.employer_url,    company_adzu.employer_url)`,
			value.CompanyName, value.AdzunaCompany, value.CompanySlug,
			value.CompanyJobs, value.CompanyReviews, value.EmployerUrl)
		if err != nil {
			fmt.Println("failed to insert company", value.CompanyName, ErrorHandler(err, "company insert"))
			failed++
			continue
		}
		seen[strings.ToLower(value.CompanyName)] = true
	}
	log.Printf("COMPANY_ADZU: %d companies saved, %d rows failed", len(seen), failed)
	return nil
}

func Company_AdzuLoader(record map[string]string) (models.COMPANY_ADZU, error) {
	var c models.COMPANY_ADZU
	c.CompanyName = adzuField(record, "company_name")
	if c.CompanyName == "" {
		return c, fmt.Errorf("company_name is empty")
	}
	var err error
	if c.CompanyJobs, err = adzuNullInt(record, "company_jobs"); err != nil {
		return c, err
	}
	if c.CompanyReviews, err = adzuNullInt(record, "company_reviews"); err != nil {
		return c, err
	}
	c.AdzunaCompany = adzuNullText(adzuField(record, "adzuna_company"))
	c.CompanySlug = adzuNullText(adzuField(record, "company_slug"))
	c.EmployerUrl = adzuNullText(adzuField(record, "employer_url"))
	return c, nil
}

func GetCompanyAdzuID(db *sql.DB, companyName string) (int, error) {
	var id int
	err := db.QueryRow(`SELECT company_id FROM company_adzu WHERE lower(company_name) = lower($1)`,
		companyName).Scan(&id)
	return id, err
}

// ---------- jobs + search workflow ----------

func Job_and_search_loader_adzu(records []map[string]string, filepath string) error {
	searchTerm, err := adzuSearchTerm(records)
	if err != nil {
		return err
	}

	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowAdzu{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Search_term:      searchTerm,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_ADZU"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0
	companyIDs := map[string]int{}

	for index, record := range records {
		companyName := adzuField(record, "company_name")
		companyKey := strings.ToLower(companyName)
		companyID, ok := companyIDs[companyKey]
		if !ok {
			companyID, err = GetCompanyAdzuID(db, companyName)
			if err != nil {
				fmt.Println("could not find companyId at index", index, companyName, err)
				FailedCount++
				continue
			}
			companyIDs[companyKey] = companyID
		}

		value, err := JobLoaderAdzu(record, companyID)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}
		isTopMatch, err := adzuBool(record, "is_top_match")
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_ADZU")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleAdzu{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_ADZU"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
			if err := refreshJobAdzu(db, value, timestamp); err != nil {
				log.Printf("refresh failed job=%s: %v", value.JobID, err)
			}
		}

		link := models.JOB_SEARCH_TERM_ADZU{
			Job_id:       value.JobID,
			Workflow_id:  workflowID,
			Is_new_job:   jobExisted == 0,
			Is_top_match: isTopMatch,
		}
		if _, err = AddNewRow(link, "JOB_SEARCH_TERM_ADZU"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s (%s): %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, searchTerm, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_adzu", "job_search_term_adzu", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func JobLoaderAdzu(record map[string]string, companyID int) (models.JOBS_ADZU, error) {
	j := models.JOBS_ADZU{
		JobID:       adzuField(record, "job_id"),
		Title:       adzuField(record, "title"),
		CompanyID:   companyID,
		CompanyName: adzuField(record, "company_name"),
		JobUrl:      adzuField(record, "job_url"),
		Location:    adzuNullText(adzuField(record, "location")),
		Salary:      adzuNullText(salaryBadgeAdzu.ReplaceAllString(adzuField(record, "salary"), "")),
	}
	if j.JobID == "" || j.Title == "" || j.JobUrl == "" {
		return j, fmt.Errorf("job_id, title and job_url are required (job_id=%q)", j.JobID)
	}
	var err error
	if adzuField(record, "salary_estimated") != "" {
		if j.SalaryEstimated.Bool, err = adzuBool(record, "salary_estimated"); err != nil {
			return j, err
		}
		j.SalaryEstimated.Valid = true
	}
	if j.EasyApply, err = adzuBool(record, "easy_apply"); err != nil {
		return j, err
	}
	if j.IsNew, err = adzuBool(record, "is_new"); err != nil {
		return j, err
	}
	j.ClosingSoon, err = adzuBool(record, "closing_soon")
	return j, err
}

// refreshJobAdzu updates the badges and last-seen time of a job we already have.
// Files older than the last sighting are ignored, so load order does not matter.
func refreshJobAdzu(db *sql.DB, j models.JOBS_ADZU, seenAt time.Time) error {
	res, err := db.Exec(`
		UPDATE job_lifecycle_adzu SET last_seen_listed_at = $2
		WHERE job_id = $1 AND last_seen_listed_at < $2`, j.JobID, seenAt)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return err
	}
	_, err = db.Exec(`
		UPDATE jobs_adzu SET easy_apply = $2, is_new = $3, closing_soon = $4
		WHERE job_id = $1`, j.JobID, j.EasyApply, j.IsNew, j.ClosingSoon)
	return err
}

// ---------- lifecycle ----------

func Jobs_LifecycleAdzu(records []map[string]string, tablename string, filepath string) error {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return err
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := adzuField(record, "job_id")
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleAdzu{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
	return nil
}

// ---------- helpers ----------

// Adzuna's "ABOVE AVERAGE SALARY" badge ends up at the end of the salary text.
var salaryBadgeAdzu = regexp.MustCompile(`(?i)\s*above average salary\s*$`)

// adzuField trims a CSV value. A UTF-8 BOM, if present, is stuck to the first header.
func adzuField(record map[string]string, key string) string {
	v, ok := record[key]
	if !ok {
		v = record["\ufeff"+key]
	}
	return strings.TrimSpace(v)
}

func adzuNullText(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func adzuNullInt(record map[string]string, key string) (sql.NullInt64, error) {
	s := strings.ReplaceAll(adzuField(record, key), ",", "")
	if s == "" {
		return sql.NullInt64{}, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return sql.NullInt64{}, fmt.Errorf("%s: %w", key, err)
	}
	return sql.NullInt64{Int64: n, Valid: true}, nil
}

// adzuBool reads TRUE/FALSE; blank counts as false.
func adzuBool(record map[string]string, key string) (bool, error) {
	s := adzuField(record, key)
	if s == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(s)
	if err != nil {
		return false, fmt.Errorf("%s: %w", key, err)
	}
	return b, nil
}

// adzuSearchTerm: a workflow row holds one term, so a file must contain exactly one.
func adzuSearchTerm(records []map[string]string) (string, error) {
	term := adzuField(records[0], "search_term")
	if term == "" {
		return "", fmt.Errorf("search_term is empty")
	}
	for i, r := range records {
		if t := adzuField(r, "search_term"); t != term {
			return "", fmt.Errorf("file has more than one search_term: %q and %q (index %d)", term, t, i)
		}
	}
	return term, nil
}

func Company_ReedLoader(record map[string]string) (models.COMPANY_REED, error) {
	v := models.COMPANY_REED{
		CompanyName: strings.TrimSpace(record["company_name"]),
		ProfileName: ns(record["profile_name"]),
		CompanyUrl:  ns(record["company_url"]),
	}
	id, err := strconv.ParseInt(strings.TrimSpace(record["company_id"]), 10, 64)
	if err != nil || id == 0 || v.CompanyName == "" {
		return v, fmt.Errorf("company row missing company_id or company_name: %v", record)
	}
	v.CompanyID = id
	if p, err := strconv.ParseInt(strings.TrimSpace(record["profile_id"]), 10, 64); err == nil {
		v.ProfileID.Int64, v.ProfileID.Valid = p, true
	}
	return v, nil
}

func Company_Reed(records []map[string]string) {
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		value, err := Company_ReedLoader(record)
		if err != nil {
			fmt.Println(ErrorHandler(err, "company loader"))
			continue
		}
		_, err = db.Exec(`
			INSERT INTO company_reed (company_id, company_name, profile_id, profile_name, company_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (company_id) DO UPDATE SET
				company_name    = EXCLUDED.company_name,
				profile_id      = COALESCE(EXCLUDED.profile_id, company_reed.profile_id),
				profile_name    = COALESCE(EXCLUDED.profile_name, company_reed.profile_name),
				company_url     = COALESCE(EXCLUDED.company_url, company_reed.company_url),
				last_scanned_at = NOW()`,
			value.CompanyID, value.CompanyName, value.ProfileID, value.ProfileName, value.CompanyUrl)
		if err != nil {
			fmt.Println("failed to insert company", value.CompanyID, ErrorHandler(err, "company insert"))
		}
	}
}

func JobLoaderReed(record map[string]string) (models.JOBS_REED, error) {
	id := strings.TrimSpace(record["job_id"])
	v := models.JOBS_REED{
		JobID:       id,
		Title:       strings.TrimSpace(record["title"]),
		CompanyName: strings.TrimSpace(record["company_name"]),
		JobUrl:      strings.TrimSpace(record["job_url"]),
		SearchTerm:  ns(record["search_term"]),

		EmploymentType: ns(record["employment_type"]),
		ContractType:   ns(record["contract_type"]),

		Location:      nsJSON(record["location"], "location", id),
		WorkingOption: ns(record["working_option"]),
		Remote:        nb(record["remote"]),

		Salary:          ns(record["salary"]),
		SalaryMin:       ns(record["salary_min"]),
		SalaryMax:       ns(record["salary_max"]),
		SalaryYearlyMin: ns(record["salary_yearly_min"]),
		SalaryYearlyMax: ns(record["salary_yearly_max"]),
		SalaryType:      ns(record["salary_type"]),

		Sector:       ns(record["sector"]),
		ParentSector: ns(record["parent_sector"]),
		Taxonomy:     ns(record["taxonomy"]),
		Skills:       ns(record["skills"]),

		PublishedDate: ns(record["published_date"]),
		UpdatedDate:   ns(record["updated_date"]),
		ExpiryDate:    ns(record["expiry_date"]),

		IsAgency:           nb(record["is_agency"]),
		RecruiterReference: ns(record["recruiter_reference"]),
		ExternalUrl:        ns(record["external_url"]),

		IsEasyApply:           nb(record["is_easy_apply"]),
		IsPromoted:            nb(record["is_promoted"]),
		IsGraduate:            nb(record["is_graduate"]),
		UkEligibilityRequired: nb(record["uk_eligibility_required"]),

		ExtraFields: nsJSON(record["extra_fields"], "extra_fields", id),
	}
	companyID, err := strconv.ParseInt(strings.TrimSpace(record["company_id"]), 10, 64)
	if err != nil || companyID == 0 {
		return v, fmt.Errorf("job %s has no valid company_id: %q", id, record["company_id"])
	}
	v.CompanyID = companyID
	if v.JobID == "" || v.Title == "" || v.JobUrl == "" || v.CompanyName == "" {
		return v, fmt.Errorf("job row missing job_id/title/job_url/company_name: %v", record)
	}
	return v, nil
}

func Job_and_search_loader_reed(records []map[string]string, filepath string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	searchWorkflow := models.SearchWorkflowReed{
		Workflow_id:      workflowID,
		Run_at:           timestamp,
		Total_jobs_found: 0,
		Net_new_found:    0,
	}
	if _, err = AddNewRow(searchWorkflow, "SEARCH_WORKFLOW_REED"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	failed, linkFailed, duplicates := 0, 0, 0
	for index, record := range records {
		value, err := JobLoaderReed(record)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			failed++
			continue
		}

		// A missing company makes this fail on fk_jobs_company: load companyReed first.
		jobExisted, err := AddNewRow(value, "JOBS_REED")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			failed++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleReed{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_REED"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			duplicates++
		}

		link := models.JOB_SEARCH_TERM_REED{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(link, "JOB_SEARCH_TERM_REED"); err != nil {
			linkFailed++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s: %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, len(records), duplicates, failed, linkFailed)

	if err := RecountSearchWorkflow(db, "search_workflow_reed", "job_search_term_reed", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func Jobs_DescriptionReedLoader(record map[string]string) (models.JobDescription_Reed, error) {
	v := models.JobDescription_Reed{
		JobId:           strings.TrimSpace(record["job_id"]),
		DescriptionHtml: record["description_html"],
	}
	if v.JobId == "" {
		return v, fmt.Errorf("description row missing job_id")
	}
	return v, nil
}

func Live_Reed(records []map[string]string, filepath string) {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_reed
			SET job_state = TRUE, last_seen_listed_at = $2, first_seen_closed_at = NULL
			WHERE job_id = $1`, id, seenAt); err != nil {
			fmt.Println("live update failed", id, ErrorHandler(err, "live update"))
		}
	}
}

func DeadLinks_Reed(records []map[string]string, filepath string) {
	closedAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return
	}
	db, err := ConnectDb()
	if err != nil {
		fmt.Println("db conn error ")
		return
	}
	defer db.Close()

	for _, record := range records {
		if strings.TrimSpace(record["origin"]) != "reed" {
			continue
		}
		id := strings.TrimSpace(record["job_id"])
		if id == "" {
			continue
		}
		if _, err := db.Exec(`
			UPDATE job_lifecycle_reed
			SET job_state = FALSE,
			    first_seen_closed_at = COALESCE(first_seen_closed_at, $2)
			WHERE job_id = $1`, id, closedAt); err != nil {
			fmt.Println("dead update failed", id, ErrorHandler(err, "dead update"))
		}
	}
}

func Company_Total(records []map[string]string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	seen := map[int64]bool{}
	hidden, failed := 0, 0
	for index, record := range records {
		companyID, err := totalCompanyID(record)
		if err != nil {
			fmt.Println("company not saved at index", index, ErrorHandler(err, "company loader"))
			failed++
			continue
		}
		if !companyID.Valid { // hidden advertiser: nothing to save
			hidden++
			continue
		}
		if seen[companyID.Int64] {
			continue
		}

		value := Company_TotalLoader(record, companyID.Int64)
		// Blank values never overwrite something we already have.
		_, err = db.Exec(`
			INSERT INTO company_total (company_id, slug, company_name, employer_url)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (company_id) DO UPDATE SET
				slug            = COALESCE(EXCLUDED.slug,         company_total.slug),
				company_name    = EXCLUDED.company_name,
				employer_url    = COALESCE(EXCLUDED.employer_url, company_total.employer_url),
				last_scanned_at = NOW()`,
			value.CompanyID, value.Slug, value.CompanyName, value.EmployerUrl)
		if err != nil {
			fmt.Println("failed to insert company", value.CompanyName, ErrorHandler(err, "company insert"))
			failed++
			continue
		}
		seen[companyID.Int64] = true
	}
	log.Printf("COMPANY_TOTAL: %d companies saved, %d rows with no company, %d rows failed",
		len(seen), hidden, failed)
	return nil
}

func Company_TotalLoader(record map[string]string, companyID int64) models.COMPANY_TOTAL {
	employerUrl := totalField(record, "employer_url")
	return models.COMPANY_TOTAL{
		CompanyID:   companyID,
		Slug:        totalNullText(totalCompanySlug(employerUrl)),
		CompanyName: totalField(record, "company_name"),
		EmployerUrl: totalNullText(employerUrl),
	}
}

func Job_and_search_loader_total(records []map[string]string, filepath string) error {
	searchTerm, err := totalSearchTerm(records)
	if err != nil {
		return err
	}

	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	workflowID, ts, err := parseFilename(filepath)
	if err != nil {
		fmt.Println("error:", err)
		return err
	}
	timestamp, err := parseTimestamp(ts)
	if err != nil {
		fmt.Println("bad timestamp parse")
		return err
	}

	SearchWorkflow := models.SearchWorkflowTotal{
		Workflow_id: workflowID,
		Run_at:      timestamp,
		Search_term: searchTerm,
	}
	if _, err = AddNewRow(SearchWorkflow, "SEARCH_WORKFLOW_TOTAL"); err != nil {
		fmt.Println("workflow insert failed:", err)
		return err
	}

	FailedCount := 0
	LinkFailedCount := 0
	DuplicateCount := 0

	for index, record := range records {
		value, err := JobLoaderTotal(record)
		if err != nil {
			fmt.Println("record not saved at index", index, ErrorHandler(err, "loader error"))
			FailedCount++
			continue
		}

		jobExisted, err := AddNewRow(value, "JOBS_TOTAL")
		if err != nil {
			fmt.Println("job insert failed", value.JobID, ErrorHandler(err, "insert error"))
			FailedCount++
			continue
		}

		if jobExisted == 0 {
			lifecycle := models.JobLifeCycleTotal{
				JobId:            value.JobID,
				Job_state:        true,
				FirstSeenAt:      timestamp,
				LastSeenListedAt: timestamp,
			}
			if _, err := AddNewRow(lifecycle, "JOB_LIFECYCLE_TOTAL"); err != nil {
				log.Printf("lifecycle insert failed job=%s: %v", value.JobID, err)
			}
		} else {
			DuplicateCount++
			if err := refreshJobTotal(db, value, timestamp); err != nil {
				log.Printf("refresh failed job=%s: %v", value.JobID, err)
			}
		}

		link := models.JOB_SEARCH_TERM_TOTAL{
			Job_id:      value.JobID,
			Workflow_id: workflowID,
			Section:     totalNullText(totalField(record, "section")),
			Is_new_job:  jobExisted == 0,
		}
		if _, err = AddNewRow(link, "JOB_SEARCH_TERM_TOTAL"); err != nil {
			LinkFailedCount++
			log.Printf("LINK INSERT FAILED workflow=%s job=%s: %v", workflowID, value.JobID, err)
		}
	}

	log.Printf("workflow %s (%s): %d records, %d duplicates, %d failed, %d link inserts failed",
		workflowID, searchTerm, len(records), DuplicateCount, FailedCount, LinkFailedCount)

	if err := RecountSearchWorkflow(db, "search_workflow_total", "job_search_term_total", workflowID); err != nil {
		return ErrorHandler(err, "recount failed")
	}
	return nil
}

func JobLoaderTotal(record map[string]string) (models.JOBS_TOTAL, error) {
	j := models.JOBS_TOTAL{
		JobID:        totalField(record, "job_id"),
		Title:        totalField(record, "title"),
		CompanyName:  totalNullText(totalField(record, "company_name")),
		JobUrl:       totalField(record, "job_url"),
		SearchTerm:   totalNullText(totalField(record, "search_term")),
		Location:     totalNullText(totalField(record, "location")),
		Salary:       totalNullText(totalField(record, "salary")),
		Benefits:     totalNullText(totalField(record, "benefits")),
		WorkFromHome: totalNullText(totalField(record, "work_from_home")),
	}
	if j.JobID == "" || j.Title == "" || j.JobUrl == "" {
		return j, fmt.Errorf("job_id, title and job_url are required (job_id=%q)", j.JobID)
	}
	var err error
	if j.CompanyID, err = totalCompanyID(record); err != nil {
		return j, err
	}
	if j.IsFeatured, err = totalBool(record, "is_featured"); err != nil {
		return j, err
	}
	if j.IsSponsored, err = totalBool(record, "is_sponsored"); err != nil {
		return j, err
	}
	if j.DatePosted, err = totalNullTime(record, "date_posted"); err != nil {
		return j, err
	}
	if j.DateExpires, err = totalNullTime(record, "date_expires"); err != nil {
		return j, err
	}
	j.ExtraFields, err = totalExtraFields(record)
	return j, err
}
func refreshJobTotal(db *sql.DB, j models.JOBS_TOTAL, seenAt time.Time) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		UPDATE jobs_total SET
			title          = $2,
			company_id     = COALESCE($3, company_id),
			company_name   = COALESCE($4, company_name),
			job_url        = $5,
			location       = COALESCE($6, location),
			salary         = COALESCE($7, salary),
			benefits       = COALESCE($8, benefits),
			work_from_home = COALESCE($9, work_from_home),
			is_featured    = $10,
			is_sponsored   = $11,
			date_posted    = COALESCE($12, date_posted),
			date_expires   = COALESCE($13, date_expires),
			extra_fields   = COALESCE($14, extra_fields)
		WHERE job_id = $1
		  AND NOT EXISTS (
			SELECT 1 FROM job_lifecycle_total l
			WHERE l.job_id = $1 AND l.last_seen_listed_at > $15)`,
		j.JobID, j.Title, j.CompanyID, j.CompanyName, j.JobUrl, j.Location,
		j.Salary, j.Benefits, j.WorkFromHome, j.IsFeatured, j.IsSponsored,
		j.DatePosted, j.DateExpires, j.ExtraFields, seenAt)
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		UPDATE job_lifecycle_total SET
			first_seen_at       = LEAST(first_seen_at, $2),
			last_seen_listed_at = GREATEST(last_seen_listed_at, $2)
		WHERE job_id = $1`, j.JobID, seenAt)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func Jobs_LifecycleTotal(records []map[string]string, tablename string, filepath string) error {
	seenAt, err := fileTime(filepath)
	if err != nil {
		fmt.Println("bad filename timestamp", filepath, err)
		return err
	}

	created, existed, failed := 0, 0, 0
	for _, record := range records {
		id := totalField(record, "job_id")
		if id == "" {
			continue
		}
		lifecycle := models.JobLifeCycleTotal{
			JobId:            id,
			Job_state:        true,
			FirstSeenAt:      seenAt,
			LastSeenListedAt: seenAt,
		}
		res, err := AddNewRow(lifecycle, tablename)
		switch {
		case err != nil:
			failed++
			log.Printf("lifecycle insert failed job=%s: %v", id, err)
		case res != 0:
			existed++
		default:
			created++
		}
	}
	log.Printf("%s: %d created, %d already tracked, %d failed", tablename, created, existed, failed)
	return nil
}

func Job_DescriptionsTotal(records []map[string]string) error {
	db, err := ConnectDb()
	if err != nil {
		return ErrorHandler(err, "db conn error")
	}
	defer db.Close()

	saved, blank, failed := 0, 0, 0
	for _, record := range records {
		id := totalField(record, "job_id")
		description := totalField(record, "description")
		if id == "" || description == "" {
			blank++
			continue
		}
		_, err := db.Exec(`
			INSERT INTO job_descriptions_total (job_id, description)
			VALUES ($1, $2)
			ON CONFLICT (job_id) DO UPDATE SET description = EXCLUDED.description`,
			id, description)
		if err != nil {
			failed++
			log.Printf("description insert failed job=%s: %v", id, err)
			continue
		}
		saved++
	}
	log.Printf("JOB_DESCRIPTIONS_TOTAL: %d saved, %d blank, %d failed", saved, blank, failed)
	return nil
}

func totalField(record map[string]string, key string) string {
	value, ok := record[key]
	if !ok {
		value = record["\ufeff"+key] // first column of a CSV saved as utf-8-sig
	}
	return strings.TrimSpace(value)
}

func totalNullText(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

func totalBool(record map[string]string, key string) (bool, error) {
	value := totalField(record, key)
	if value == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(strings.ToLower(value))
	if err != nil {
		return false, fmt.Errorf("%s: %q is not true or false", key, value)
	}
	return b, nil
}

func totalNullTime(record map[string]string, key string) (sql.NullTime, error) {
	value := totalField(record, key)
	if value == "" {
		return sql.NullTime{}, nil
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return sql.NullTime{}, fmt.Errorf("%s: %w", key, err)
	}
	return sql.NullTime{Time: t, Valid: true}, nil
}

func totalCompanyID(record map[string]string) (sql.NullInt64, error) {
	value := totalField(record, "company_id")
	if value == "" || totalField(record, "company_name") == "" {
		return sql.NullInt64{}, nil
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return sql.NullInt64{}, fmt.Errorf("company_id: %w", err)
	}
	return sql.NullInt64{Int64: id, Valid: true}, nil
}

func totalCompanySlug(employerUrl string) string {
	u, err := url.Parse(employerUrl)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || parts[0] != "jobs" {
		return ""
	}
	return parts[1]
}

func totalSearchTerm(records []map[string]string) (string, error) {
	term := ""
	for index, record := range records {
		value := totalField(record, "search_term")
		if value == "" {
			continue
		}
		if term == "" {
			term = value
		} else if value != term {
			return "", fmt.Errorf("more than one search_term in file: %q and %q (row %d)", term, value, index)
		}
	}
	if term == "" {
		return "", fmt.Errorf("search_term is empty in every row")
	}
	return term, nil
}

// have a value. Returns NULL if none do.
func totalExtraFields(record map[string]string) (sql.NullString, error) {
	extra := map[string]any{}
	for _, key := range []string{"harmonised_id", "post_code", "source_site"} {
		if value := totalField(record, key); value != "" {
			extra[key] = value
		}
	}
	for _, key := range []string{"unified_salary", "skills", "labels", "top_labels"} {
		value := totalField(record, key)
		if value == "" {
			continue
		}
		if !json.Valid([]byte(value)) {
			return sql.NullString{}, fmt.Errorf("%s is not valid JSON", key)
		}
		extra[key] = json.RawMessage(value)
	}
	for _, key := range []string{"is_top_job", "is_highlighted", "is_anonymous", "is_partnership_job"} {
		value, err := totalBool(record, key)
		if err != nil {
			return sql.NullString{}, err
		}
		if value {
			extra[key] = true
		}
	}
	if len(extra) == 0 {
		return sql.NullString{}, nil
	}
	data, err := json.Marshal(extra)
	if err != nil {
		return sql.NullString{}, err
	}
	return totalNullText(string(data)), nil
}
