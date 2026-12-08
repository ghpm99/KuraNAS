import type { EmailMessageDto } from '@/types/email';

export type EmailBadgeColor = 'default' | 'success' | 'warning' | 'error' | 'info';

export type EmailBadge = {
	labelKey: string;
	color: EmailBadgeColor;
};

const verdictBadges: Record<string, EmailBadge> = {
	legitimate: { labelKey: 'EMAIL_VERDICT_LEGITIMATE', color: 'success' },
	suspicious: { labelKey: 'EMAIL_VERDICT_SUSPICIOUS', color: 'warning' },
	malicious: { labelKey: 'EMAIL_VERDICT_MALICIOUS', color: 'error' },
};

const importanceBadges: Record<string, EmailBadge> = {
	low: { labelKey: 'EMAIL_IMPORTANCE_LOW', color: 'default' },
	normal: { labelKey: 'EMAIL_IMPORTANCE_NORMAL', color: 'default' },
	high: { labelKey: 'EMAIL_IMPORTANCE_HIGH', color: 'info' },
};

const spamBadge: EmailBadge = { labelKey: 'EMAIL_STATUS_SPAM', color: 'default' };
const pendingBadge: EmailBadge = { labelKey: 'EMAIL_STATUS_PENDING', color: 'default' };

export const classificationBadgeOf = (message: EmailMessageDto): EmailBadge | undefined => {
	if (message.status === 'prefiltered_spam') return spamBadge;
	if (message.status === 'pending') return pendingBadge;
	return verdictBadges[message.verdict ?? ''];
};

export const importanceBadgeOf = (message: EmailMessageDto): EmailBadge | undefined =>
	importanceBadges[message.importance ?? ''];

export const summaryOf = (message: EmailMessageDto): string | undefined =>
	message.verdict === 'legitimate' && message.summary ? message.summary : undefined;
