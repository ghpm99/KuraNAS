SELECT status, prefilter_rules
FROM email_message
WHERE id = $1;
