SELECT job_id, id
FROM takeout_import
WHERE job_id = ANY($1);
