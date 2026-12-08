import { fireEvent, screen, waitFor, within } from '@testing-library/react';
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
		expect(within(screen.getByRole('list')).getAllByText('conta@example.com')).toHaveLength(2);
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
		expect(
			within(screen.getByRole('list')).getByText('EMAIL_VERDICT_MALICIOUS')
		).toBeInTheDocument();
		expect(screen.getByText('EMAIL_STATUS_SPAM')).toBeInTheDocument();
		expect(screen.getByText('EMAIL_STATUS_PENDING')).toBeInTheDocument();
	});
});

describe('EmailScreen filters in the URL', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	const emptyPage = {
		data: {
			items: [],
			pagination: { page: 1, page_size: 50, has_next: false, has_prev: false },
		},
	};

	const lastMessagesParams = () => messagesCalls().slice(-1)[0]?.[1]?.params;

	it('filters the first call with the filters already in the URL', async () => {
		routeRequests({ messages: () => Promise.resolve(buildPage([1], 1, false)) });

		renderWithoutBackend(<EmailScreen />, [
			'/email?account_id=7&verdict=suspicious&importance=high&pending_only=true',
		]);

		expect(await screen.findByText('Assunto 1')).toBeInTheDocument();
		expect(messagesCalls()).toHaveLength(1);
		expect(messagesCalls()[0][1].params).toEqual({
			page: 1,
			page_size: 50,
			account_id: 7,
			verdict: 'suspicious',
			importance: 'high',
			pending_only: true,
		});
	});

	it('ignores invalid values in the URL and does not send them', async () => {
		routeRequests({ messages: () => Promise.resolve(buildPage([1], 1, false)) });

		renderWithoutBackend(<EmailScreen />, [
			'/email?account_id=-3&verdict=spam&importance=urgent&pending_only=maybe',
		]);

		expect(await screen.findByText('Assunto 1')).toBeInTheDocument();
		expect(messagesCalls()[0][1].params).toEqual({ page: 1, page_size: 50 });
	});

	it.each([
		['EMAIL_FILTER_ACCOUNT', '7', { account_id: 7 }],
		['EMAIL_FILTER_VERDICT', 'malicious', { verdict: 'malicious' }],
		['EMAIL_FILTER_IMPORTANCE', 'low', { importance: 'low' }],
	])(
		'choosing %s sends the parameter and restarts at page 1',
		async (label, option, expected) => {
			intersectOnObserve();
			routeRequests({
				messages: (page) =>
					Promise.resolve(
						page === 1 ? buildPage([1], 1, true) : buildPage([2], 2, false)
					),
			});
			renderWithoutBackend(<EmailScreen />);
			expect(await screen.findByText('Assunto 1')).toBeInTheDocument();
			await waitFor(() => expect(lastMessagesParams().page).toBe(2));

			fireEvent.change(screen.getByLabelText(label), { target: { value: option } });

			await waitFor(() =>
				expect(messagesCalls().map(([, config]) => config.params)).toContainEqual({
					page: 1,
					page_size: 50,
					...expected,
				})
			);
		}
	);

	it('choosing only pending sends pending_only and combines with other filters', async () => {
		routeRequests({ messages: () => Promise.resolve(buildPage([1], 1, false)) });
		renderWithoutBackend(<EmailScreen />);
		expect(await screen.findByText('Assunto 1')).toBeInTheDocument();

		fireEvent.click(screen.getByLabelText('EMAIL_FILTER_PENDING_ONLY'));
		await waitFor(() => expect(lastMessagesParams().pending_only).toBe(true));
		fireEvent.change(screen.getByLabelText('EMAIL_FILTER_VERDICT'), {
			target: { value: 'legitimate' },
		});

		await waitFor(() =>
			expect(lastMessagesParams()).toEqual({
				page: 1,
				page_size: 50,
				verdict: 'legitimate',
				pending_only: true,
			})
		);
	});

	it('shows the filtered empty state and clearing the filters reloads without parameters', async () => {
		routeRequests({
			messages: () =>
				Promise.resolve(lastRequestHasFilter() ? emptyPage : buildPage([1], 1, false)),
		});
		renderWithoutBackend(<EmailScreen />, ['/email?verdict=malicious']);

		expect(await screen.findByText('EMAIL_FILTER_EMPTY_TITLE')).toBeInTheDocument();
		expect(screen.queryByText('EMAIL_EMPTY_TITLE')).not.toBeInTheDocument();

		fireEvent.click(screen.getByRole('button', { name: 'EMAIL_FILTER_CLEAR' }));

		expect(await screen.findByText('Assunto 1')).toBeInTheDocument();
		expect(lastMessagesParams()).toEqual({ page: 1, page_size: 50 });
	});

	it('keeps the general empty state when no filter is active', async () => {
		routeRequests({ messages: () => Promise.resolve(emptyPage) });

		renderWithoutBackend(<EmailScreen />);

		expect(await screen.findByText('EMAIL_EMPTY_TITLE')).toBeInTheDocument();
		expect(screen.queryByText('EMAIL_FILTER_CLEAR')).not.toBeInTheDocument();
	});

	it('shows the server message when the filter is rejected with 400', async () => {
		routeRequests({
			messages: () =>
				Promise.reject({
					response: { status: 400, data: { error: 'filtro inválido', field: 'verdict' } },
				}),
		});

		renderWithoutBackend(<EmailScreen />, ['/email?verdict=malicious']);

		expect(await screen.findByText('filtro inválido')).toBeInTheDocument();
	});

	describe('message from a notification', () => {
		const summaryCalls = () =>
			mockGet.mock.calls.filter(([url]) => url === '/email/messages/7/summary');

		const routeWithSummary = (messageIds: number[]) => {
			mockGet.mockImplementation((url: string) => {
				if (url === '/email/status') return Promise.resolve({ data: enabledStatus });
				if (url === '/email/accounts') return Promise.resolve({ data: [linkedAccount] });
				if (url === '/email/messages') {
					return Promise.resolve(buildPage(messageIds, 1, false));
				}
				if (url === '/email/messages/7/summary') {
					return Promise.resolve({
						data: { verdict: 'legitimate', summary: 'Resumo da sete', risk_score: 0 },
					});
				}
				return Promise.reject(new Error('unexpected url'));
			});
		};

		it('opens the panel, fetches the summary once and closes it without filtering the list', async () => {
			routeWithSummary([1, 2]);
			renderWithoutBackend(<EmailScreen />, ['/email?message=7']);

			expect(await screen.findByText('EMAIL_FOCUSED_MESSAGE_TITLE')).toBeInTheDocument();
			expect(await screen.findByText('Resumo da sete')).toBeInTheDocument();
			expect(summaryCalls()).toHaveLength(1);
			expect(lastMessagesParams()).toEqual({ page: 1, page_size: 50 });

			fireEvent.click(screen.getByRole('button', { name: 'EMAIL_FOCUSED_MESSAGE_CLOSE' }));

			await waitFor(() =>
				expect(screen.queryByText('EMAIL_FOCUSED_MESSAGE_TITLE')).not.toBeInTheDocument()
			);
			expect(screen.getByText('Assunto 1')).toBeInTheDocument();
		});

		it('keeps the other filters when closing the panel', async () => {
			routeWithSummary([1]);
			renderWithoutBackend(<EmailScreen />, ['/email?message=7&verdict=malicious']);

			await screen.findByText('EMAIL_FOCUSED_MESSAGE_TITLE');
			fireEvent.click(screen.getByRole('button', { name: 'EMAIL_FOCUSED_MESSAGE_CLOSE' }));

			await waitFor(() =>
				expect(screen.queryByText('EMAIL_FOCUSED_MESSAGE_TITLE')).not.toBeInTheDocument()
			);
			expect(lastMessagesParams()).toEqual({
				page: 1,
				page_size: 50,
				verdict: 'malicious',
			});
		});

		it('highlights the row of the message when it is in the list and scrolls it into view', async () => {
			const scrollIntoView = jest.fn();
			Element.prototype.scrollIntoView = scrollIntoView;
			routeWithSummary([1, 7]);
			renderWithoutBackend(<EmailScreen />, ['/email?message=7']);

			const focusedRow = (await screen.findByText('Assunto 7')).closest('li');
			const otherRow = screen.getByText('Assunto 1').closest('li');

			expect(focusedRow?.className).toContain('rowFocused');
			expect(otherRow?.className).not.toContain('rowFocused');
			expect(scrollIntoView).toHaveBeenCalledTimes(1);
		});

		it('ignores an invalid message parameter', async () => {
			routeWithSummary([1]);
			renderWithoutBackend(<EmailScreen />, ['/email?message=abc']);

			expect(await screen.findByText('Assunto 1')).toBeInTheDocument();
			expect(screen.queryByText('EMAIL_FOCUSED_MESSAGE_TITLE')).not.toBeInTheDocument();
			expect(summaryCalls()).toHaveLength(0);
		});

		it('does not show the panel when the integration is off', async () => {
			routeRequests({
				status: { ...enabledStatus, encryption_key_configured: false },
				messages: () => Promise.reject(new Error('must not be called')),
			});
			renderWithoutBackend(<EmailScreen />, ['/email?message=7']);

			expect(await screen.findByText('EMAIL_DISABLED_TITLE')).toBeInTheDocument();
			expect(screen.queryByText('EMAIL_FOCUSED_MESSAGE_TITLE')).not.toBeInTheDocument();
		});

		it('does not show the panel when there are no linked accounts', async () => {
			routeRequests({
				accounts: [],
				messages: () => Promise.resolve(buildPage([], 1, false)),
			});
			renderWithoutBackend(<EmailScreen />, ['/email?message=7']);

			expect(await screen.findByText('EMAIL_NO_ACCOUNTS_TITLE')).toBeInTheDocument();
			expect(screen.queryByText('EMAIL_FOCUSED_MESSAGE_TITLE')).not.toBeInTheDocument();
		});
	});

	function lastRequestHasFilter() {
		const params = lastMessagesParams();
		return Boolean(params && 'verdict' in params);
	}
});
