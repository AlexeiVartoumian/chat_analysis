#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type

    if [ "$type" = "PROCESSEDJOBSADZU" ]; then
        ./start insert "$file" COMPANY_ADZU
        ./start insert "$file" JOBS_ADZU
        ./start insert "$file" JOB_LIFECYCLE_ADZU
    elif [ "$type" = "JOBDESCRIPTIONADZU" ]; then
        ./start insert $file JOB_DESCRIPTIONS_ADZU

    elif [ "$type" = "LIVEADZU" ]; then
        ./start insert $file LIVE_ADZU

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_ADZU

    fi
done < <(jq -r '.[][][][]' keys_adzu.json)