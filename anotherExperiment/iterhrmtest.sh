#!/bin/bash
# HRMDirect loader: same as the Personio script, with Hrm prefixes and _HRM tables.
# departmentHrm-*.csv is skipped on purpose (no department table).
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYHRM" ]; then
        ./start insert "$file" COMPANY_HRM
    
    elif [ "$type" = "DEPARTMENTHRM" ]; then
        ./start insert "$file" DEPARTMENT_HRM

    elif [ "$type" = "PROCESSEDJOBSHRM" ]; then
        ./start insert "$file" JOBS_HRM
        ./start insert "$file" JOB_LIFECYCLE_HRM

    elif [ "$type" = "JOBDESCRIPTIONHRM" ]; then
        ./start insert "$file" JOB_DESCRIPTIONS_HRM

    elif [ "$type" = "LIVEHRM" ]; then
        ./start insert "$file" LIVE_HRM

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert "$file" DEADLINKS_HRM

    fi
done < <(jq -r '.[][][][]' keys_hrm.json)