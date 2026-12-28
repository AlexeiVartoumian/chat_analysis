#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYREED" ]; then
        ./start insert $file COMPANY_REED

    elif [ "$type" = "PROCESSEDJOBSREED" ]; then
        ./start insert $file JOBS_REED
        ./start insert $file JOB_LIFECYCLE_REED

    elif [ "$type" = "JOBDESCRIPTIONREED" ]; then
        ./start insert $file JOB_DESCRIPTIONS_REED

    elif [ "$type" = "LIVEREED" ]; then
        ./start insert $file LIVE_REED

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_REED

    fi
done < <(jq -r '.[][][][]' keys_reed.json)