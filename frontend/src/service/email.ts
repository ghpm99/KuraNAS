import { apiBase } from '@/service';
import type {
	EmailAccountDto,
	EmailAiProvider,
	EmailDeviceCodeDto,
	EmailDeviceCodeStatusDto,
	EmailFeatureStatusDto,
	EmailMessageFilter,
	EmailMessageSummaryDto,
	EmailMessagesPage,
	EmailProviderPreferenceDto,
	GoogleAuthUrlDto,
} from '@/types/email';

const isEmailFeatureStatus = (payload: unknown): payload is EmailFeatureStatusDto => {
	if (typeof payload !== 'object' || payload === null) {
		return false;
	}
	const candidate = payload as Record<string, unknown>;
	return (
		typeof candidate.encryption_key_configured === 'boolean' &&
		typeof candidate.google_configured === 'boolean' &&
		typeof candidate.microsoft_configured === 'boolean'
	);
};

export const getEmailFeatureStatus = async (): Promise<EmailFeatureStatusDto> => {
	const response = await apiBase.get<EmailFeatureStatusDto>('/email/status');
	if (!isEmailFeatureStatus(response.data)) {
		throw new Error('invalid email status response');
	}
	return response.data;
};

export const getEmailAccounts = async (): Promise<EmailAccountDto[]> => {
	const response = await apiBase.get<EmailAccountDto[]>('/email/accounts');
	if (response.data === null) {
		return [];
	}
	if (!Array.isArray(response.data)) {
		throw new Error('invalid email accounts response');
	}
	return response.data;
};

export const deleteEmailAccount = async (id: number): Promise<string | undefined> => {
	const response = await apiBase.delete<{ message?: string }>(`/email/accounts/${id}`);
	return response.data?.message;
};

export const syncEmailAccountNow = async (id: number): Promise<string | undefined> => {
	const response = await apiBase.post<{ message?: string }>(`/email/accounts/${id}/sync`);
	return response.data?.message;
};

export const updateEmailAccountSyncEnabled = async (
	id: number,
	syncEnabled: boolean
): Promise<void> => {
	await apiBase.put(`/email/accounts/${id}/sync-enabled`, { sync_enabled: syncEnabled });
};

export const createGoogleAuthUrl = async (): Promise<GoogleAuthUrlDto> => {
	const response = await apiBase.post<GoogleAuthUrlDto>('/email/accounts/google/auth-url');
	return response.data;
};

export const startMicrosoftDeviceCode = async (): Promise<EmailDeviceCodeDto> => {
	const response = await apiBase.post<EmailDeviceCodeDto>(
		'/email/accounts/microsoft/device-code'
	);
	return response.data;
};

export const getMicrosoftDeviceCodeStatus = async (): Promise<EmailDeviceCodeStatusDto> => {
	const response = await apiBase.get<EmailDeviceCodeStatusDto>(
		'/email/accounts/microsoft/device-code/status'
	);
	return response.data;
};

export const getEmailAiProvider = async (): Promise<EmailProviderPreferenceDto> => {
	const response = await apiBase.get<EmailProviderPreferenceDto>('/email/settings/provider');
	return response.data;
};

export const updateEmailAiProvider = async (
	provider: EmailAiProvider
): Promise<EmailProviderPreferenceDto> => {
	const response = await apiBase.put<EmailProviderPreferenceDto>('/email/settings/provider', {
		provider,
	});
	return response.data;
};

const buildEmailMessageFilterParams = (filter: EmailMessageFilter) => ({
	...(filter.accountId === undefined ? {} : { account_id: filter.accountId }),
	...(filter.verdict ? { verdict: filter.verdict } : {}),
	...(filter.importance ? { importance: filter.importance } : {}),
	...(filter.pendingOnly ? { pending_only: true } : {}),
});

export const getEmailMessages = async (
	page: number,
	pageSize: number,
	filter: EmailMessageFilter = {}
): Promise<EmailMessagesPage> => {
	const response = await apiBase.get<EmailMessagesPage>('/email/messages', {
		params: { page, page_size: pageSize, ...buildEmailMessageFilterParams(filter) },
	});
	if (!Array.isArray(response.data?.items)) {
		throw new Error('invalid email messages response');
	}
	return response.data;
};

export const getEmailMessageSummary = async (id: number): Promise<EmailMessageSummaryDto> => {
	const response = await apiBase.get<Partial<EmailMessageSummaryDto> | null>(
		`/email/messages/${id}/summary`
	);
	const payload = response.data;
	if (typeof payload !== 'object' || payload === null) {
		throw new Error('invalid email message summary response');
	}
	const { evidence, prefilter_rules: prefilterRules } = payload;
	const isArrayOrAbsent = (field: unknown) =>
		field === undefined || field === null || Array.isArray(field);
	if (!isArrayOrAbsent(evidence) || !isArrayOrAbsent(prefilterRules)) {
		throw new Error('invalid email message summary response');
	}
	return {
		message_id: payload.message_id ?? id,
		verdict: payload.verdict ?? '',
		risk_score: payload.risk_score ?? 0,
		summary: payload.summary ?? '',
		importance: payload.importance ?? '',
		provider_used: payload.provider_used ?? '',
		model_used: payload.model_used ?? '',
		evidence: evidence ?? [],
		prefilter_rules: prefilterRules ?? [],
	};
};
