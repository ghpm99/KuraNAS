package email

import (
	"errors"
	"strconv"

	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

// parseMessageFilter decodes the optional listing filters from the query
// string. An absent or empty parameter means no restriction. On an invalid
// value it returns the offending parameter name and a translated error.
func parseMessageFilter(c *gin.Context) (MessageFilter, string, error) {
	var filter MessageFilter

	if raw := c.Query("account_id"); raw != "" {
		accountID, err := strconv.Atoi(raw)
		if err != nil || accountID < 1 {
			return MessageFilter{}, "account_id", invalidFilterError("EMAIL_MESSAGES_FILTER_ACCOUNT_INVALID")
		}
		filter.AccountID = &accountID
	}

	if raw := c.Query("verdict"); raw != "" {
		verdict := Verdict(raw)
		if !verdict.IsValid() {
			return MessageFilter{}, "verdict", invalidFilterError("EMAIL_MESSAGES_FILTER_VERDICT_INVALID")
		}
		filter.Verdict = &verdict
	}

	if raw := c.Query("importance"); raw != "" {
		importance := Importance(raw)
		if !importance.IsValid() {
			return MessageFilter{}, "importance", invalidFilterError("EMAIL_MESSAGES_FILTER_IMPORTANCE_INVALID")
		}
		filter.Importance = &importance
	}

	if raw := c.Query("pending_only"); raw != "" {
		if raw != "true" && raw != "false" {
			return MessageFilter{}, "pending_only", invalidFilterError("EMAIL_MESSAGES_FILTER_PENDING_ONLY_INVALID")
		}
		filter.PendingOnly = raw == "true"
	}

	return filter, "", nil
}

func invalidFilterError(messageKey string) error {
	return errors.New(i18n.GetMessage(messageKey))
}
