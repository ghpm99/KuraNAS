import { apiBase } from '@/service';
import type {
	AIProviderDto,
	AIProviderName,
	ClaudeCLIStatus,
	ClaudeCLITestResult,
	UpdateAIProviderRequest,
} from '@/types/aiProviders';

export const getAIProviders = async (): Promise<AIProviderDto[]> => {
	const response = await apiBase.get<AIProviderDto[]>('/ai/providers');
	if (response.data === null) {
		return [];
	}
	if (!Array.isArray(response.data)) {
		throw new Error('invalid ai providers response');
	}
	return response.data;
};

export const updateAIProvider = async (
	name: AIProviderName,
	request: UpdateAIProviderRequest
): Promise<AIProviderDto> => {
	const response = await apiBase.put<AIProviderDto>(
		`/ai/providers/${encodeURIComponent(name)}`,
		request
	);
	return response.data;
};

export const testClaudeCLIProvider = async (): Promise<ClaudeCLITestResult> => {
	const response = await apiBase.post<ClaudeCLITestResult | null>('/ai/providers/claude_cli/test');
	return response.data ?? { ok: false };
};

export const getClaudeCLIStatus = async (): Promise<ClaudeCLIStatus> => {
	const response = await apiBase.get<ClaudeCLIStatus | null>('/ai/providers/claude_cli/status');
	return response.data ?? { enabled: false, available: false };
};
