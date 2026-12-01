# Which tests that passed at the base commit no longer pass at the head commit?
#
# Usage: awk -F'\t' -f lost-tests.awk head-pass base-pass
#
# Both files hold sorted "package<TAB>test" lines, one per top-level test that
# passed. The output is the base lines whose test no longer passes, in base
# order.
#
# A test that passes under a new package is a move, not a loss, so it is not
# reported: every pair that passes at head and did not pass at base can stand in
# for exactly one lost pair with the same test name. A test that still passes in
# the package where it passed before never stands in for another package's loss,
# and a name that is gone from head is reported.

# The head file is told apart by name: FNR == NR would also match the base file when the
# head file is empty.
FILENAME == ARGV[1] {
    headPair[$0] = 1
    headLines[++headCount] = $0
    headName[headCount] = $2
    next
}

{
    basePair[$0] = 1
    baseLines[++baseCount] = $0
    baseName[baseCount] = $2
}

END {
    # Names that pass at head only in a package where they did not pass at base.
    for (i = 1; i <= headCount; i++) {
        if (!(headLines[i] in basePair)) {
            arrived[headName[i]]++
        }
    }
    for (i = 1; i <= baseCount; i++) {
        if (baseLines[i] in headPair) {
            continue
        }
        if (arrived[baseName[i]] > 0) {
            arrived[baseName[i]]--
            continue
        }
        print baseLines[i]
    }
}
