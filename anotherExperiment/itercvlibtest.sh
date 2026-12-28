#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type

    if [ "$type" = "PROCESSEDJOBSCVLIB" ]; then
        ./start insert "$file" COMPANY_CVLIB
        ./start insert "$file" JOBS_CVLIB
        ./start insert "$file" JOB_DESCRIPTIONS_CVLIB
        ./start insert "$file" JOB_LIFECYCLE_CVLIB

    elif [ "$type" = "JOBDESCRIPTIONCVLIB" ]; then
        ./start insert $file JOB_DESCRIPTIONS_CVLIB

    elif [ "$type" = "LIVECVLIB" ]; then
        ./start insert $file LIVE_CVLIB

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_CVLIB

    fi
done < <(jq -r '.[][][][]' keys_cvlib.json)