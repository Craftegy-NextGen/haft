# The identity and attribution rules for the commits a pull request adds to main.
#
# mode=identity (default): reads one "author-email committer-email" pair per line and prints every
# address that may not appear on a commit. The author must be one of the two accounts, or the
# id-prefixed address GitHub gives the same account. The committer may also be the GitHub bot, because
# the web UI and the merge API commit a squash as noreply@github.com while keeping the account as
# author. The bot is never an allowed author.
#
# mode=message: reads commit message lines and prints each attribution line that may not appear: any
# line that starts with "Generated with" (optionally after an emoji; prose that mentions the words is fine), and a Co-authored-by trailer unless it names an allowed account (the web UI
# adds such trailers when it squashes a pull request).
BEGIN {
  allowed["sashml@users.noreply.github.com"] = 1
  allowed["3776566+sashml@users.noreply.github.com"] = 1
  allowed["317125206+crafteng@users.noreply.github.com"] = 1
}
mode == "message" {
  lower = tolower($0)
  if (lower ~ /^[^[:alpha:]'"]*generated with/) {
    print $0
  } else if (lower ~ /^co-authored-by:/) {
    address = lower
    sub(/^[^<]*</, "", address)
    sub(/>.*$/, "", address)
    if (!(address in allowed)) print $0
  }
  next
}
{
  if (!($1 in allowed)) print $1
  if (!($2 in allowed) && $2 != "noreply@github.com") print $2
}
