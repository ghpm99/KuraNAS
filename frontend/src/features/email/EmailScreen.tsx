import { Button, CircularProgress } from '@mui/material';
import { Mail, RefreshCw } from 'lucide-react';
import { Link } from 'react-router-dom';
import { appRoutes } from '@/app/routes';
import EmptyState from '@/components/emptyState/emptyState';
import ErrorState from '@/components/errorState/errorState';
import useI18n from '@/components/i18n/provider/i18nContext';
import ListFeedback from '@/components/listFeedback/ListFeedback';
import PageContainer from '@/components/layout/PageContainer';
import PageHeader from '@/components/layout/PageHeader';
import EmailFocusedMessagePanel from './EmailFocusedMessagePanel';
import EmailFilterBar from './EmailFilterBar';
import EmailMessageRow from './EmailMessageRow';
import styles from './EmailScreen.module.css';
import useEmailMessages from './useEmailMessages';
import useFocusedEmailMessage from './useFocusedEmailMessage';

const emailSettingsUrl = `${appRoutes.settings}#email`;

const EmailScreen = () => {
	const { t } = useI18n();
	const {
		filter,
		hasActiveFilter,
		changeFilter,
		clearFilter,
		accounts,
		messages,
		accountAddressesById,
		isStatusLoading,
		isStatusError,
		statusErrorMessage,
		isIntegrationEnabled,
		hasNoLinkedAccounts,
		isLoading,
		isError,
		isNextPageError,
		hasNextPage,
		isFetchingNextPage,
		errorMessage,
		fetchNextPage,
		retryFailedPage,
		retryStatus,
		reload,
	} = useEmailMessages();

	const { focusedMessageId, closeFocusedMessage } = useFocusedEmailMessage();

	const openSettingsAction = (
		<Button size="small" variant="outlined" component={Link} to={emailSettingsUrl}>
			{t('EMAIL_OPEN_SETTINGS')}
		</Button>
	);
	const isListFullyLoaded = messages.length > 0 && !hasNextPage && !isNextPageError;

	const renderEmptyState = () => {
		if (hasActiveFilter) {
			return (
				<EmptyState
					icon={<Mail size={32} aria-hidden="true" />}
					title={t('EMAIL_FILTER_EMPTY_TITLE')}
					description={t('EMAIL_FILTER_EMPTY_DESCRIPTION')}
					actions={
						<Button size="small" variant="outlined" onClick={clearFilter}>
							{t('EMAIL_FILTER_CLEAR')}
						</Button>
					}
				/>
			);
		}
		return (
			<EmptyState
				icon={<Mail size={32} aria-hidden="true" />}
				title={t('EMAIL_EMPTY_TITLE')}
				description={t('EMAIL_EMPTY_DESCRIPTION')}
			/>
		);
	};
	const isFilterBarVisible =
		!isStatusLoading && !isStatusError && isIntegrationEnabled && !hasNoLinkedAccounts;

	const renderBody = () => {
		if (isStatusLoading || isLoading) {
			return (
				<div className={styles.state}>
					<CircularProgress size={20} />
					<span>{t('EMAIL_LOADING')}</span>
				</div>
			);
		}
		if (isStatusError) {
			return (
				<ErrorState
					title={t('EMAIL_LOAD_ERROR')}
					backendMessage={statusErrorMessage}
					onRetry={retryStatus}
				/>
			);
		}
		if (!isIntegrationEnabled) {
			return (
				<EmptyState
					icon={<Mail size={32} aria-hidden="true" />}
					title={t('EMAIL_DISABLED_TITLE')}
					description={t('EMAIL_DISABLED_DESCRIPTION')}
					actions={openSettingsAction}
				/>
			);
		}
		if (hasNoLinkedAccounts) {
			return (
				<EmptyState
					icon={<Mail size={32} aria-hidden="true" />}
					title={t('EMAIL_NO_ACCOUNTS_TITLE')}
					description={t('EMAIL_NO_ACCOUNTS_DESCRIPTION')}
					actions={openSettingsAction}
				/>
			);
		}
		return (
			<ListFeedback
				isEmpty={messages.length === 0}
				isError={isError}
				isNextPageError={isNextPageError}
				errorTitle={t('EMAIL_LOAD_ERROR')}
				errorMessage={errorMessage}
				onRetry={retryFailedPage}
				hasNextPage={hasNextPage}
				isFetchingNextPage={isFetchingNextPage}
				onLoadMore={fetchNextPage}
				emptyState={renderEmptyState()}
			>
				<ul className={styles.list} aria-label={t('NAV_EMAIL')}>
					{messages.map((message) => (
						<EmailMessageRow
							key={message.id}
							message={message}
							isFocused={message.id === focusedMessageId}
							accountAddress={accountAddressesById.get(message.account_id)}
						/>
					))}
				</ul>
				{isListFullyLoaded ? (
					<p className={styles.listEndTotal}>
						{t('EMAIL_TOTAL', { count: String(messages.length) })}
					</p>
				) : null}
			</ListFeedback>
		);
	};

	return (
		<PageContainer>
			<PageHeader
				title={t('NAV_EMAIL')}
				subtitle={t('EMAIL_PAGE_DESCRIPTION')}
				actions={
					<Button
						size="small"
						variant="outlined"
						startIcon={<RefreshCw size={16} />}
						onClick={reload}
					>
						{t('EMAIL_RELOAD')}
					</Button>
				}
			/>
			{isFilterBarVisible ? (
				<EmailFilterBar filter={filter} accounts={accounts} onChange={changeFilter} />
			) : null}
			{isFilterBarVisible && focusedMessageId !== undefined ? (
				<EmailFocusedMessagePanel
					messageId={focusedMessageId}
					onClose={closeFocusedMessage}
				/>
			) : null}
			{renderBody()}
		</PageContainer>
	);
};

export default EmailScreen;
