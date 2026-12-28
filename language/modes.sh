#!/usr/bin/env bash
# The language suite's file modes case in bash: the mode of the file f, 1,000 times.
for _ in {1..1000}; do
	m=$(stat -c %a f)
done
echo "$m"
