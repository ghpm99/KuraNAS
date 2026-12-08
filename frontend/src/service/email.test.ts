jest.mock('./index', () => ({
	apiBase: {
		get: jest.fn(),
		post: jest.fn(),
		put: jest.fn(),
		delete: jest.fn(),
	},
}));

import { apiBase } from './index';
import {
	createGoogleAuthUrl,
	deleteEmailAccount,
	getEmailAccounts,
	getEmailMessages,
	getEmailMessageSummary,
	getEmailAiProvider,
	getEmailFeatureStatus,
	getMicrosoftDeviceCodeStatus,
	startMicrosoftDeviceCode,
	syncEmailAccountNow,
	updateEmailAccountSyncEnabled,
	updateEmailAiProvider,
} from './email';

const mockedApi = apiBase as unknown as {
	get: jest.Mock;
	post: jest.Mock;
	put: jest.Mock;
	delete: jest.Mock;
};

const sampleAccount = {
	id: 1,
	provider: 'google',
	address: 'owner@gmail.com',
	display_name: 'Owner',
	status: 'linked',
	sync_enabled: true,
	last_sync_at: null,
	last_error: '',
	created_at: '2026-06-12T10:00:00Z',
};

describe('service/email', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	it('lists e-mail accounts', async () => {
		mockedApi.get.mockResolvedValue({ data: [sampleAccount] });

		const result = await getEmailAccounts();

		expect(mockedApi.get).toHaveBeenCalledWith('/email/accounts');
		expect(result).toEqual([sampleAccount]);
	});

	it('deletes an account and returns the backend message', async () => {
		mockedApi.delete.mockResolvedValue({ data: { message: 'removida' } });

		const message = await deleteEmailAccount(1);

		expect(mockedApi.delete).toHaveBeenCalledWith('/email/accounts/1');
		expect(message).toBe('removida');
	});

	it('requests an immediate sync without a body and returns the backend message', async () => {
		mockedApi.post.mockResolvedValue({
			data: { job_id: 'job-1', message: 'sincronização iniciada' },
		});

		const message = await syncEmailAccountNow(3);

		expect(mockedApi.post).toHaveBeenCalledWith('/email/accounts/3/sync');
		expect(message).toBe('sincronização iniciada');
	});

	it('updates sync enabled', async () => {
		mockedApi.put.mockResolvedValue({});

		await updateEmailAccountSyncEnabled(2, false);

		expect(mockedApi.put).toHaveBeenCalledWith('/email/accounts/2/sync-enabled', {
			sync_enabled: false,
		});
	});

	it('creates the google auth url', async () => {
		mockedApi.post.mockResolvedValue({ data: { auth_url: 'https://accounts.google.com/x' } });

		const result = await createGoogleAuthUrl();

		expect(mockedApi.post).toHaveBeenCalledWith('/email/accounts/google/auth-url');
		expect(result.auth_url).toBe('https://accounts.google.com/x');
	});

	it('starts the microsoft device code flow', async () => {
		const dto = {
			user_code: 'ABC123',
			verification_uri: 'https://microsoft.com/devicelogin',
			expires_in: 900,
			message: 'abra e digite',
		};
		mockedApi.post.mockResolvedValue({ data: dto });

		const result = await startMicrosoftDeviceCode();

		expect(mockedApi.post).toHaveBeenCalledWith('/email/accounts/microsoft/device-code');
		expect(result).toEqual(dto);
	});

	it('reads the microsoft device code status', async () => {
		mockedApi.get.mockResolvedValue({ data: { status: 'pending' } });

		const result = await getMicrosoftDeviceCodeStatus();

		expect(mockedApi.get).toHaveBeenCalledWith('/email/accounts/microsoft/device-code/status');
		expect(result.status).toBe('pending');
	});

	it('reads the e-mail AI provider preference', async () => {
		mockedApi.get.mockResolvedValue({ data: { provider: 'ollama' } });

		const result = await getEmailAiProvider();

		expect(mockedApi.get).toHaveBeenCalledWith('/email/settings/provider');
		expect(result.provider).toBe('ollama');
	});

	it('updates the e-mail AI provider preference', async () => {
		mockedApi.put.mockResolvedValue({ data: { provider: 'anthropic' } });

		const result = await updateEmailAiProvider('anthropic');

		expect(mockedApi.put).toHaveBeenCalledWith('/email/settings/provider', {
			provider: 'anthropic',
		});
		expect(result.provider).toBe('anthropic');
	});

	it('reads the e-mail feature status', async () => {
		const status = {
			encryption_key_configured: true,
			google_configured: false,
			microsoft_configured: true,
		};
		mockedApi.get.mockResolvedValue({ data: status });

		const result = await getEmailFeatureStatus();

		expect(mockedApi.get).toHaveBeenCalledWith('/email/status');
		expect(result).toEqual(status);
	});

	it.each([
		['null', null],
		['a string', 'ok'],
		['an empty object', {}],
		['a missing flag', { encryption_key_configured: true, google_configured: true }],
		[
			'a non-boolean flag',
			{
				encryption_key_configured: 'yes',
				google_configured: true,
				microsoft_configured: true,
			},
		],
	])('rejects a malformed e-mail feature status (%s)', async (_label, payload) => {
		mockedApi.get.mockResolvedValue({ data: payload });

		await expect(getEmailFeatureStatus()).rejects.toThrow('invalid email status response');
	});

	it('lists e-mail messages with explicit page and page size', async () => {
		const page = {
			items: [],
			pagination: { page: 2, page_size: 50, has_next: false, has_prev: true },
		};
		mockedApi.get.mockResolvedValue({ data: page });

		const result = await getEmailMessages(2, 50);

		expect(mockedApi.get).toHaveBeenCalledWith('/email/messages', {
			params: { page: 2, page_size: 50 },
		});
		expect(result).toEqual(page);
	});

	it('sends only the filled filter parameters', async () => {
		mockedApi.get.mockResolvedValue({ data: { items: [] } });

		await getEmailMessages(1, 50, {
			accountId: 7,
			verdict: 'malicious',
			importance: undefined,
			pendingOnly: false,
		});

		expect(mockedApi.get).toHaveBeenCalledWith('/email/messages', {
			params: { page: 1, page_size: 50, account_id: 7, verdict: 'malicious' },
		});
	});

	it('sends every filter parameter when all are filled', async () => {
		mockedApi.get.mockResolvedValue({ data: { items: [] } });

		await getEmailMessages(3, 50, {
			accountId: 2,
			verdict: 'legitimate',
			importance: 'high',
			pendingOnly: true,
		});

		expect(mockedApi.get).toHaveBeenCalledWith('/email/messages', {
			params: {
				page: 3,
				page_size: 50,
				account_id: 2,
				verdict: 'legitimate',
				importance: 'high',
				pending_only: true,
			},
		});
	});

	it('turns a malformed messages payload into an error', async () => {
		mockedApi.get.mockResolvedValue({ data: { items: 'x' } });

		await expect(getEmailMessages(1, 50)).rejects.toThrow('invalid email messages response');
	});

	it('turns an empty messages payload into an error', async () => {
		mockedApi.get.mockResolvedValue({ data: undefined });

		await expect(getEmailMessages(1, 50)).rejects.toThrow('invalid email messages response');
	});

	it('turns absent summary arrays into empty lists', async () => {
		mockedApi.get.mockResolvedValue({ data: { message_id: 4, verdict: 'suspicious' } });

		const summary = await getEmailMessageSummary(4);

		expect(mockedApi.get).toHaveBeenCalledWith('/email/messages/4/summary');
		expect(summary.evidence).toEqual([]);
		expect(summary.prefilter_rules).toEqual([]);
		expect(summary.verdict).toBe('suspicious');
	});

	it.each([
		['evidence is not an array', { evidence: 'x' }],
		['prefilter_rules is not an array', { prefilter_rules: {} }],
		['the payload is not an object', 'oops'],
		['the payload is null', null],
	])('rejects a summary when %s', async (_label, data) => {
		mockedApi.get.mockResolvedValue({ data });

		await expect(getEmailMessageSummary(4)).rejects.toThrow(
			'invalid email message summary response'
		);
	});
});
