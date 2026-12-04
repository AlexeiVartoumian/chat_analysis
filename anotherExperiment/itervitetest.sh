#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYJOBVITE" ]; then
        ./start insert $file COMPANY_JOBVITE

    elif [ "$type" = "DEPARTMENTJOBVITE" ]; then
        ./start insert $file DEPARTMENT_JOBVITE

    elif [ "$type" = "PROCESSEDJOBSJOBVITE" ]; then
        ./start insert $file JOBS_JOBVITE
        ./start insert $file JOB_LIFECYCLE_JOBVITE

    elif [ "$type" = "JOBDESCRIPTIONJOBVITE" ]; then
        ./start insert $file JOB_DESCRIPTIONS_JOBVITE

    elif [ "$type" = "LIVEJOBVITE" ]; then
        ./start insert $file LIVE_JOBVITE

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_JOBVITE

    fi
done < <(jq -r '.[][][][]' keys_vite.json)