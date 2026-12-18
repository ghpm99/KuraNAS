import { fireEvent, render, screen } from '@testing-library/react';
import AutoShutdownSettingsSection from './AutoShutdownSettingsSection';
import { formatDateTime } from '@/shared/utils/formatDateTime';

const mockChangeField = jest.fn();
const mockChangeTextField = jest.fn();
const mockFlushPendingValues = jest.fn();
const mockHandleSuggest = jest.fn();
const mockRetryLoad = jest.fn();
const mockUseAutoShutdownSettings = jest.fn();

jest.mock('./AutoShutdownLastRun', () => ({
	__esModule: true,
	default: ({ scheduleVersion }: { scheduleVersion: string | null }) => (
		<p>{`last-run:${scheduleVersion}`}</p>
	),
}));

jest.mock('./useAutoShutdownSettings', () => ({
	__esModule: true,
	default: () => mockUseAutoShutdownSettings(),
}));

const createState = (overrides: Record<string, unknown> = {}) => ({
	t: (key: string, vars?: Record<string, string>) =>
		vars ? `${key}:${JSON.stringify(vars)}` : key,
	form: {
		enabled: true,
		time: '03:00',
		grace_period_seconds: 60,
	},
	nextRunAt: '2026-12-08T03:00:00-03:00',
	suggestion: null,
	isLoading: false,
	isSuggesting: false,
	hasError: false,
	loadError: null,
	retryLoad: mockRetryLoad,
	saveStatus: 'idle',
	sectionError: undefined,
	getFieldError: () => undefined,
	changeField: mockChangeField,
	changeTextField: mockChangeTextField,
	flushPendingValues: mockFlushPendingValues,
	handleSuggest: mockHandleSuggest,
	...overrides,
});

describe('components/settings/AutoShutdownSettingsSection', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockUseAutoShutdownSettings.mockReturnValue(createState());
	});

	it('renders the title and the enable toggle', () => {
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByText('SETTINGS_AUTO_SHUTDOWN_TITLE')).toBeInTheDocument();
		expect(screen.getByRole('switch')).toBeInTheDocument();
	});

	it('feeds the last run line with the next run as its refresh key', () => {
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByText('last-run:2026-12-08T03:00:00-03:00')).toBeInTheDocument();
	});

	it('forwards form edits to the hook', () => {
		render(<AutoShutdownSettingsSection />);

		fireEvent.click(screen.getByRole('switch'));
		expect(mockChangeField).toHaveBeenCalledWith('enabled', false);

		const grace = screen.getByRole('spinbutton');
		fireEvent.change(grace, { target: { value: '120' } });
		expect(mockChangeTextField).toHaveBeenCalledWith('grace_period_seconds', 120);
		fireEvent.blur(grace);
		expect(mockFlushPendingValues).toHaveBeenCalled();
	});

	it('triggers the suggest action and has no save button', () => {
		render(<AutoShutdownSettingsSection />);

		fireEvent.click(screen.getByText('SETTINGS_AUTO_SHUTDOWN_SUGGEST_BUTTON'));
		expect(mockHandleSuggest).toHaveBeenCalled();
		expect(screen.queryByRole('button', { name: /SAVE/ })).not.toBeInTheDocument();
	});

	it('shows the section error and the field errors from the hook', () => {
		mockUseAutoShutdownSettings.mockReturnValue(
			createState({
				sectionError: 'falha geral',
				getFieldError: (field: string) => (field === 'time' ? 'horário recusado' : undefined),
			})
		);
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByText('falha geral')).toBeInTheDocument();
		expect(screen.getByText('horário recusado')).toBeInTheDocument();
	});

	it('shows the suggestion hint with the sample size', () => {
		mockUseAutoShutdownSettings.mockReturnValue(
			createState({ suggestion: { available: true, time: '02:30', sample_size: 7 } })
		);
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByText(/SETTINGS_AUTO_SHUTDOWN_SUGGESTION:/)).toHaveTextContent('02:30');
		expect(screen.getByText(/SETTINGS_AUTO_SHUTDOWN_SUGGESTION:/)).toHaveTextContent('7');
	});

	it('shows the empty suggestion message when unavailable', () => {
		mockUseAutoShutdownSettings.mockReturnValue(
			createState({ suggestion: { available: false, time: '', sample_size: 1 } })
		);
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByText('SETTINGS_AUTO_SHUTDOWN_SUGGESTION_EMPTY')).toBeInTheDocument();
	});

	it('shows the range error when the grace period is invalid', () => {
		mockUseAutoShutdownSettings.mockReturnValue(
			createState({
				form: { enabled: true, time: '03:00', grace_period_seconds: 10 },
			})
		);
		render(<AutoShutdownSettingsSection />);

		expect(
			screen.getByText('SETTINGS_AUTO_SHUTDOWN_GRACE_INVALID:{"min":"30","max":"600"}')
		).toBeInTheDocument();
	});

	it('shows the saving status next to the title', () => {
		mockUseAutoShutdownSettings.mockReturnValue(createState({ saveStatus: 'saved' }));
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByRole('status')).toHaveTextContent('SETTINGS_SAVE_STATUS_SAVED');
	});

	it('disables the time/grace fields when the feature is off', () => {
		mockUseAutoShutdownSettings.mockReturnValue(
			createState({ form: { enabled: false, time: '03:00', grace_period_seconds: 60 } })
		);
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByRole('spinbutton')).toBeDisabled();
	});

	it('renders the loading state', () => {
		mockUseAutoShutdownSettings.mockReturnValue(createState({ isLoading: true }));
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByRole('progressbar')).toBeInTheDocument();
	});

	it('renders the load error with retry and no form', () => {
		mockUseAutoShutdownSettings.mockReturnValue(createState({ hasError: true }));
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByText('SETTINGS_AUTO_SHUTDOWN_LOAD_ERROR')).toBeInTheDocument();
		expect(screen.queryByRole('checkbox')).not.toBeInTheDocument();

		fireEvent.click(screen.getByText('SETTINGS_SECTION_RETRY'));

		expect(mockRetryLoad).toHaveBeenCalledTimes(1);
	});

	it('shows the warning notice and the next execution when enabled', () => {
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByText('SETTINGS_AUTO_SHUTDOWN_WARNING_NOTICE')).toBeInTheDocument();
		const expectedDateTime = formatDateTime('2026-12-08T03:00:00-03:00', 'en-US');
		expect(screen.getByText(/SETTINGS_AUTO_SHUTDOWN_NEXT_RUN:/)).toHaveTextContent(
			expectedDateTime
		);
	});

	it('shows no next execution when the shutdown is disabled', () => {
		mockUseAutoShutdownSettings.mockReturnValue(
			createState({
				nextRunAt: null,
				form: { enabled: false, time: '03:00', grace_period_seconds: 60 },
			})
		);
		render(<AutoShutdownSettingsSection />);

		expect(screen.getByText('SETTINGS_AUTO_SHUTDOWN_NEXT_RUN_NONE')).toBeInTheDocument();
	});
});
