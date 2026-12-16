jest.mock('./index', () => ({
	apiBase: {
		get: jest.fn(),
		put: jest.fn(),
		post: jest.fn(),
	},
}));

import { apiBase } from './index';
import {
	getAIProviders,
	getClaudeCLIStatus,
	testClaudeCLIProvider,
	updateAIProvider,
} from './aiProviders';

const mockedApi = apiBase as unknown as {
	get: jest.Mock;
	put: jest.Mock;
	post: jest.Mock;
};

describe('service/aiProviders', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	it('gets providers', async () => {
		const response = [{ name: 'ollama', enabled: true, model: 'llama3.1' }];
		mockedApi.get.mockResolvedValue({ data: response });

		const result = await getAIProviders();

		expect(mockedApi.get).toHaveBeenCalledWith('/ai/providers');
		expect(result).toEqual(response);
	});

	it('updates a provider', async () => {
		const request = {
			enabled: true,
			model: 'qwen2.5',
			base_url: 'http://localhost:11434',
			priority: 0,
			params: {},
		};
		const response = { name: 'ollama', ...request };
		mockedApi.put.mockResolvedValue({ data: response });

		const result = await updateAIProvider('ollama', request);

		expect(mockedApi.put).toHaveBeenCalledWith('/ai/providers/ollama', request);
		expect(result).toEqual(response);
	});

	it('updates the claude_cli provider sending the new params in the exact body', async () => {
		const request = {
			enabled: true,
			model: '',
			base_url: '',
			priority: 4,
			params: {
				timeout_seconds: 300,
				batch_size: 25,
				binary_path: 'claude',
				config_dir: '/home/owner/.claude',
				allowed_functions: ['image_classification', 'assistant_chat'],
			},
		};
		mockedApi.put.mockResolvedValue({ data: { name: 'claude_cli', ...request } });

		await updateAIProvider('claude_cli', request);

		expect(mockedApi.put).toHaveBeenCalledWith('/ai/providers/claude_cli', request);
	});

	it('tests the claude_cli provider with a POST and no body', async () => {
		mockedApi.post.mockResolvedValue({ data: { ok: true, version: '2.1.0', model: 'sonnet' } });

		const testResult = await testClaudeCLIProvider();

		expect(mockedApi.post).toHaveBeenCalledWith('/ai/providers/claude_cli/test');
		expect(testResult).toEqual({ ok: true, version: '2.1.0', model: 'sonnet' });
	});

	it('treats a null test body as a failed test', async () => {
		mockedApi.post.mockResolvedValue({ data: null });

		expect(await testClaudeCLIProvider()).toEqual({ ok: false });
	});

	it('gets the claude_cli status with a GET', async () => {
		const status = { enabled: true, available: false, unavailable_until: '2026-12-16T17:30:00Z' };
		mockedApi.get.mockResolvedValue({ data: status });

		const result = await getClaudeCLIStatus();

		expect(mockedApi.get).toHaveBeenCalledWith('/ai/providers/claude_cli/status');
		expect(result).toEqual(status);
	});

	it('treats a null status body as disabled and unavailable', async () => {
		mockedApi.get.mockResolvedValue({ data: null });

		expect(await getClaudeCLIStatus()).toEqual({ enabled: false, available: false });
	});
});
