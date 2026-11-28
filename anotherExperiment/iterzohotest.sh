#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYZOHO" ]; then
        ./start insert $file COMPANY_ZOHO

    elif [ "$type" = "DEPARTMENTZOHO" ]; then
        ./start insert $file DEPARTMENT_ZOHO

    elif [ "$type" = "PROCESSEDJOBSZOHO" ]; then
        ./start insert $file JOBS_ZOHO
        ./start insert $file JOB_LIFECYCLE_ZOHO

    elif [ "$type" = "JOBDESCRIPTIONZOHO" ]; then
        ./start insert $file JOB_DESCRIPTIONS_ZOHO

    elif [ "$type" = "LIVEZOHO" ]; then
        ./start insert $file LIVE_ZOHO

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_ZOHO

    fi
done < <(jq -r '.[][][][]' keys_zoho.json)