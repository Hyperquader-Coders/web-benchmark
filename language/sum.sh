#!/usr/bin/env bash
# The language suite's additions case in bash: the whole numbers below 1,000,000 added up.
n=0
for ((i = 0; i < 1000000; i++)); do
	((n += i))
done
echo $n
