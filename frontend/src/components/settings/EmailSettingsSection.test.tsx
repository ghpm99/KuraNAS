import { fireEvent, render, screen, within } from '@testing-library/react';
import { formatDateTime } from '@/shared/utils/formatDateTime';
import EmailSettingsSection from './EmailSettingsSection';

const mockHandleLinkGoogle = jest.fn();
const mockHandleLinkMicrosoft = jest.fn();
const mockHandleToggleSync = jest.fn();
const mockHandleSyncNow = jest.fn();
const mockHandleRemove = jest.fn();
const mockHandleChangeProvider = jest.fn();
const mockRetryStatus = jest.fn();
const mockRetryProvider = jest.fn();
const mockUseEmailSettings = jest.fn();

jest.mock('./useEmailSettings', () => ({
	__esModule: true,
	default: () => mockUseEmailSettings(),
	isCloudEmailProvider: (provider: string) => provider === 'openai' || provider === 'anthropic',
}));

const sampleAccounts = [
	{
		id: 1,
		provider: 'google',
		address: 'owner@gmail.com',
		display_name: 'Owner',
		status: 'linked',
		sync_enabled: true,
		last_sync_at: null,
		last_error: '',
		created_at: '2026-06-12',
	},
	{
		id: 2,
		provider: 'microsoft',
		address: 'owner@hotmail.com',
		display_name: 'Owner',
		status: 'reauth_required',
		sync_enabled: false,
		last_sync_at: null,
		last_error: 'invalid_grant',
		created_at: '2026-06-12',
	},
];

const createState = (overrides: Record<string, unknown> = {}) => ({
	t: (key: string, variables?: Record<string, string>) =>
		variables ? `${key}|${Object.values(variables).join('|')}` : key,
	accounts: sampleAccounts,
	isLoading: false,
	isIntegrationEnabled: true,
	isGoogleConfigured: true,
	isMicrosoftConfigured: true,
	hasStatusError: false,
	statusError: undefined,
	retryStatus: mockRetryStatus,
	pendingSyncToggleAccountId: null,
	pendingRemovalAccountId: null,
	hasError: false,
	loadErrorMessage: '',
	deviceCode: null,
	deviceStatus: null,
	aiProvider: 'ollama',
	isProviderLoading: false,
	hasProviderError: false,
	providerError: undefined,
	retryProvider: mockRetryProvider,
	isProviderSaving: false,
	handleLinkGoogle: mockHandleLinkGoogle,
	handleLinkMicrosoft: mockHandleLinkMicrosoft,
	handleToggleSync: mockHandleToggleSync,
	handleSyncNow: mockHandleSyncNow,
	handleRemove: mockHandleRemove,
	syncingAccountId: null,
	handleChangeProvider: mockHandleChangeProvider,
	...overrides,
});

describe('components/settings/EmailSettingsSection', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockUseEmailSettings.mockReturnValue(createState());
	});

	it('renders the linked accounts with status chips', () => {
		render(<EmailSettingsSection />);

		expect(screen.getByText('SETTINGS_EMAIL_TITLE')).toBeInTheDocument();
		expect(screen.getByText('owner@gmail.com')).toBeInTheDocument();
		expect(screen.getByText('owner@hotmail.com')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_EMAIL_STATUS_LINKED')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_EMAIL_STATUS_REAUTH_REQUIRED')).toBeInTheDocument();
		expect(screen.getByText('invalid_grant')).toBeInTheDocument();
	});

	it('starts each link flow from its button', () => {
		render(<EmailSettingsSection />);

		fireEvent.click(screen.getByText('SETTINGS_EMAIL_ADD_GOOGLE'));
		expect(mockHandleLinkGoogle).toHaveBeenCalled();

		fireEvent.click(screen.getByText('SETTINGS_EMAIL_ADD_MICROSOFT'));
		expect(mockHandleLinkMicrosoft).toHaveBeenCalled();
	});

	it('toggles sync and removes accounts', () => {
		render(<EmailSettingsSection />);

		const switches = screen.getAllByRole('switch');
		fireEvent.click(switches[0]!);
		expect(mockHandleToggleSync).toHaveBeenCalledWith(1, false);
	});

	it('asks for confirmation before removing and calls nothing on cancel', () => {
		render(<EmailSettingsSection />);

		fireEvent.click(screen.getAllByText('SETTINGS_EMAIL_REMOVE')[1]!);
		expect(
			screen.getByText('SETTINGS_EMAIL_REMOVE_CONFIRM_MESSAGE|owner@hotmail.com')
		).toBeInTheDocument();
		expect(mockHandleRemove).not.toHaveBeenCalled();

		fireEvent.click(screen.getByRole('button', { name: 'ACTION_CANCEL' }));
		expect(mockHandleRemove).not.toHaveBeenCalled();
	});

	it('removes the account only after confirming', () => {
		render(<EmailSettingsSection />);

		fireEvent.click(screen.getAllByText('SETTINGS_EMAIL_REMOVE')[1]!);
		const dialog = screen.getByRole('dialog');
		fireEvent.click(within(dialog).getByRole('button', { name: 'SETTINGS_EMAIL_REMOVE' }));

		expect(mockHandleRemove).toHaveBeenCalledWith(2);
	});

	it('shows the translated provider and the last sync moment or never', () => {
		const lastSyncAt = '2026-06-12T15:30:00Z';
		mockUseEmailSettings.mockReturnValue(
			createState({
				accounts: [{ ...sampleAccounts[0], last_sync_at: lastSyncAt }, sampleAccounts[1]],
			})
		);
		render(<EmailSettingsSection />);

		expect(screen.getByText('SETTINGS_EMAIL_PROVIDER_GOOGLE')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_EMAIL_PROVIDER_MICROSOFT')).toBeInTheDocument();
		expect(
			screen.getByText(`SETTINGS_EMAIL_LAST_SYNC|${formatDateTime(lastSyncAt, 'en-US')}`)
		).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_EMAIL_NEVER_SYNCED')).toBeInTheDocument();
	});

	it('syncs now only for accounts that are active and linked', () => {
		render(<EmailSettingsSection />);

		const syncButtons = screen.getAllByRole('button', { name: 'SETTINGS_EMAIL_SYNC_NOW' });
		expect(syncButtons[0]).toBeEnabled();
		expect(syncButtons[1]).toBeDisabled();

		fireEvent.click(syncButtons[0]!);
		expect(mockHandleSyncNow).toHaveBeenCalledWith(1);
	});

	it('disables sync now for a paused account and while its own sync is pending', () => {
		mockUseEmailSettings.mockReturnValue(
			createState({
				accounts: [
					{ ...sampleAccounts[0], sync_enabled: false },
					{ ...sampleAccounts[0], id: 3, address: 'third@gmail.com' },
				],
				syncingAccountId: 3,
			})
		);
		render(<EmailSettingsSection />);

		const syncButtons = screen.getAllByRole('button', { name: 'SETTINGS_EMAIL_SYNC_NOW' });
		expect(syncButtons[0]).toBeDisabled();
		expect(syncButtons[1]).toBeDisabled();
	});

	it('offers relinking only for reauth_required accounts and opens that provider flow', () => {
		render(<EmailSettingsSection />);

		const relinkButtons = screen.getAllByRole('button', { name: 'SETTINGS_EMAIL_RELINK' });
		expect(relinkButtons).toHaveLength(1);
		fireEvent.click(relinkButtons[0]!);
		expect(mockHandleLinkMicrosoft).toHaveBeenCalledTimes(1);
		expect(mockHandleLinkGoogle).not.toHaveBeenCalled();
	});

	it('relinks a google account through the google flow and disables it when not configured', () => {
		const googleReauth = { ...sampleAccounts[0], status: 'reauth_required' };
		mockUseEmailSettings.mockReturnValue(createState({ accounts: [googleReauth] }));
		const { unmount } = render(<EmailSettingsSection />);
		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_EMAIL_RELINK' }));
		expect(mockHandleLinkGoogle).toHaveBeenCalledTimes(1);
		unmount();

		mockUseEmailSettings.mockReturnValue(
			createState({ accounts: [googleReauth], isGoogleConfigured: false })
		);
		render(<EmailSettingsSection />);
		expect(screen.getByRole('button', { name: 'SETTINGS_EMAIL_RELINK' })).toBeDisabled();
	});

	it('shows the device code block while a microsoft link is pending', () => {
		mockUseEmailSettings.mockReturnValue(
			createState({
				deviceCode: {
					user_code: 'ABC123',
					verification_uri: 'https://microsoft.com/devicelogin',
					expires_in: 900,
					message: 'abra o link e digite o código',
				},
				deviceStatus: 'pending',
			})
		);
		render(<EmailSettingsSection />);

		expect(screen.getByText('abra o link e digite o código')).toBeInTheDocument();
		expect(screen.getByText('ABC123')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_EMAIL_DEVICE_PENDING')).toBeInTheDocument();
	});

	it('celebrates a finished device link', () => {
		mockUseEmailSettings.mockReturnValue(
			createState({
				deviceCode: {
					user_code: 'ABC123',
					verification_uri: 'v',
					expires_in: 900,
					message: 'm',
				},
				deviceStatus: 'linked',
			})
		);
		render(<EmailSettingsSection />);

		expect(screen.getByText('SETTINGS_EMAIL_DEVICE_LINKED')).toBeInTheDocument();
	});

	it('shows the empty warning without linked accounts', () => {
		mockUseEmailSettings.mockReturnValue(createState({ accounts: [] }));
		render(<EmailSettingsSection />);

		expect(screen.getByText('SETTINGS_EMAIL_NO_ACCOUNTS')).toBeInTheDocument();
	});

	it('renders the loading state', () => {
		mockUseEmailSettings.mockReturnValue(createState({ isLoading: true }));
		render(<EmailSettingsSection />);

		expect(screen.getByRole('progressbar')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_EMAIL_ADD_GOOGLE')).not.toBeInTheDocument();
	});

	it('renders the backend load error verbatim (feature disabled)', () => {
		mockUseEmailSettings.mockReturnValue(
			createState({ hasError: true, loadErrorMessage: 'integração desligada: sem chave' })
		);
		render(<EmailSettingsSection />);

		expect(screen.getByText('integração desligada: sem chave')).toBeInTheDocument();
	});

	it('does not warn about privacy for the local default provider', () => {
		render(<EmailSettingsSection />);

		expect(screen.getAllByText('SETTINGS_EMAIL_AI_PROVIDER').length).toBeGreaterThan(0);
		expect(
			screen.queryByText('SETTINGS_EMAIL_AI_PROVIDER_PRIVACY_WARNING')
		).not.toBeInTheDocument();
	});

	it('shows a loading indicator instead of an invented provider while the provider loads', () => {
		mockUseEmailSettings.mockReturnValue(
			createState({ aiProvider: undefined, isProviderLoading: true })
		);
		render(<EmailSettingsSection />);

		expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
		expect(screen.getByRole('progressbar')).toBeInTheDocument();
	});

	it('shows the provider failure with retry while keeping the accounts', () => {
		mockUseEmailSettings.mockReturnValue(
			createState({
				aiProvider: undefined,
				hasProviderError: true,
				providerError: { response: { data: { error: 'provedor indisponível' } } },
			})
		);
		render(<EmailSettingsSection />);

		expect(screen.getByText('provedor indisponível')).toBeInTheDocument();
		expect(screen.queryByRole('combobox')).not.toBeInTheDocument();
		expect(screen.getByText('owner@gmail.com')).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_SECTION_RETRY' }));
		expect(mockRetryProvider).toHaveBeenCalledTimes(1);
	});

	it('warns about privacy when a cloud provider is selected', () => {
		mockUseEmailSettings.mockReturnValue(createState({ aiProvider: 'openai' }));
		render(<EmailSettingsSection />);

		expect(screen.getByText('SETTINGS_EMAIL_AI_PROVIDER_PRIVACY_WARNING')).toBeInTheDocument();
	});

	it('disables the Google link with the reason when the Google client is missing', () => {
		mockUseEmailSettings.mockReturnValue(createState({ isGoogleConfigured: false }));
		render(<EmailSettingsSection />);

		expect(screen.getByRole('button', { name: 'SETTINGS_EMAIL_ADD_GOOGLE' })).toBeDisabled();
		expect(screen.getByText('SETTINGS_EMAIL_GOOGLE_NOT_CONFIGURED')).toBeInTheDocument();
		expect(screen.getByRole('button', { name: 'SETTINGS_EMAIL_ADD_MICROSOFT' })).toBeEnabled();
		expect(
			screen.queryByText('SETTINGS_EMAIL_MICROSOFT_NOT_CONFIGURED')
		).not.toBeInTheDocument();
	});

	it('disables the Microsoft link with the reason when the Microsoft client is missing', () => {
		mockUseEmailSettings.mockReturnValue(createState({ isMicrosoftConfigured: false }));
		render(<EmailSettingsSection />);

		expect(screen.getByRole('button', { name: 'SETTINGS_EMAIL_ADD_MICROSOFT' })).toBeDisabled();
		expect(screen.getByText('SETTINGS_EMAIL_MICROSOFT_NOT_CONFIGURED')).toBeInTheDocument();
	});

	it('explains the disabled integration without link buttons, accounts or provider choice', () => {
		mockUseEmailSettings.mockReturnValue(createState({ isIntegrationEnabled: false }));
		render(<EmailSettingsSection />);

		expect(screen.getByText('SETTINGS_EMAIL_DISABLED')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_EMAIL_ADD_GOOGLE')).not.toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_EMAIL_ADD_MICROSOFT')).not.toBeInTheDocument();
		expect(screen.queryByText('owner@gmail.com')).not.toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_EMAIL_AI_PROVIDER')).not.toBeInTheDocument();
	});

	it('shows the status failure with a retry action', () => {
		mockUseEmailSettings.mockReturnValue(
			createState({
				hasStatusError: true,
				statusError: { response: { data: { error: 'falhou' } } },
			})
		);
		render(<EmailSettingsSection />);

		expect(screen.getByText('falhou')).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'SETTINGS_SECTION_RETRY' }));
		expect(mockRetryStatus).toHaveBeenCalledTimes(1);
	});
});
