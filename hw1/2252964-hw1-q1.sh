#!/bin/bash

arr=({0..100})
ans=0
for ((cur=2;cur<=100;cur++)); do
    if ((!arr[cur])); then
        continue
    fi
    ((ans+=arr[cur]))
    for ((j=cur*cur;j<=100;j+=cur)); do
        unset arr[j]
    done
done

echo $ans > 2252964-hw1-q1.log