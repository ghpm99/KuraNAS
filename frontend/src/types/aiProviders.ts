export type AIProviderName = 'ollama' | 'openai' | 'anthropic' | 'claude_cli';

export type AIProviderParams = {
	keep_alive?: string;
	timeout_seconds?: number;
	max_retries?: number;
	retry_backoff_ms?: number;
	binary_path?: string;
	config_dir?: string;
	batch_size?: number;
	allowed_functions?: string[];
};

export type AIProviderDto = {
	name: AIProviderName;
	enabled: boolean;
	model: string;
	base_url: string;
	priority: number;
	params: AIProviderParams;
	requires_api_key: boolean;
	api_key_configured: boolean;
};

export type UpdateAIProviderRequest = {
	enabled: boolean;
	model: string;
	base_url: string;
	priority: number;
	params: AIProviderParams;
};

export const claudeCLIFunctionNames = [
	'image_classification',
	'music_artist_clusters',
	'search_expansion',
	'assistant_chat',
	'assistant_agent',
	'analytics_insights',
] as const;

export type ClaudeCLIFunctionName = (typeof claudeCLIFunctionNames)[number];

export type ClaudeCLITestResult = {
	ok: boolean;
	version?: string;
	model?: string;
	reason?: string;
	message?: string;
	unavailable_until?: string;
};

export type ClaudeCLILastTest = {
	ok: boolean;
	reason?: string;
	tested_at: string;
};

export type ClaudeCLIStatus = {
	enabled: boolean;
	available: boolean;
	unavailable_until?: string;
	last_test?: ClaudeCLILastTest;
};
