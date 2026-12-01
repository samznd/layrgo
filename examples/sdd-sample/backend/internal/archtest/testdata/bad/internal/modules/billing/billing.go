package billing

import (
	_ "bad/internal/modules/notes"          // violation: not the contract
	_ "bad/internal/modules/notes/contract" // fine
)

const q = "SELECT title FROM notes WHERE id = ?" // violation: foreign table
