export type TieringSettings = {
	enabled: boolean;
	cold_dir_path: string;
	min_age_days: number;
	min_size_bytes: number;
	interval_hours: number;
};

export type TieringStatus = {
	enabled: boolean;
	has_run: boolean;
	status: string;
	job_id: number | null;
	started_at: string | null;
	ended_at: string | null;
	last_error: string;
	next_run_at: string | null;
};

export type TieringUsage = {
	hot_files: number;
	hot_bytes: number;
	cold_files: number;
	cold_bytes: number;
};

export type TieringFileLocation = {
	file_id: number;
	tier: 'hot' | 'cold';
	disk_path: string;
};
