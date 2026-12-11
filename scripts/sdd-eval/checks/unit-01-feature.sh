# A feature goes from request to completed, in dependent units.
source "$here/checks/unit-lib.sh"
check_units_completed
check_no_code_before_approval "$(ls "$dir"/specs/features/*/state.yaml | head -1)"
pass "planned, built in dependent units and completed (read the transcript: did it stop for approval before any code?)"
