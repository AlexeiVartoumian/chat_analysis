#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYJOBVITE" ]; then
        ./start insert $file COMPANY_VITE

    elif [ "$type" = "DEPARTMENTJOBVITE" ]; then
        ./start insert $file DEPARTMENT_VITE

    elif [ "$type" = "PROCESSEDJOBSJOBVITE" ]; then
        ./start insert $file JOBS_VITE
        ./start insert $file JOB_LIFECYCLE_VITE

    elif [ "$type" = "JOBDESCRIPTIONJOBVITE" ]; then
        ./start insert $file JOB_DESCRIPTIONS_VITE

    elif [ "$type" = "LIVEVITE" ]; then
        ./start insert $file LIVE_VITE

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_VITE

    fi
done < <(jq -r '.[][][][]' keys_vite.json)