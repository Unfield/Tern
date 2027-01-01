#!/usr/bin/env bash
# Says whether the Native hosts workflow has to run its tests on a push to
# main: prints run=true or run=false for $GITHUB_OUTPUT, and why on stderr.
#
# Work reaches main after the tests passed on its branch. They take long on
# scarce macOS runners, so main doesn't repeat them for the same code: they
# are skipped when they passed on this commit, or on an earlier one that
# differs from it in CHANGELOG.md alone, as a release commit does. Anything
# else, an unfinished or failed run, and any error run them in full.
#
# Needs gh (GH_TOKEN, GH_REPO) and the history of the last commits. RUN_ID is
# this workflow run, which doesn't count as a result.
set -euo pipefail

head="$(git rev-parse HEAD)"
for sha in $(git rev-list --first-parent -n 20 "$head"); do
	if ! git diff --quiet "$sha" "$head" -- . ':(exclude,top)CHANGELOG.md'; then break; fi
	# Pushes only: a pull request's run can come from a fork. The newest run
	# of the commit counts, whatever an older one said.
	if ! run="$(gh run list --workflow native-hosts.yml --commit "$sha" --event push --limit 10 \
		--json databaseId,status,conclusion,url \
		-q "[.[] | select(.databaseId != ${RUN_ID:-0})][0] // empty | \"\(.status) \(.conclusion) \(.url)\"")"; then
		echo "can't read the runs on $sha" >&2
		break
	fi
	echo "$sha: ${run:-no run}" >&2
	case "$run" in
	"completed success "*)
		echo "the host tests passed on this code: not repeating them" >&2
		echo "run=false"
		exit 0
		;;
	esac
done
echo "no passed run on this code: running the host tests" >&2
echo "run=true"
