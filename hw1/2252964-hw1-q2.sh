#!/bin/bash
touch 2252964-hw1-q2.log
echo -n "" > 2252964-hw1-q2.log
for file in "$1"/*; do
    if [ -f "$file"  ]; then
        file=$(basename $file)
        echo -n "$file " | tr '[:upper:]' '[:lower:]' >> 2252964-hw1-q2.log
    fi
done

sort 2252964-hw1-q2.log -o 2252964-hw1-q2.log