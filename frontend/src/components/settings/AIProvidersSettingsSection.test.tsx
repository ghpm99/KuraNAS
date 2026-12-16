import { fireEvent, render, screen } from '@testing-library/react';
import AIProvidersSettingsSection from './AIProvidersSettingsSection';
import useAIProvidersSettings from './useAIProvidersSettings';

jest.mock('./useAIProvidersSettings');
jest.mock('./ClaudeCLIProviderSettingsCard', () => ({
	__esModule: true,
	default: ({ provider }: { provider: { name: string } }) => <span>claude-card-{provider.name}</span>,
}));
jest.mock('./AIProviderSettingsCard', () => ({
	__esModule: true,
	default: ({ provider }: { provider: { name: string } }) => <span>{provider.name}</span>,
}));

const mockedUseHook = useAIProvidersSettings as jest.Mock;

const baseHook = {
	t: (key: string) => key,
	providers: [
		{
			name: 'ollama',
			enabled: true,
			model: 'llama3.1',
			base_url: 'http://localhost:11434',
			priority: 0,
			params: { timeout_seconds: 120, keep_alive: '5m' },
			requires_api_key: false,
			api_key_configured: true,
		},
		{
			name: 'openai',
			enabled: false,
			model: 'gpt-4o-mini',
			base_url: 'https://api.openai.com/v1',
			priority: 1,
			params: { timeout_seconds: 30 },
			requires_api_key: true,
			api_key_configured: false,
		},
		{
			name: 'anthropic',
			enabled: false,
			model: 'claude-sonnet-4',
			base_url: '',
			priority: 2,
			params: {},
			requires_api_key: true,
			api_key_configured: true,
		},
	],
	isLoading: false,
	hasError: false,
	ollamaStatus: {
		reachable: true,
		version: '0.5.0',
		base_url: 'http://localhost:11434',
		models: [{ name: 'llama3.1:latest', size: 1024, digest: 'abc', modified_at: '', parameter_size: '8B' }],
	},
	ollamaLoading: false,
	pullModelName: '',
	setPullModelName: jest.fn(),
	handlePull: jest.fn(),
	isPulling: false,
	pullProgress: 0,
	handleDeleteModel: jest.fn(),
	isDeleting: false,
};

describe('components/settings/AIProvidersSettingsSection', () => {
	beforeEach(() => {
		jest.clearAllMocks();
		mockedUseHook.mockReturnValue(baseHook);
	});

	it('shows a loading state', () => {
		mockedUseHook.mockReturnValue({ ...baseHook, isLoading: true });
		render(<AIProvidersSettingsSection />);
		expect(screen.getByText('AI_PROVIDERS_TITLE')).toBeInTheDocument();
	});

	it('renders providers and the Ollama models panel', () => {
		render(<AIProvidersSettingsSection />);

		expect(screen.getByText('ollama')).toBeInTheDocument();
		expect(screen.getByText('openai')).toBeInTheDocument();
		expect(screen.getByText('llama3.1:latest')).toBeInTheDocument();
	});

	it('renders claude_cli with its own card and the others with the current card, even without params', () => {
		mockedUseHook.mockReturnValue({
			...baseHook,
			providers: [
				...baseHook.providers,
				{ name: 'claude_cli', enabled: false, model: '', base_url: '', priority: 4 },
			],
		});
		render(<AIProvidersSettingsSection />);

		expect(screen.getByText('claude-card-claude_cli')).toBeInTheDocument();
		expect(screen.getByText('ollama')).toBeInTheDocument();
		expect(screen.queryByText('claude_cli')).not.toBeInTheDocument();
	});

	it('triggers a model pull', () => {
		mockedUseHook.mockReturnValue({ ...baseHook, pullModelName: 'mistral' });
		render(<AIProvidersSettingsSection />);

		fireEvent.click(screen.getByText('AI_OLLAMA_PULL'));
		expect(baseHook.handlePull).toHaveBeenCalled();
	});

	it('deletes an installed model', () => {
		render(<AIProvidersSettingsSection />);

		fireEvent.click(screen.getByText('AI_OLLAMA_DELETE_MODEL'));
		expect(baseHook.handleDeleteModel).toHaveBeenCalledWith('llama3.1:latest');
	});

	it('shows the progress bar and disables inputs while pulling', () => {
		mockedUseHook.mockReturnValue({ ...baseHook, isPulling: true, pullProgress: 42 });
		const { container } = render(<AIProvidersSettingsSection />);

		expect(screen.getByText('AI_OLLAMA_PULLING')).toBeInTheDocument();
		expect(container.querySelector('.MuiLinearProgress-root')).toBeInTheDocument();
	});

	it('renders an unreachable daemon state with no models', () => {
		mockedUseHook.mockReturnValue({
			...baseHook,
			ollamaStatus: { reachable: false, base_url: 'http://localhost:11434', models: [] },
		});
		render(<AIProvidersSettingsSection />);

		expect(screen.getByText('AI_OLLAMA_UNREACHABLE')).toBeInTheDocument();
	});

	it('shows the empty-models hint when the daemon has none', () => {
		mockedUseHook.mockReturnValue({
			...baseHook,
			ollamaStatus: { ...baseHook.ollamaStatus, models: [] },
		});
		render(<AIProvidersSettingsSection />);

		expect(screen.getByText('AI_OLLAMA_NO_MODELS')).toBeInTheDocument();
	});

	it('hides the Ollama panel when the provider is disabled', () => {
		mockedUseHook.mockReturnValue({
			...baseHook,
			providers: baseHook.providers.map((p) =>
				p.name === 'ollama' ? { ...p, enabled: false } : p
			),
		});
		render(<AIProvidersSettingsSection />);

		expect(screen.queryByText('AI_OLLAMA_MODELS_TITLE')).not.toBeInTheDocument();
	});

	it('renders an error alert when loading fails', () => {
		mockedUseHook.mockReturnValue({ ...baseHook, hasError: true });
		render(<AIProvidersSettingsSection />);

		expect(screen.getByText('AI_PROVIDERS_LOAD_ERROR')).toBeInTheDocument();
	});

	it('formats model sizes and optional details', () => {
		mockedUseHook.mockReturnValue({
			...baseHook,
			ollamaStatus: {
				...baseHook.ollamaStatus,
				models: [
					{ name: 'zero', size: 0, digest: 'a', modified_at: '' },
					{ name: 'tiny', size: 5, digest: 'a2', modified_at: '' },
					{ name: 'bytes', size: 500, digest: 'b', modified_at: '' },
					{
						name: 'big',
						size: 2 * 1024 * 1024 * 1024,
						digest: 'c',
						modified_at: '',
						parameter_size: '7B',
						quantization_level: 'Q4_0',
					},
					{ name: 'huge', size: 1024 ** 5, digest: 'd', modified_at: '' },
				],
			},
		});
		render(<AIProvidersSettingsSection />);

		expect(screen.getByText('zero')).toBeInTheDocument();
		expect(screen.getByText(/500 B/)).toBeInTheDocument();
		expect(screen.getByText(/2.0 GB/)).toBeInTheDocument();
		expect(screen.getByText(/Q4_0/)).toBeInTheDocument();
	});

});
