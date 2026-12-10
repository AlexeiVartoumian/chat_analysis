#!/bin/bash
while IFS= read -r file; do
    echo "$file"
    type="${file%%-*}"
    type="${type^^}"
    #echo $type
    if [ "$type" = "COMPANYMANATAL" ]; then
        ./start insert $file COMPANY_MANA

    elif [ "$type" = "PROCESSEDJOBSMANATAL" ]; then
        ./start insert $file JOBS_MANA
        ./start insert $file JOB_LIFECYCLE_MANA

    elif [ "$type" = "JOBDESCRIPTIONMANATAL" ]; then
        ./start insert $file JOB_DESCRIPTIONS_MANA

    elif [ "$type" = "LIVEMANATAL" ]; then
        ./start insert $file LIVE_MANA

    elif [ "$type" = "DEADLINKS" ]; then
        ./start insert $file DEADLINKS_MANA

    fi
done < <(jq -r '.[][][][]' keys_mana.json)