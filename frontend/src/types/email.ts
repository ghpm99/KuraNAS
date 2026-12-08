import type { Pagination } from '@/types/pagination';

export type EmailProvider = 'google' | 'microsoft';

export type EmailAccountStatus = 'linked' | 'error' | 'reauth_required';

export interface EmailAccountDto {
	id: number;
	provider: EmailProvider;
	address: string;
	display_name: string;
	status: EmailAccountStatus;
	sync_enabled: boolean;
	last_sync_at: string | null;
	last_error: string;
	created_at: string;
}

export interface GoogleAuthUrlDto {
	auth_url: string;
}

export interface EmailDeviceCodeDto {
	user_code: string;
	verification_uri: string;
	expires_in: number;
	message: string;
}

export type EmailDeviceCodeStatus = 'idle' | 'pending' | 'linked' | 'expired' | 'error';

export interface EmailDeviceCodeStatusDto {
	status: EmailDeviceCodeStatus;
}

export type EmailAiProvider = 'auto' | 'ollama' | 'openai' | 'anthropic';

export interface EmailProviderPreferenceDto {
	provider: EmailAiProvider;
}

export interface EmailFeatureStatusDto {
	encryption_key_configured: boolean;
	google_configured: boolean;
	microsoft_configured: boolean;
}

export type EmailMessageStatus = 'pending' | 'prefiltered_spam' | 'analyzed' | 'failed';

export type EmailMessageVerdict = 'legitimate' | 'suspicious' | 'malicious' | '';

export type EmailMessageImportance = 'low' | 'normal' | 'high' | '';

export interface EmailMessageDto {
	id: number;
	account_id: number;
	sender_name: string;
	sender_address: string;
	subject: string;
	snippet: string;
	received_at: string;
	status: EmailMessageStatus;
	verdict?: EmailMessageVerdict;
	importance?: EmailMessageImportance;
	summary?: string;
}

export interface EmailMessageSummaryDto {
	message_id: number;
	verdict: EmailMessageVerdict;
	risk_score: number;
	evidence: string[];
	summary: string;
	importance: EmailMessageImportance;
	provider_used: string;
	model_used: string;
	prefilter_rules: string[];
}

export type EmailMessagesPage = Pagination<EmailMessageDto>;

export interface EmailMessageFilter {
	accountId?: number;
	verdict?: Exclude<EmailMessageVerdict, ''>;
	importance?: Exclude<EmailMessageImportance, ''>;
	pendingOnly?: boolean;
}
