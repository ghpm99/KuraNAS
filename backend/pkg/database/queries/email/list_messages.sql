SELECT m.id, m.account_id, m.sender_name, m.sender_address, m.subject, m.snippet,
       m.received_at, m.status, m.created_at,
       COALESCE(a.verdict, ''), COALESCE(a.importance, ''), COALESCE(a.summary, '')
FROM email_message m
LEFT JOIN email_analysis a ON a.message_id = m.id
WHERE ($3::int IS NULL OR m.account_id = $3)
  AND ($4::text IS NULL OR a.verdict = $4)
  AND ($5::text IS NULL OR a.importance = $5)
  AND (NOT $6::boolean OR m.status = 'pending')
ORDER BY m.received_at DESC, m.id DESC
LIMIT $1 OFFSET $2;
