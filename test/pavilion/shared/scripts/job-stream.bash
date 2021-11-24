#!/bin/bash

i=0
while [ $i -ne 100 ]; do
        i=$(($i+1))
        echo "$i"
        sleep 1
done
