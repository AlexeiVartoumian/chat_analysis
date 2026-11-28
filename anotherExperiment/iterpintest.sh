#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYPIN" ]; then
        ./start insert $file COMPANY_PIN

    elif [ "$type" = "DEPARTMENTPIN" ]; then
        ./start insert $file DEPARTMENT_PIN

    elif [ "$type" = "PROCESSEDJOBSPIN" ]; then
        ./start insert $file JOBS_PIN
        ./start insert $file JOB_LIFECYCLE_PIN

    elif [ "$type" = "JOBDESCRIPTIONPIN" ]; then
        ./start insert $file JOB_DESCRIPTIONS_PIN

    elif [ "$type" = "LIVEPIN" ]; then
        ./start insert $file LIVE_PIN

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_PIN

    fi
done < <(jq -r '.[][][][]' keys_pin.json)