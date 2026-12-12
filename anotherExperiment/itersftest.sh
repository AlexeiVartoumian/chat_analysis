#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYSF" ]; then
        ./start insert "$file" COMPANY_SF

    elif [ "$type" = "DEPARTMENTSF" ]; then
        ./start insert "$file" DEPARTMENT_SF

    elif [ "$type" = "PROCESSEDJOBSSF" ]; then
        ./start insert "$file" JOBS_SF
        ./start insert "$file" JOB_LIFECYCLE_SF

    elif [ "$type" = "JOBDESCRIPTIONSF" ]; then
        ./start insert "$file" JOB_DESCRIPTIONS_SF

    elif [ "$type" = "LIVESF" ]; then
        ./start insert "$file" LIVE_SF

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert "$file" DEADLINKS_SF

    fi
done < <(jq -r '.[][][][]' keys_sf.json)