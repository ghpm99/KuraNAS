SELECT
    function AS name,
    COUNT(*) AS total,
    COUNT(*) FILTER (WHERE succeeded) AS success,
    COUNT(*) FILTER (WHERE NOT succeeded) AS failure,
    COALESCE(SUM(COALESCE(input_tokens, 0) + COALESCE(output_tokens, 0)), 0) AS total_tokens,
    COALESCE(AVG(latency_ms), 0)::BIGINT AS avg_latency_ms
FROM ai_usage_call
WHERE called_at >= NOW() - $1::interval
GROUP BY function
ORDER BY total DESC, name ASC;
