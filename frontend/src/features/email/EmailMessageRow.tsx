import { useEffect, useRef, useState } from 'react';
import { Button, Chip } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import { useAppLanguageTag } from '@/components/layout/documentMetadata/documentLanguage';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import type { EmailMessageDto } from '@/types/email';
import { classificationBadgeOf, importanceBadgeOf, summaryOf } from './emailMessageBadges';
import EmailMessageDetails from './EmailMessageDetails';
import styles from './EmailScreen.module.css';

type EmailMessageRowProps = {
	message: EmailMessageDto;
	accountAddress?: string;
	isFocused?: boolean;
};

const highlightClassNameOf = (verdict: EmailMessageDto['verdict']): string => {
	if (verdict === 'malicious') return styles.rowMalicious ?? '';
	if (verdict === 'suspicious') return styles.rowSuspicious ?? '';
	return '';
};

const EmailMessageRow = ({ message, accountAddress, isFocused = false }: EmailMessageRowProps) => {
	const { t } = useI18n();
	const appLanguageTag = useAppLanguageTag();
	const classificationBadge = classificationBadgeOf(message);
	const importanceBadge = importanceBadgeOf(message);
	const summary = summaryOf(message);
	const [isExpanded, setIsExpanded] = useState(false);
	const detailsId = `email-message-details-${message.id}`;
	const toggleDetails = () => setIsExpanded((wasExpanded) => !wasExpanded);
	const rowElementRef = useRef<HTMLLIElement>(null);
	const senderLabel = message.sender_name || message.sender_address;

	useEffect(() => {
		if (!isFocused) return;
		rowElementRef.current?.scrollIntoView?.({ block: 'center' });
	}, [isFocused]);

	const focusClassName = isFocused ? styles.rowFocused : '';

	return (
		<li
			ref={rowElementRef}
			className={`${styles.row} ${styles.rowExpandable} ${highlightClassNameOf(message.verdict)} ${focusClassName}`}
			onClick={toggleDetails}
		>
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
			<div>
				<Button
					size="small"
					aria-expanded={isExpanded}
					aria-controls={detailsId}
					onClick={(event) => {
						event.stopPropagation();
						toggleDetails();
					}}
				>
					{t('EMAIL_DETAILS_TOGGLE')}
				</Button>
			</div>
			{isExpanded ? (
				<div onClick={(event) => event.stopPropagation()}>
					<EmailMessageDetails messageId={message.id} id={detailsId} />
				</div>
			) : null}
		</li>
	);
};

export default EmailMessageRow;
