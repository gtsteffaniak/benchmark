#!/bin/bash
# Stream only the runtime dependencies of this version's native binaries.
# Keep the dynamic loader at its original path and preserve GCC's library cache.
set -euo pipefail
export LC_ALL=C
cd /
libs=$(mktemp)
echo /etc/ld.so.cache > "$libs"
while IFS= read -r -d '' binary; do
    if ! deps=$(ldd "$binary" 2>&1); then
        if [[ "$deps" == *"not a dynamic executable"* ]]; then continue; fi
        echo "$deps" >&2
        exit 1
    fi
    if [[ "$deps" == *"not found"* ]]; then
        echo "$deps" >&2
        exit 1
    fi
    awk '$2 == "=>" && $3 ~ /^\// {print $3} $1 ~ /^\// {print $1}' <<< "$deps" >> "$libs"
done < <(find "$1" -type f -executable -print0)
sort -u "$libs" | sed 's,^/,,' | tar --dereference -cf - -T -
