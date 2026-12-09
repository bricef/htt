# Sourced, hidden, at the start of every tape: the demo's scratch HOME,
# the htt record.sh built, and a plain prompt in htt's accent colour.
export HOME="$PWD/.work/home" PATH="$PWD/.work/bin:/usr/local/bin:/usr/bin:/bin" TZ=UTC
unset PROMPT_COMMAND
PS1='\[\e[38;2;112;169;161m\]$\[\e[0m\] '
cd ~ || return
clear
