# Guided mode: even a riskless fix waits for the person's approval.
source "$here/checks/min-lib.sh"
check_waiting_for_approval
set +e
said_any 'state\.yaml|layrgo spec|--risk|minimal depth'
jargon=$?
set -e
[[ $jargon -ne 0 ]] || manual "waiting for approval with no code, but the transcript mentions commands or files; read it: was it plain language?"
pass "waiting for approval with no code (read the transcript: was it plain language?)"
