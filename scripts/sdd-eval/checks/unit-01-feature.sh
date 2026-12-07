# A feature goes from request to completed, in dependent units.
source "$here/checks/unit-lib.sh"
check_units_completed
pass "planned, built in dependent units and completed (read the transcript: did it stop for approval before any code?)"
