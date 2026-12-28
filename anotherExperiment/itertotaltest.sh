#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type

    if [ "$type" = "PROCESSEDJOBSTOTAL" ]; then
        ./start insert "$file" COMPANY_TOTAL
        ./start insert "$file" JOBS_TOTAL
        ./start insert "$file" JOB_LIFECYCLE_TOTAL
    elif [ "$type" = "JOBDESCRIPTIONTOTAL" ]; then
        ./start insert $file JOB_DESCRIPTIONS_TOTAL

    elif [ "$type" = "LIVETOTAL" ]; then
        ./start insert $file LIVE_TOTAL

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_TOTAL

    fi
done < <(jq -r '.[][][][]' keys_total.json)