SELECT job_id, id
FROM ingest_download
WHERE job_id = ANY($1);
