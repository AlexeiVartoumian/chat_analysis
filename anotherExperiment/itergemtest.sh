#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYGEM" ]; then
        ./start insert $file COMPANY_GEM

    elif [ "$type" = "DEPARTMENTGEM" ]; then
        ./start insert $file DEPARTMENT_GEM

    elif [ "$type" = "PROCESSEDJOBSGEM" ]; then
        ./start insert $file JOBS_GEM
        ./start insert $file JOB_LIFECYCLE_GEM

    elif [ "$type" = "JOBDESCRIPTIONGEM" ]; then
        ./start insert $file JOB_DESCRIPTIONS_GEM

    elif [ "$type" = "LIVEGEM" ]; then
        ./start insert $file LIVE_GEM

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_GEM

    fi
done < <(jq -r '.[][][][]' keys_gem.json)