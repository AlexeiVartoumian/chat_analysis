#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYHOMERUN" ]; then
        ./start insert $file COMPANY_HOME

    elif [ "$type" = "DEPARTMENTHOMERUN" ]; then
        ./start insert $file DEPARTMENT_HOME

    elif [ "$type" = "PROCESSEDJOBSHOMERUN" ]; then
        ./start insert $file JOBS_HOME
        ./start insert $file JOB_LIFECYCLE_HOME

    elif [ "$type" = "JOBDESCRIPTIONHOMERUN" ]; then
        ./start insert $file JOB_DESCRIPTIONS_HOME

    elif [ "$type" = "LIVEHOMEHOMERUN" ]; then
        ./start insert $file LIVE_HOME

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_HOME

    fi
done < <(jq -r '.[][][][]' keys_home.json)