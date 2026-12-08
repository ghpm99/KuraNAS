import { Chip } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import type { EmailMessageDto } from '@/types/email';
import { classificationBadgeOf, importanceBadgeOf, summaryOf } from './emailMessageBadges';
import styles from './EmailScreen.module.css';

type EmailMessageRowProps = {
	message: EmailMessageDto;
	accountAddress?: string;
};

const EmailMessageRow = ({ message, accountAddress }: EmailMessageRowProps) => {
	const { t } = useI18n();
	const appLanguageTag = useAppLanguageTag();
	const classificationBadge = classificationBadgeOf(message);
	const importanceBadge = importanceBadgeOf(message);
	const summary = summaryOf(message);
	const senderLabel = message.sender_name || message.sender_address;

	return (
		<li className={styles.row}>
			<div className={styles.rowHeader}>
				<span className={styles.sender}>{senderLabel}</span>
				<time className={styles.receivedAt} dateTime={message.received_at}>
					{formatDateTime(message.received_at, appLanguageTag)}
				</time>
			</div>
			<div className={styles.subject}>{message.subject || t('EMAIL_NO_SUBJECT')}</div>
			<div className={styles.badges}>
				{accountAddress ? <span className={styles.account}>{accountAddress}</span> : null}
				{classificationBadge ? (
					<Chip
						size="small"
						color={classificationBadge.color}
						variant={classificationBadge.color === 'default' ? 'outlined' : 'filled'}
						label={t(classificationBadge.labelKey)}
					/>
				) : null}
				{importanceBadge ? (
					<Chip
						size="small"
						color={importanceBadge.color}
						variant="outlined"
						label={t(importanceBadge.labelKey)}
					/>
				) : null}
			</div>
			{summary ? <p className={styles.summary}>{summary}</p> : null}
		</li>
	);
};

export default EmailMessageRow;
