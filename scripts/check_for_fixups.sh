#!/bin/sh

# We will have only done a shallow clone, so the git log will consist only of
# commits on the current PR
commits=$(git log --format="%h %s" | grep -E '^[0-9a-f]+ (fixup!|squash!|amend!|WIP|DROPME)')

if [ -z "$commits" ]; then
    echo "No fixup commits found."
    exit 0
else
    echo "Fixup or WIP commits found:"
    echo "$commits"
    exit 1
fi
