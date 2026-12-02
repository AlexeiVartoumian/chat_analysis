#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYDOVER" ]; then
        ./start insert $file COMPANY_DOV

    elif [ "$type" = "DEPARTMENTDOV" ]; then
        ./start insert $file DEPARTMENT_DOV

    elif [ "$type" = "PROCESSEDJOBSDOVER" ]; then
        ./start insert $file JOBS_DOV
        ./start insert $file JOB_LIFECYCLE_DOV

    elif [ "$type" = "JOBDESCRIPTIONDOVER" ]; then
        ./start insert $file JOB_DESCRIPTIONS_RIP

    elif [ "$type" = "LIVEDOVER" ]; then
        ./start insert $file LIVE_DOVER

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_RIP

    fi
done < <(jq -r '.[][][][]' keys_rip.json)