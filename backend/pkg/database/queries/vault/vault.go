package queries

import (
	_ "embed"
)

//go:embed get_config.sql
var GetConfigQuery string

//go:embed save_pending_secret.sql
var SavePendingSecretQuery string

//go:embed activate_secret.sql
var ActivateSecretQuery string

//go:embed advance_last_used_step.sql
var AdvanceLastUsedStepQuery string

//go:embed delete_recovery_codes.sql
var DeleteRecoveryCodesQuery string

//go:embed insert_recovery_code.sql
var InsertRecoveryCodeQuery string

//go:embed list_unused_recovery_codes.sql
var ListUnusedRecoveryCodesQuery string

//go:embed mark_recovery_code_used.sql
var MarkRecoveryCodeUsedQuery string

//go:embed insert_item.sql
var InsertItemQuery string

//go:embed get_item.sql
var GetItemQuery string

//go:embed list_items.sql
var ListItemsQuery string

//go:embed update_item.sql
var UpdateItemQuery string

//go:embed delete_item.sql
var DeleteItemQuery string
