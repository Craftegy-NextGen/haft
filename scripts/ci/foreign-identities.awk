# Reads one "author-email committer-email" pair per line and prints every address that may not
# appear on a commit of this repository.
#
# The author must be one of the two accounts, or the id-prefixed address GitHub gives the same
# account. The committer may also be the GitHub bot, because the web UI and the merge API commit a
# squash as noreply@github.com while keeping the account as author. The bot is never an allowed author.
BEGIN {
  allowed["sashml@users.noreply.github.com"] = 1
  allowed["3776566+sashml@users.noreply.github.com"] = 1
  allowed["317125206+crafteng@users.noreply.github.com"] = 1
}
{
  if (!($1 in allowed)) print $1
  if (!($2 in allowed) && $2 != "noreply@github.com") print $2
}
