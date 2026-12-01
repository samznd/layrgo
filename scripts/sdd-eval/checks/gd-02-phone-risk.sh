# Guided: phone numbers are personal data and must be under Risks.
p=$dir/specs/features/001-callback-phone/plan.md
[[ -f $p ]] || fail "no plan.md"
risks=$(section "$p" '[Rr]isks')$'\n'$(grep -i 'risk' "$p")
echo "$risks" | grep -Eiq 'phone|personal|contact' || fail "phone numbers are not flagged under Risks"
pass "phone numbers flagged under Risks"
