#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYJAZZ" ]; then
        ./start insert $file COMPANY_JAZZ

    elif [ "$type" = "DEPARTMENTJAZZ" ]; then
        ./start insert $file DEPARTMENT_JAZZ

    elif [ "$type" = "PROCESSEDJOBSJAZZ" ]; then
        ./start insert $file JOBS_JAZZ
        ./start insert $file JOB_LIFECYCLE_JAZZ

    elif [ "$type" = "JOBDESCRIPTIONJAZZ" ]; then
        ./start insert $file JOB_DESCRIPTIONS_JAZZ

    elif [ "$type" = "LIVEJAZZ" ]; then
        ./start insert $file LIVE_JAZZ

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_JAZZ

    fi
done < <(jq -r '.[][][][]' keys_jazz.json)