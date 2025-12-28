#!/bin/bash

cnt=0
while read -r line; do
    for word in $line; do
        if [ $word = "$2" ]; then
            ((cnt++))
        fi
    done
done < "$1"


if [ $cnt -eq 0 ]; then
    cnt="不存在"
fi
echo $cnt > 2252964-hw1-q4.log