export type AutoShutdownSettings = {
	enabled: boolean;
	time: string;
	grace_period_seconds: number;
	next_run_at?: string | null;
};

export type SuggestedShutdownTime = {
	available: boolean;
	time: string;
	sample_size: number;
};

export type AutoShutdownState = 'idle' | 'warning' | 'postponed';

export type AutoShutdownStatus = {
	state: AutoShutdownState;
	shutdown_at: string | null;
	seconds_remaining: number | null;
	postponed_reason: string;
};

export type AutoShutdownRunOutcome =
	| 'shut_down'
	| 'cancelled'
	| 'postponed'
	| 'command_failed'
	| 'not_shut_down'
	| 'not_evaluated'
	| 'server_offline'
	| 'none';

export type AutoShutdownLastRun = {
	outcome: AutoShutdownRunOutcome;
	occurrence_day: string | null;
	scheduled_at: string | null;
	is_failure: boolean;
	message: string;
};
