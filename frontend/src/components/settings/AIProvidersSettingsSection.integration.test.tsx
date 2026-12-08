import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { SnackbarProvider } from 'notistack';
import { MemoryRouter } from 'react-router-dom';
import AIProvidersSettingsSection from './AIProvidersSettingsSection';
import { apiBase } from '@/service';
import { textInputDebounceMs } from './useSettingsAutoSave';

jest.mock('@/service', () => ({
	apiBase: { get: jest.fn(), post: jest.fn(), put: jest.fn(), delete: jest.fn() },
}));

jest.mock('@/components/i18n/provider/i18nContext', () => ({
	__esModule: true,
	default: () => ({ t: (key: string) => key }),
}));

const mockedApi = apiBase as unknown as {
	get: jest.Mock;
	post: jest.Mock;
	put: jest.Mock;
	delete: jest.Mock;
};

const ollamaProvider = {
	name: 'ollama',
	enabled: true,
	model: 'llama3',
	base_url: 'http://localhost:11434',
	priority: 1,
	params: { timeout_seconds: 120, keep_alive: '5m' },
	requires_api_key: false,
	api_key_configured: false,
};

const openaiProvider = {
	name: 'openai',
	enabled: false,
	model: 'gpt-4o-mini',
	base_url: 'https://api.openai.com/v1',
	priority: 2,
	params: { timeout_seconds: 30, max_retries: 4 },
	requires_api_key: true,
	api_key_configured: true,
};

const ollamaStatus = {
	reachable: true,
	version: '0.5.0',
	base_url: 'http://localhost:11434',
	models: [{ name: 'llama3.1', size: 1000000, parameter_size: '7B', quantization_level: 'Q4' }],
};

const renderSection = () => {
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
	return render(
		<QueryClientProvider client={client}>
			<SnackbarProvider>
				<MemoryRouter>
					<AIProvidersSettingsSection />
				</MemoryRouter>
			</SnackbarProvider>
		</QueryClientProvider>
	);
};

describe('components/settings/AIProvidersSettingsSection (seam)', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedApi.get.mockImplementation((url: string) => {
			if (url === '/ai/providers') return Promise.resolve({ data: [ollamaProvider, openaiProvider] });
			if (url === '/ai/ollama/status') return Promise.resolve({ data: ollamaStatus });
			if (url.startsWith('/jobs/')) return Promise.resolve({ data: { id: 5, status: 'running' } });
			return Promise.reject(new Error(`unexpected GET ${url}`));
		});
		mockedApi.put.mockResolvedValue({ data: ollamaProvider });
		mockedApi.post.mockResolvedValue({ data: { job_id: 5 } });
		mockedApi.delete.mockResolvedValue({ data: undefined });
	});

	it('turning a provider switch on sends one PUT for that provider only and shows the saved status', async () => {
		mockedApi.put.mockResolvedValue({ data: { ...openaiProvider, enabled: true } });
		renderSection();
		const switches = await screen.findAllByRole('switch');

		fireEvent.click(switches[1]!);

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
		expect(mockedApi.put).toHaveBeenCalledWith('/ai/providers/openai', {
			enabled: true,
			model: 'gpt-4o-mini',
			base_url: 'https://api.openai.com/v1',
			priority: 2,
			params: { timeout_seconds: 30, max_retries: 4 },
		});
		expect(await screen.findByText('SETTINGS_SAVE_STATUS_SAVED')).toBeInTheDocument();
	});

	it('typing a model sends a single debounced PUT with the whole request', async () => {
		jest.useFakeTimers();
		renderSection();
		const modelInputs = await screen.findAllByLabelText('AI_PROVIDERS_MODEL');

		fireEvent.change(modelInputs[0]!, { target: { value: 'llama3.' } });
		fireEvent.change(modelInputs[0]!, { target: { value: 'llama3.1' } });
		expect(mockedApi.put).not.toHaveBeenCalled();
		await act(async () => {
			jest.advanceTimersByTime(textInputDebounceMs);
		});

		await waitFor(() => expect(mockedApi.put).toHaveBeenCalledTimes(1));
		expect(mockedApi.put).toHaveBeenCalledWith('/ai/providers/ollama', {
			enabled: true,
			model: 'llama3.1',
			base_url: 'http://localhost:11434',
			priority: 1,
			params: { timeout_seconds: 120, keep_alive: '5m' },
		});
		jest.useRealTimers();
	});

	it('editing the timeout and keep alive rebuilds the nested params', async () => {
		renderSection();
		const timeoutInput = (await screen.findAllByLabelText('AI_PROVIDERS_TIMEOUT'))[0]!;

		fireEvent.change(timeoutInput, { target: { value: '300' } });
		fireEvent.blur(timeoutInput);

		await waitFor(() =>
			expect(mockedApi.put).toHaveBeenCalledWith(
				'/ai/providers/ollama',
				expect.objectContaining({ params: { timeout_seconds: 300, keep_alive: '5m' } })
			)
		);
	});

	it('a negative priority is not sent and shows the field as invalid', async () => {
		renderSection();
		const priorityInput = (await screen.findAllByLabelText('AI_PROVIDERS_PRIORITY'))[0]!;

		fireEvent.change(priorityInput, { target: { value: '-1' } });
		fireEvent.blur(priorityInput);

		expect(priorityInput).toHaveAttribute('aria-invalid', 'true');
		expect(mockedApi.put).not.toHaveBeenCalled();
	});

	it('a refused save reverts the field to the stored value and shows the server message', async () => {
		mockedApi.put.mockRejectedValue({ response: { status: 400, data: { error: 'modelo recusado' } } });
		renderSection();
		const modelInput = (await screen.findAllByLabelText('AI_PROVIDERS_MODEL'))[0]!;

		fireEvent.change(modelInput, { target: { value: 'invalido' } });
		fireEvent.blur(modelInput);

		expect(await screen.findByText('modelo recusado')).toBeInTheDocument();
		await waitFor(() => expect(modelInput).toHaveValue('llama3'));
	});

	it('pulling a model issues POST /ai/ollama/models/pull with the typed model', async () => {
		renderSection();
		const pullInput = await screen.findByLabelText('AI_OLLAMA_PULL_PLACEHOLDER');

		fireEvent.change(pullInput, { target: { value: 'mistral' } });
		fireEvent.click(screen.getByText('AI_OLLAMA_PULL'));

		await waitFor(() =>
			expect(mockedApi.post).toHaveBeenCalledWith('/ai/ollama/models/pull', { model: 'mistral' })
		);
	});

	it('shows the job detail link only after a pull starts', async () => {
		renderSection();
		const pullInput = await screen.findByLabelText('AI_OLLAMA_PULL_PLACEHOLDER');
		expect(screen.queryByText('JOBS_VIEW_TASK')).toBeNull();

		fireEvent.change(pullInput, { target: { value: 'mistral' } });
		fireEvent.click(screen.getByText('AI_OLLAMA_PULL'));

		const link = await screen.findByText('JOBS_VIEW_TASK');
		expect(link.closest('a')?.getAttribute('href')).toBe('/jobs/5');
	});

	it('deleting a model issues DELETE /ai/ollama/models/:name', async () => {
		renderSection();
		await screen.findByText('llama3.1');

		fireEvent.click(screen.getByText('AI_OLLAMA_DELETE_MODEL'));

		await waitFor(() =>
			expect(mockedApi.delete).toHaveBeenCalledWith('/ai/ollama/models/llama3.1')
		);
	});
});
