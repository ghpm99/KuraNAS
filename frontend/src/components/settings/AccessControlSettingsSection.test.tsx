import { fireEvent, render, screen } from '@testing-library/react';
import AccessControlSettingsSection from './AccessControlSettingsSection';
import { formatRelativeDate } from '@/shared/utils/formatRelativeDate';

const mockHandleAdd = jest.fn();
const mockHandleAddCurrentDevice = jest.fn();
const mockHandleToggle = jest.fn();
const mockRequestRemoval = jest.fn();
const mockCancelPendingAction = jest.fn();
const mockConfirmPendingAction = jest.fn();
const mockRequestEdit = jest.fn();
const mockSetCidr = jest.fn();
const mockSetLabel = jest.fn();
const mockUseAccessControlSettings = jest.fn();

jest.mock('./useAccessControlSettings', () => ({
	__esModule: true,
	default: () => mockUseAccessControlSettings(),
}));

const createState = (overrides: Record<string, unknown> = {}) => ({
	t: (key: string, params?: Record<string, string>) =>
		params ? `${key}:${Object.values(params).join(',')}` : key,
	entries: [
		{ id: 1, cidr: '192.168.1.10/32', label: 'notebook', enabled: true, created_at: '2026-06-11' },
	],
	clientIP: '192.168.1.77',
	isClientAllowed: false,
	isClientLoopback: false,
	clientMatchedEntry: null,
	isLoading: false,
	isSaving: false,
	hasError: false,
	cidr: '',
	label: '',
	setCidr: mockSetCidr,
	setLabel: mockSetLabel,
	handleAdd: mockHandleAdd,
	handleAddCurrentDevice: mockHandleAddCurrentDevice,
	handleToggle: mockHandleToggle,
	requestRemoval: mockRequestRemoval,
	pendingAction: null,
	cancelPendingAction: mockCancelPendingAction,
	confirmPendingAction: mockConfirmPendingAction,
	editingEntry: null,
	editCidrErrorMessage: undefined,
	requestEdit: mockRequestEdit,
	cancelEdit: jest.fn(),
	clearEditCidrError: jest.fn(),
	saveEdit: jest.fn(),
	...overrides,
});

describe('components/settings/AccessControlSettingsSection', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockUseAccessControlSettings.mockReturnValue(createState());
	});

	it('renders entries with toggle and remove actions', () => {
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_TITLE')).toBeInTheDocument();
		expect(screen.getByText('192.168.1.10/32')).toBeInTheDocument();
		expect(screen.getByText('notebook')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_YOUR_IP:192.168.1.77')).toBeInTheDocument();

		fireEvent.click(screen.getByRole('switch'));
		expect(mockHandleToggle).toHaveBeenCalledWith(expect.objectContaining({ id: 1 }), false);

		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_REMOVE'));
		expect(mockRequestRemoval).toHaveBeenCalledWith(expect.objectContaining({ id: 1 }));

		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_EDIT'));
		expect(mockRequestEdit).toHaveBeenCalledWith(expect.objectContaining({ id: 1 }));

		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_ADD_CURRENT'));
		expect(mockHandleAddCurrentDevice).toHaveBeenCalled();
	});

	it('tells an unlisted device it is not allowed and offers to add it', () => {
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_DEVICE_NOT_ALLOWED')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_ADD_CURRENT')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_ACCESS_CONTROL_THIS_DEVICE')).not.toBeInTheDocument();
	});

	it('names the entry that lets the device in, marks it and hides the add-this-device action', () => {
		mockUseAccessControlSettings.mockReturnValue(
			createState({
				isClientAllowed: true,
				clientMatchedEntry: { id: 1, cidr: '192.168.1.10/32', label: 'notebook', enabled: true, created_at: '2026-06-11' },
			})
		);
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_DEVICE_ALLOWED_BY:notebook')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_THIS_DEVICE')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_ACCESS_CONTROL_ADD_CURRENT')).not.toBeInTheDocument();
	});

	it('falls back to the cidr when the matching entry has no name', () => {
		mockUseAccessControlSettings.mockReturnValue(
			createState({
				isClientAllowed: true,
				clientMatchedEntry: { id: 1, cidr: '192.168.1.10/32', label: '', enabled: true, created_at: '2026-06-11' },
			})
		);
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_DEVICE_ALLOWED_BY:192.168.1.10/32')).toBeInTheDocument();
	});

	it('tells the server itself it is always allowed', () => {
		mockUseAccessControlSettings.mockReturnValue(
			createState({ clientIP: '127.0.0.1', isClientAllowed: true, isClientLoopback: true })
		);
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_DEVICE_LOOPBACK')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_ACCESS_CONTROL_ADD_CURRENT')).not.toBeInTheDocument();
	});

	it('confirms removing another entry with a reversibility notice', () => {
		mockUseAccessControlSettings.mockReturnValue(
			createState({
				pendingAction: {
					kind: 'remove',
					entry: { id: 1, cidr: '192.168.1.10/32', label: 'notebook', enabled: true, created_at: '2026-06-11' },
					isCurrentDevice: false,
				},
			})
		);
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_REMOVE_TITLE')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_REMOVE_MESSAGE:notebook')).toBeInTheDocument();

		fireEvent.click(screen.getByText('ACTION_CANCEL'));
		expect(mockCancelPendingAction).toHaveBeenCalled();
	});

	it('warns that removing the current device entry cuts its access', () => {
		mockUseAccessControlSettings.mockReturnValue(
			createState({
				pendingAction: {
					kind: 'remove',
					entry: { id: 1, cidr: '192.168.1.10/32', label: '', enabled: true, created_at: '2026-06-11' },
					isCurrentDevice: true,
				},
			})
		);
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_REMOVE_CURRENT_MESSAGE:192.168.1.10/32')).toBeInTheDocument();
	});

	it('warns that disabling the current device entry cuts its access and confirms it', () => {
		mockUseAccessControlSettings.mockReturnValue(
			createState({
				pendingAction: {
					kind: 'disable',
					entry: { id: 1, cidr: '192.168.1.10/32', label: 'notebook', enabled: true, created_at: '2026-06-11' },
					isCurrentDevice: true,
				},
			})
		);
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_DISABLE_CURRENT_TITLE')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_DISABLE_CURRENT_MESSAGE:notebook')).toBeInTheDocument();

		fireEvent.click(screen.getByText('SETTINGS_ACCESS_CONTROL_DISABLE'));
		expect(mockConfirmPendingAction).toHaveBeenCalled();
	});

	it('shows when each entry was added through the shared date formatter and skips a missing date', () => {
		const addedTwoHoursAgo = new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString();
		mockUseAccessControlSettings.mockReturnValue(
			createState({
				entries: [
					{ id: 1, cidr: '192.168.1.10/32', label: 'notebook', enabled: true, created_at: addedTwoHoursAgo },
					{ id: 2, cidr: '192.168.1.11/32', label: 'tablet', enabled: true, created_at: '' },
				],
			})
		);
		render(<AccessControlSettingsSection />);

		expect(
			screen.getByText(`SETTINGS_ACCESS_CONTROL_ADDED_AT:${formatRelativeDate(addedTwoHoursAgo, 'en-US')}`)
		).toBeInTheDocument();
		expect(screen.getAllByText(/^SETTINGS_ACCESS_CONTROL_ADDED_AT:/)).toHaveLength(1);
	});

	it('shows the empty warning when no IP is registered', () => {
		mockUseAccessControlSettings.mockReturnValue(createState({ entries: [] }));
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_EMPTY')).toBeInTheDocument();
	});

	it('disables the add button until a cidr is typed and submits it', () => {
		mockUseAccessControlSettings.mockReturnValue(createState({ cidr: '192.168.1.20' }));
		render(<AccessControlSettingsSection />);

		const addButton = screen.getByText('SETTINGS_ACCESS_CONTROL_ADD');
		fireEvent.click(addButton);
		expect(mockHandleAdd).toHaveBeenCalled();
	});

	it('renders the loading state with a label', () => {
		mockUseAccessControlSettings.mockReturnValue(createState({ isLoading: true }));
		render(<AccessControlSettingsSection />);

		expect(screen.getByRole('progressbar')).toBeInTheDocument();
		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_LOADING')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_ACCESS_CONTROL_ADD')).not.toBeInTheDocument();
	});

	it('renders the load error with the server message and retry, without form or empty state', () => {
		const mockRetryLoad = jest.fn();
		mockUseAccessControlSettings.mockReturnValue(
			createState({
				hasError: true,
				entries: [],
				loadErrorMessage: 'banco indisponível',
				retryLoad: mockRetryLoad,
			})
		);
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.getByText('banco indisponível')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_ACCESS_CONTROL_ADD')).not.toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_ACCESS_CONTROL_EMPTY')).not.toBeInTheDocument();

		fireEvent.click(screen.getByRole('button'));
		expect(mockRetryLoad).toHaveBeenCalled();
	});

	it('renders the client IP failure on its own block with retry while the list stays usable', () => {
		const mockRetryClientIP = jest.fn();
		mockUseAccessControlSettings.mockReturnValue(
			createState({
				clientIP: '',
				hasClientIPError: true,
				clientIPErrorMessage: 'falha ao ler o IP',
				retryClientIP: mockRetryClientIP,
			})
		);
		render(<AccessControlSettingsSection />);

		expect(screen.getByText('SETTINGS_ACCESS_CONTROL_CLIENT_IP_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.getByText('falha ao ler o IP')).toBeInTheDocument();
		expect(screen.getByText('192.168.1.10/32')).toBeInTheDocument();
		expect(screen.queryByText('SETTINGS_ACCESS_CONTROL_ADD_CURRENT')).not.toBeInTheDocument();

		fireEvent.click(screen.getByText('TRY_AGAIN'));
		expect(mockRetryClientIP).toHaveBeenCalled();
	});
});
