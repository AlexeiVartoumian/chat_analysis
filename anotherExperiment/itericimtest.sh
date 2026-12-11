#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANY" ]; then
        ./start insert $file COMPANY_ICIM

    elif [ "$type" = "DEPARTMENT" ]; then
        ./start insert $file DEPARTMENT_ICIM
    
    elif [ "$type" = "PROCESSEDJOBS" ]; then
        ./start insert $file JOBS_ICIM
        
    elif [ "$type" = "JOBDESCRIPTION" ]; then
        ./start insert $file JOB_DESCRIPTION_ICIM

    elif [ "$type" = "LIFECYCLE" ]; then
        ./start insert $file JOB_LIFECYCLE_ICIM

    fi
done < <(jq -r '.[][][][]' keys_icim.json)
