#!/bin/bash

left=$1
while ((left>0)); do
    echo $left
    sleep 10
    ((left-=10))
done
echo 0