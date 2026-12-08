import { fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import EmailScreen from './EmailScreen';

const mockGet = jest.fn();

jest.mock('@/service', () => ({
	apiBase: { get: (...args: unknown[]) => mockGet(...args) },
}));

const enabledStatus = {
	encryption_key_configured: true,
	google_configured: true,
	microsoft_configured: true,
};

const linkedAccount = {
	id: 7,
	provider: 'google',
	address: 'conta@example.com',
	display_name: '',
	status: 'linked',
	sync_enabled: true,
	last_sync_at: null,
	last_error: '',
	created_at: '2026-06-12T10:00:00Z',
};

const buildMessage = (id: number, overrides: Record<string, unknown> = {}) => ({
	id,
	account_id: 7,
	sender_name: `Remetente ${id}`,
	sender_address: `r${id}@example.com`,
	subject: `Assunto ${id}`,
	snippet: '',
	received_at: '2026-06-12T10:00:00Z',
	status: 'analyzed',
	verdict: 'legitimate',
	importance: '',
	summary: '',
	...overrides,
});

const buildPage = (messageIds: number[], page: number, hasNext: boolean) => ({
	data: {
		items: messageIds.map((id) => buildMessage(id)),
		pagination: { page, page_size: 50, has_next: hasNext, has_prev: page > 1 },
	},
});

type Backend = {
	status?: unknown;
	accounts?: unknown[];
	messages: (page: number) => unknown;
};

const routeRequests = ({
	status = enabledStatus,
	accounts = [linkedAccount],
	messages,
}: Backend) => {
	mockGet.mockImplementation((url: string, config?: { params?: { page?: number } }) => {
		if (url === '/email/status') return Promise.resolve({ data: status });
		if (url === '/email/accounts') return Promise.resolve({ data: accounts });
		if (url === '/email/messages') return messages(config?.params?.page ?? 1);
		return Promise.reject(new Error('unexpected url'));
	});
};

const messagesCalls = () => mockGet.mock.calls.filter(([url]) => url === '/email/messages');

const intersectOnObserve = () => {
	window.IntersectionObserver = class {
		constructor(private readonly onIntersect: IntersectionObserverCallback) {}
		observe() {
			this.onIntersect(
				[{ isIntersecting: true } as IntersectionObserverEntry],
				this as unknown as IntersectionObserver
			);
		}
		unobserve() {}
		disconnect() {}
		takeRecords() {
			return [];
		}
	} as unknown as typeof IntersectionObserver;
};

describe('EmailScreen', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	it('renders without any backend', async () => {
		mockGet.mockRejectedValue(new Error('no backend'));

		expect(() => renderWithoutBackend(<EmailScreen />)).not.toThrow();

		expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('NAV_EMAIL');
		expect(await screen.findByRole('alert')).toBeInTheDocument();
	});

	it('survives a status payload without fields', async () => {
		mockGet.mockResolvedValue({ data: {} });

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByRole('alert')).toBeInTheDocument();
	});

	it('requests the first page with explicit page and page size and lists the messages', async () => {
		routeRequests({ messages: () => Promise.resolve(buildPage([1, 2], 1, false)) });

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByText('Assunto 1')).toBeInTheDocument();
		expect(screen.getByText('Assunto 2')).toBeInTheDocument();
		expect(mockGet).toHaveBeenCalledWith('/email/messages', {
			params: { page: 1, page_size: 50 },
		});
		expect(screen.getAllByText('conta@example.com')).toHaveLength(2);
		expect(screen.getByText('EMAIL_TOTAL')).toBeInTheDocument();
	});

	it('loads the next page when the end of the list is reached', async () => {
		intersectOnObserve();
		routeRequests({
			messages: (page) =>
				Promise.resolve(page === 1 ? buildPage([1], 1, true) : buildPage([2], 2, false)),
		});

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByText('Assunto 2')).toBeInTheDocument();
		expect(screen.getByText('Assunto 1')).toBeInTheDocument();
		expect(mockGet).toHaveBeenCalledWith('/email/messages', {
			params: { page: 2, page_size: 50 },
		});
	});

	it('keeps the first page when the second fails and retries only that page', async () => {
		intersectOnObserve();
		let secondPageAttempts = 0;
		routeRequests({
			messages: (page) => {
				if (page === 1) return Promise.resolve(buildPage([1], 1, true));
				secondPageAttempts += 1;
				if (secondPageAttempts === 1) {
					return Promise.reject({ response: { data: { error: 'falhou no servidor' } } });
				}
				return Promise.resolve(buildPage([2], 2, false));
			},
		});

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByText('falhou no servidor')).toBeInTheDocument();
		expect(screen.getByText('Assunto 1')).toBeInTheDocument();
		const callsBeforeRetry = messagesCalls().length;

		fireEvent.click(screen.getByRole('button', { name: 'Tentar novamente' }));

		expect(await screen.findByText('Assunto 2')).toBeInTheDocument();
		expect(screen.getByText('Assunto 1')).toBeInTheDocument();
		const retryCalls = messagesCalls().slice(callsBeforeRetry);
		expect(retryCalls.every(([, config]) => config.params.page === 2)).toBe(true);
	});

	it('shows the server error with a retry when the first page fails', async () => {
		let attempts = 0;
		routeRequests({
			messages: () => {
				attempts += 1;
				if (attempts === 1) {
					return Promise.reject({ response: { data: { error: 'servidor caiu' } } });
				}
				return Promise.resolve(buildPage([1], 1, false));
			},
		});

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByText('servidor caiu')).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'Tentar novamente' }));

		expect(await screen.findByText('Assunto 1')).toBeInTheDocument();
	});

	it('reloads from the first page', async () => {
		let firstPageVersion = 1;
		routeRequests({
			messages: () =>
				Promise.resolve({
					data: {
						items: [
							buildMessage(firstPageVersion, {
								subject: `Versão ${firstPageVersion}`,
							}),
						],
						pagination: { page: 1, page_size: 50, has_next: false, has_prev: false },
					},
				}),
		});

		renderWithoutBackend(<EmailScreen />);
		expect(await screen.findByText('Versão 1')).toBeInTheDocument();

		firstPageVersion = 2;
		fireEvent.click(screen.getByRole('button', { name: /EMAIL_RELOAD/ }));

		expect(await screen.findByText('Versão 2')).toBeInTheDocument();
		const lastCall = messagesCalls().slice(-1)[0];
		expect(lastCall?.[1]).toEqual({ params: { page: 1, page_size: 50 } });
	});

	it('does not call the messages endpoint when the integration is off', async () => {
		routeRequests({
			status: { ...enabledStatus, encryption_key_configured: false },
			messages: () => Promise.reject(new Error('must not be called')),
		});

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByText('EMAIL_DISABLED_TITLE')).toBeInTheDocument();
		expect(screen.getByRole('link', { name: 'EMAIL_OPEN_SETTINGS' })).toHaveAttribute(
			'href',
			'/settings#email'
		);
		fireEvent.click(screen.getByRole('button', { name: /EMAIL_RELOAD/ }));
		await waitFor(() =>
			expect(mockGet.mock.calls.filter(([url]) => url === '/email/status').length).toBe(2)
		);
		expect(messagesCalls()).toHaveLength(0);
	});

	it('explains the empty state when there are no linked accounts', async () => {
		routeRequests({
			accounts: [],
			messages: () => Promise.resolve(buildPage([], 1, false)),
		});

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByText('EMAIL_NO_ACCOUNTS_TITLE')).toBeInTheDocument();
		expect(screen.getByRole('link', { name: 'EMAIL_OPEN_SETTINGS' })).toHaveAttribute(
			'href',
			'/settings#email'
		);
	});

	it('shows the empty state when there are accounts but no messages', async () => {
		routeRequests({ messages: () => Promise.resolve(buildPage([], 1, false)) });

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByText('EMAIL_EMPTY_TITLE')).toBeInTheDocument();
	});

	it('survives a messages payload without pagination', async () => {
		routeRequests({ messages: () => Promise.resolve({ data: { items: [buildMessage(1)] } }) });

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByText('Assunto 1')).toBeInTheDocument();
	});

	it('shows the summary only for legitimate messages and own badges for spam and pending', async () => {
		routeRequests({
			messages: () =>
				Promise.resolve({
					data: {
						items: [
							buildMessage(1, { summary: 'resumo legítimo' }),
							buildMessage(2, { verdict: 'malicious', summary: 'resumo malicioso' }),
							buildMessage(3, { status: 'prefiltered_spam', verdict: '' }),
							buildMessage(4, { status: 'pending', verdict: '' }),
						],
						pagination: { page: 1, page_size: 50, has_next: false, has_prev: false },
					},
				}),
		});

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByText('resumo legítimo')).toBeInTheDocument();
		expect(screen.queryByText('resumo malicioso')).not.toBeInTheDocument();
		expect(screen.getByText('EMAIL_VERDICT_MALICIOUS')).toBeInTheDocument();
		expect(screen.getByText('EMAIL_STATUS_SPAM')).toBeInTheDocument();
		expect(screen.getByText('EMAIL_STATUS_PENDING')).toBeInTheDocument();
	});
});
