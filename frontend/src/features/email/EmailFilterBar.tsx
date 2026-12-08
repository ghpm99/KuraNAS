import { FormControlLabel, Switch, TextField } from '@mui/material';
import useI18n from '@/components/i18n/provider/i18nContext';
import type { EmailAccountDto, EmailMessageFilter } from '@/types/email';
import { emailImportanceFilterValues, emailVerdictFilterValues } from './emailMessageFilterParams';
import styles from './EmailScreen.module.css';

type EmailFilterBarProps = {
	filter: EmailMessageFilter;
	accounts: EmailAccountDto[];
	onChange: (filterChanges: Partial<EmailMessageFilter>) => void;
};

const selectSlotProps = { select: { native: true }, inputLabel: { shrink: true } };

const EmailFilterBar = ({ filter, accounts, onChange }: EmailFilterBarProps) => {
	const { t } = useI18n();
	const isFilteredAccountListed = accounts.some((account) => account.id === filter.accountId);

	return (
		<div className={styles.filterBar}>
			<TextField
				select
				size="small"
				label={t('EMAIL_FILTER_ACCOUNT')}
				value={filter.accountId === undefined ? '' : String(filter.accountId)}
				onChange={(event) =>
					onChange({
						accountId:
							event.target.value === '' ? undefined : Number(event.target.value),
					})
				}
				slotProps={selectSlotProps}
			>
				<option value="">{t('EMAIL_FILTER_ALL_ACCOUNTS')}</option>
				{filter.accountId !== undefined && !isFilteredAccountListed ? (
					<option value={String(filter.accountId)}>{String(filter.accountId)}</option>
				) : null}
				{accounts.map((account) => (
					<option key={account.id} value={String(account.id)}>
						{account.address}
					</option>
				))}
			</TextField>
			<TextField
				select
				size="small"
				label={t('EMAIL_FILTER_VERDICT')}
				value={filter.verdict ?? ''}
				onChange={(event) =>
					onChange({
						verdict: emailVerdictFilterValues.find(
							(verdict) => verdict === event.target.value
						),
					})
				}
				slotProps={selectSlotProps}
			>
				<option value="">{t('EMAIL_FILTER_ALL')}</option>
				{emailVerdictFilterValues.map((verdict) => (
					<option key={verdict} value={verdict}>
						{t(`EMAIL_VERDICT_${verdict.toUpperCase()}`)}
					</option>
				))}
			</TextField>
			<TextField
				select
				size="small"
				label={t('EMAIL_FILTER_IMPORTANCE')}
				value={filter.importance ?? ''}
				onChange={(event) =>
					onChange({
						importance: emailImportanceFilterValues.find(
							(importance) => importance === event.target.value
						),
					})
				}
				slotProps={selectSlotProps}
			>
				<option value="">{t('EMAIL_FILTER_ALL')}</option>
				{emailImportanceFilterValues.map((importance) => (
					<option key={importance} value={importance}>
						{t(`EMAIL_FILTER_IMPORTANCE_${importance.toUpperCase()}`)}
					</option>
				))}
			</TextField>
			<FormControlLabel
				control={
					<Switch
						checked={filter.pendingOnly === true}
						onChange={(event) =>
							onChange({ pendingOnly: event.target.checked ? true : undefined })
						}
					/>
				}
				label={t('EMAIL_FILTER_PENDING_ONLY')}
			/>
		</div>
	);
};

export default EmailFilterBar;
