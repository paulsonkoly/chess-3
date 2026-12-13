#!/bin/bash
set -euo pipefail

tmpdir=$(mktemp -d)
worktrees=()

remove_worktree() {
    git worktree remove --force "$1" >/dev/null 2>&1 || true
}

cleanup() {
    local wt
    if [ "${#worktrees[@]}" -gt 0 ]; then
        for wt in "${worktrees[@]}"; do
            remove_worktree "$wt"
        done
    fi
    rm -rf "$tmpdir"
}
trap cleanup EXIT

commit_message_check() {
    # Ensure we have main available
    if ! git rev-parse --verify origin/main >/dev/null 2>&1; then
        echo "Fetching main branch..."
        git fetch origin main:refs/remotes/origin/main
    fi

    # Get commits in the current HEAD not in main. rev-list terminates every
    # SHA with a newline, unlike "log --pretty=format", whose last line would
    # be dropped by the read loop below.
    git rev-list HEAD --not origin/main > "$tmpdir/shafile.txt"

    failed=0

    while read -r sha; do
        [ -z "$sha" ] && continue

        git log --format=%B -n 1 "$sha" > "$tmpdir/msgfile.txt"

        bench_count=$(grep -cE '^bench [0-9]+$' "$tmpdir/msgfile.txt" || true)
        if [ "$bench_count" -ne 1 ]; then
            echo "Commit $sha must contain exactly one 'bench <number>' line, found $bench_count"
            echo "it was :"
            cat "$tmpdir/msgfile.txt"
            echo "--- end ---"
            failed=1
            continue
        fi

        declared=$(grep -E '^bench [0-9]+$' "$tmpdir/msgfile.txt" | awk '{print $2}')

        worktree="$tmpdir/worktree-$sha"
        engine="$tmpdir/engine-$sha"

        if ! git worktree add --detach "$worktree" "$sha" >/dev/null 2>&1; then
            echo "Failed to create worktree for $sha"
            failed=1
            continue
        fi
        worktrees+=("$worktree")

        if ! (cd "$worktree" && go build -buildvcs=false -o "$engine" .); then
            echo "Failed to build engine for $sha"
            failed=1
            remove_worktree "$worktree"
            continue
        fi

        if ! bench_output=$("$engine" bench); then
            echo "Failed to run bench for $sha"
            echo "$bench_output"
            failed=1
            remove_worktree "$worktree"
            continue
        fi

        actual=$(printf '%s\n' "$bench_output" | awk '/^nodes [0-9]+ /{n = $2} END {print n}')

        remove_worktree "$worktree"

        if ! [[ "$actual" =~ ^[0-9]+$ ]]; then
            echo "Could not parse bench output for $sha"
            echo "$bench_output"
            failed=1
            continue
        fi

        if [ "$actual" != "$declared" ]; then
            echo "Bench mismatch for $sha:"
            echo "  commit message: $declared"
            echo "  engine reports: $actual"
            failed=1
        fi
    done < "$tmpdir/shafile.txt"

    exit $failed
}

commit_message_check
