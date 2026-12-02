#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYPERSONIO" ]; then
        ./start insert $file COMPANY_PERS

    elif [ "$type" = "DEPARTMENTPERSONI" ]; then
        ./start insert $file DEPARTMENT_PERS

    elif [ "$type" = "PROCESSEDJOBSPERSONIO" ]; then
        ./start insert $file JOBS_PERS
        ./start insert $file JOB_LIFECYCLE_PERS

    elif [ "$type" = "JOBDESCRIPTIONPERSONIO" ]; then
        ./start insert $file JOB_DESCRIPTIONS_PERS

    elif [ "$type" = "LIVEPERSONIO" ]; then
        ./start insert $file LIVE_PERS

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_PERS

    fi
done < <(jq -r '.[][][][]' keys_pers.json)