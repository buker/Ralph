#!/bin/bash

if [ -z "$1" ]; then
  echo "Usage: $0 <iterations>"
  exit 1
fi

for ((i=1; i<=$1; i++)); do
  echo "--------------------------------"
  echo "--------------------------------"
  echo "--------------------------------"
  echo "Iteration $i"
  echo "Iteration $i" >> status-loop.txt
  echo "--------------------------------"
  echo "--------------------------------"
  echo "--------------------------------"
  claude --dangerously-skip-permissions --verbose -p "$(cat PROMPT.md)" --output-format stream-json
  sleep 10

  echo ""
  echo "--------------------------------"
  echo "--------------------------------"
  echo "--------------------------------"
  echo "--- End of iteration $i ---"
  echo "--- End of iteration $i ---" >> status-loop.txt
  echo "--------------------------------"
  echo "--------------------------------"
  echo "--------------------------------"
  echo ""
done

echo "Reached max iterations ($1)"
exit 1