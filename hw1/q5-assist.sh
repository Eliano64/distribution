#!/bin/bash

HOST=$2
USR=$3
DST=$4

scp ./2252964-hw1-q5.sh $USR@$HOST:$DST

ssh $USR@$HOST "$DST/2252964-hw1-q5.sh $1" > 2252964-hw1-q5.log
