import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ClaudeCLIProviderSettingsCard from './ClaudeCLIProviderSettingsCard';
import { getClaudeCLIStatus, testClaudeCLIProvider, updateAIProvider } from '@/service/aiProviders';
import type { AIProviderDto } from '@/types/aiProviders';

jest.mock('@/service/aiProviders');
jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({
		t: (key: string, options?: Record<string, string>) =>
			options ? `${key}|${Object.values(options).join('|')}` : key,
	}),
}));

const mockedUpdate = updateAIProvider as jest.Mock;
const mockedTest = testClaudeCLIProvider as jest.Mock;
const mockedStatus = getClaudeCLIStatus as jest.Mock;

const provider: AIProviderDto = {
	name: 'claude_cli',
	enabled: true,
	model: '',
	base_url: '',
	priority: 4,
	params: {
		timeout_seconds: 300,
		batch_size: 25,
		binary_path: 'claude',
		allowed_functions: ['image_classification'],
	},
	requires_api_key: false,
	api_key_configured: false,
};

const renderCard = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<ClaudeCLIProviderSettingsCard provider={provider} />
		</QueryClientProvider>
	);
};

describe('ClaudeCLIProviderSettingsCard', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedStatus.mockResolvedValue({ enabled: true, available: true });
		mockedUpdate.mockResolvedValue(provider);
	});

	it('saves the batch size with the whole params', async () => {
		renderCard();
		const batchInput = screen.getByLabelText('AI_CLAUDE_CLI_BATCH_SIZE');

		fireEvent.change(batchInput, { target: { value: '40' } });
		fireEvent.blur(batchInput);

		await waitFor(() => expect(mockedUpdate).toHaveBeenCalledTimes(1));
		expect(mockedUpdate).toHaveBeenCalledWith('claude_cli', {
			enabled: true,
			model: '',
			base_url: '',
			priority: 4,
			params: {
				timeout_seconds: 300,
				batch_size: 40,
				binary_path: 'claude',
				config_dir: undefined,
				allowed_functions: ['image_classification'],
			},
		});
	});

	it('saves the allowed functions when a checkbox is toggled', async () => {
		renderCard();

		fireEvent.click(screen.getByLabelText('AI_CLAUDE_CLI_FUNCTION_SEARCH_EXPANSION'));

		await waitFor(() => expect(mockedUpdate).toHaveBeenCalledTimes(1));
		expect(mockedUpdate.mock.calls[0][1].params.allowed_functions).toEqual([
			'image_classification',
			'search_expansion',
		]);
	});

	it('unchecks a function that was allowed', async () => {
		renderCard();

		fireEvent.click(screen.getByLabelText('AI_CLAUDE_CLI_FUNCTION_IMAGE_CLASSIFICATION'));

		await waitFor(() => expect(mockedUpdate).toHaveBeenCalledTimes(1));
		expect(mockedUpdate.mock.calls[0][1].params.allowed_functions).toEqual([]);
	});

	it('shows the backend 400 message as it arrives', async () => {
		mockedUpdate.mockRejectedValue({ response: { data: { error: 'Lote deve ficar entre 1 e 100' } } });
		renderCard();
		const batchInput = screen.getByLabelText('AI_CLAUDE_CLI_BATCH_SIZE');

		fireEvent.change(batchInput, { target: { value: '150' } });
		fireEvent.blur(batchInput);

		expect(await screen.findByText('Lote deve ficar entre 1 e 100')).toBeInTheDocument();
	});

	it('shows version and model after a successful test and reloads the status', async () => {
		mockedTest.mockResolvedValue({ ok: true, version: '2.1.0', model: 'sonnet' });
		renderCard();
		await waitFor(() => expect(mockedStatus).toHaveBeenCalledTimes(1));

		fireEvent.click(screen.getByRole('button', { name: 'AI_CLAUDE_CLI_TEST' }));

		expect(await screen.findByText('AI_CLAUDE_CLI_TEST_OK|2.1.0|sonnet')).toBeInTheDocument();
		await waitFor(() => expect(mockedStatus).toHaveBeenCalledTimes(2));
	});

	it('shows the backend message when the test fails', async () => {
		mockedTest.mockResolvedValue({ ok: false, reason: 'quota', message: 'Cota esgotada até 14:00' });
		renderCard();

		fireEvent.click(screen.getByRole('button', { name: 'AI_CLAUDE_CLI_TEST' }));

		expect(await screen.findByText('Cota esgotada até 14:00')).toBeInTheDocument();
	});

	it('falls back to a translated message when the failed test has no message', async () => {
		mockedTest.mockResolvedValue({ ok: false });
		renderCard();

		fireEvent.click(screen.getByRole('button', { name: 'AI_CLAUDE_CLI_TEST' }));

		expect(await screen.findByText('AI_CLAUDE_CLI_TEST_FAILED')).toBeInTheDocument();
	});

	it('shows the backend error text when the test request is rejected', async () => {
		mockedTest.mockRejectedValue({ response: { data: { error: 'Falha interna' } } });
		renderCard();

		fireEvent.click(screen.getByRole('button', { name: 'AI_CLAUDE_CLI_TEST' }));

		expect(await screen.findByText('Falha interna')).toBeInTheDocument();
	});

	it('uses the translated fallback when the rejected test has no backend text', async () => {
		mockedTest.mockRejectedValue(new Error('network'));
		renderCard();

		fireEvent.click(screen.getByRole('button', { name: 'AI_CLAUDE_CLI_TEST' }));

		expect(await screen.findByText('AI_CLAUDE_CLI_TEST_FAILED')).toBeInTheDocument();
	});

	it('shows the available situation with the last test', async () => {
		mockedStatus.mockResolvedValue({
			enabled: true,
			available: true,
			last_test: { ok: true, tested_at: '2026-12-16T12:00:00Z' },
		});
		renderCard();

		expect(await screen.findByText('AI_CLAUDE_CLI_STATUS_AVAILABLE')).toBeInTheDocument();
		expect(screen.getByText(/AI_CLAUDE_CLI_LAST_TEST_OK/)).toBeInTheDocument();
	});

	it('shows the failed last test', async () => {
		mockedStatus.mockResolvedValue({
			enabled: true,
			available: true,
			last_test: { ok: false, tested_at: '2026-12-16T12:00:00Z' },
		});
		renderCard();

		expect(await screen.findByText(/AI_CLAUDE_CLI_LAST_TEST_FAILED/)).toBeInTheDocument();
	});

	it('shows the unavailable-until time formatted in the local zone', async () => {
		const unavailableUntil = '2026-12-16T17:30:00Z';
		const expectedTime = new Intl.DateTimeFormat('en-US', {
			hour: '2-digit',
			minute: '2-digit',
		}).format(new Date(unavailableUntil));
		mockedStatus.mockResolvedValue({ enabled: true, available: false, unavailable_until: unavailableUntil });
		renderCard();

		expect(
			await screen.findByText(`AI_CLAUDE_CLI_STATUS_UNAVAILABLE_UNTIL|${expectedTime}`)
		).toBeInTheDocument();
	});

	it('shows plain unavailable when no time is known', async () => {
		mockedStatus.mockResolvedValue({ enabled: true, available: false });
		renderCard();

		expect(await screen.findByText('AI_CLAUDE_CLI_STATUS_UNAVAILABLE')).toBeInTheDocument();
	});

	it('shows disabled when the provider is off', async () => {
		mockedStatus.mockResolvedValue({ enabled: false, available: false });
		renderCard();

		expect(await screen.findByText('AI_CLAUDE_CLI_STATUS_DISABLED')).toBeInTheDocument();
	});

	it('shows a status error without breaking the card when the status request fails', async () => {
		mockedStatus.mockRejectedValue(new Error('down'));
		renderCard();

		expect(await screen.findByText('AI_CLAUDE_CLI_STATUS_ERROR')).toBeInTheDocument();
		expect(screen.getByRole('switch')).toBeInTheDocument();
	});

	it('toggles the provider switch and saves', async () => {
		renderCard();

		fireEvent.click(screen.getByRole('switch'));

		await waitFor(() => expect(mockedUpdate).toHaveBeenCalledTimes(1));
		expect(mockedUpdate.mock.calls[0][1].enabled).toBe(false);
	});
});
