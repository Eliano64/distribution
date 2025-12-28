#!/bin/bash

findFile(){
    for obj in "$1"/*; do
        if [ -f "$obj"  ]; then
            file=$(basename $obj)
            if [ "$file" = "$2" ]; then
                realpath -- "$obj" > 2252964-hw1-q3.log
                break
            fi
        elif [ -d "$obj" ]; then
            local path="$obj"
            findFile "$path" "$2"
        fi
    done
}

findFile "$1" "$2"
if [ ! -e 2252964-hw1-q3.log ]; then
    echo "不存在" > 2252964-hw1-q3.log
fi