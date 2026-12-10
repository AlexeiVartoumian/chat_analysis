#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYKEKA" ]; then
        ./start insert "$file" COMPANY_KEK

    elif [ "$type" = "DEPARTMENTKEKA" ]; then
        ./start insert "$file" DEPARTMENT_KEK

    elif [ "$type" = "PROCESSEDJOBSKEKA" ]; then
        ./start insert "$file" JOBS_KEK
        ./start insert "$file" JOB_LIFECYCLE_KEK

    elif [ "$type" = "JOBDESCRIPTIONKEKA" ]; then
        ./start insert "$file" JOB_DESCRIPTIONS_KEK

    elif [ "$type" = "LIVEKEKA" ]; then
        ./start insert "$file" LIVE_KEK

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert "$file" DEADLINKS_KEK

    fi
done < <(jq -r '.[][][][]' keys_kek.json)