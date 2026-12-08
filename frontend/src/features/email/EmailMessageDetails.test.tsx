import { fireEvent, screen, waitFor } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { EmailMessageDto } from '@/types/email';
import EmailMessageDetails from './EmailMessageDetails';
import EmailMessageRow from './EmailMessageRow';

const mockGet = jest.fn();

jest.mock('@/service', () => ({
	apiBase: { get: (...args: unknown[]) => mockGet(...args) },
}));

const buildMessage = (overrides: Partial<EmailMessageDto> = {}): EmailMessageDto => ({
	id: 9,
	account_id: 7,
	sender_name: 'Maria',
	sender_address: 'maria@example.com',
	subject: 'Assunto',
	snippet: '',
	received_at: '2026-06-12T10:00:00Z',
	status: 'analyzed',
	verdict: 'suspicious',
	...overrides,
});

const buildSummary = (overrides: Record<string, unknown> = {}) => ({
	message_id: 9,
	verdict: 'suspicious',
	risk_score: 72,
	evidence: ['Pede senha', 'Domínio recém criado'],
	summary: '',
	importance: 'normal',
	provider_used: 'ollama',
	model_used: 'llama3',
	prefilter_rules: [],
	...overrides,
});

const translationCatalog = { EMAIL_PREFILTER_RULE_DMARC_FAIL: 'Autenticação DMARC falhou' };

const respondToSummary = (respond: () => Promise<unknown>) => {
	mockGet.mockImplementation((url: string) => {
		if (url === '/configuration/translation')
			return Promise.resolve({ data: translationCatalog });
		if (url === '/email/messages/9/summary') return respond();
		return Promise.reject(new Error('unexpected url'));
	});
};

const summaryCalls = () =>
	mockGet.mock.calls.filter(([url]) => url === '/email/messages/9/summary');

const renderRow = (message: EmailMessageDto = buildMessage()) =>
	renderWithoutBackend(
		<ul>
			<EmailMessageRow message={message} />
		</ul>
	);

const expandRow = () =>
	fireEvent.click(screen.getByRole('button', { name: 'EMAIL_DETAILS_TOGGLE' }));

describe('EmailMessageDetails', () => {
	beforeEach(() => {
		jest.clearAllMocks();
	});

	it('renders without any backend', async () => {
		mockGet.mockRejectedValue(new Error('no backend'));

		expect(() => renderWithoutBackend(<EmailMessageDetails messageId={9} />)).not.toThrow();

		expect(await screen.findByText('EMAIL_DETAILS_LOAD_ERROR')).toBeInTheDocument();
	});

	it('does not fetch before expanding and fetches once after', async () => {
		respondToSummary(() => Promise.resolve({ data: buildSummary() }));
		renderRow();

		expect(summaryCalls()).toHaveLength(0);
		expect(screen.getByRole('button', { name: 'EMAIL_DETAILS_TOGGLE' })).toHaveAttribute(
			'aria-expanded',
			'false'
		);

		expandRow();

		expect(await screen.findByText('Pede senha')).toBeInTheDocument();
		expect(screen.getByText('Domínio recém criado')).toBeInTheDocument();
		expect(screen.getByText('EMAIL_DETAILS_WHY_FLAGGED')).toBeInTheDocument();
		expect(screen.getByRole('button', { name: 'EMAIL_DETAILS_TOGGLE' })).toHaveAttribute(
			'aria-expanded',
			'true'
		);
		expect(summaryCalls()).toHaveLength(1);
	});

	it('expands when the row itself is clicked', async () => {
		respondToSummary(() => Promise.resolve({ data: buildSummary() }));
		renderRow();

		fireEvent.click(screen.getByText('Assunto'));

		expect(await screen.findByText('Pede senha')).toBeInTheDocument();
	});

	it('shows the summary of a legitimate message', async () => {
		respondToSummary(() =>
			Promise.resolve({
				data: buildSummary({
					verdict: 'legitimate',
					evidence: [],
					summary: 'Convite para reunião de sexta',
				}),
			})
		);
		renderRow(buildMessage({ verdict: 'legitimate' }));

		expandRow();

		expect(await screen.findByText('Convite para reunião de sexta')).toBeInTheDocument();
		expect(screen.queryByText('EMAIL_DETAILS_WHY_FLAGGED')).not.toBeInTheDocument();
	});

	it('shows the translated pre-filter rules of a spam message and the raw name of unknown ones', async () => {
		respondToSummary(() =>
			Promise.resolve({
				data: buildSummary({
					verdict: '',
					evidence: [],
					prefilter_rules: ['dmarc_fail', 'regra_nova'],
				}),
			})
		);
		renderRow(buildMessage({ status: 'prefiltered_spam', verdict: '' }));

		expandRow();

		expect(await screen.findByText('Autenticação DMARC falhou')).toBeInTheDocument();
		expect(screen.getByText('regra_nova')).toBeInTheDocument();
		expect(screen.getByText('EMAIL_DETAILS_PREFILTER_RULES')).toBeInTheDocument();
	});

	it('shows the server message for a message not analyzed yet', async () => {
		respondToSummary(() =>
			Promise.reject({
				response: { status: 404, data: { error: 'Esta mensagem ainda não foi analisada' } },
			})
		);
		renderRow(buildMessage({ status: 'pending', verdict: '' }));

		expandRow();

		expect(
			await screen.findByText('Esta mensagem ainda não foi analisada')
		).toBeInTheDocument();
		expect(screen.queryByText('EMAIL_DETAILS_LOAD_ERROR')).not.toBeInTheDocument();
	});

	it('shows the server error and retries the request', async () => {
		respondToSummary(() =>
			summaryCalls().length === 1
				? Promise.reject({
						response: { status: 500, data: { error: 'Falha no servidor' } },
					})
				: Promise.resolve({ data: buildSummary() })
		);
		renderRow();

		expandRow();
		expect(await screen.findByText('Falha no servidor')).toBeInTheDocument();
		fireEvent.click(screen.getByRole('button', { name: 'Tentar novamente' }));

		expect(await screen.findByText('Pede senha')).toBeInTheDocument();
		expect(summaryCalls()).toHaveLength(2);
	});

	it('uses the cache when collapsing and expanding again', async () => {
		respondToSummary(() => Promise.resolve({ data: buildSummary() }));
		renderRow();

		expandRow();
		await screen.findByText('Pede senha');
		expandRow();
		await waitFor(() => expect(screen.queryByText('Pede senha')).not.toBeInTheDocument());
		expandRow();

		expect(await screen.findByText('Pede senha')).toBeInTheDocument();
		expect(summaryCalls()).toHaveLength(1);
	});

	it('never renders a link even when the content contains a URL', async () => {
		respondToSummary(() =>
			Promise.resolve({
				data: buildSummary({
					verdict: 'malicious',
					evidence: ['Leva a https://phishing.example.com/login'],
					summary: 'veja https://phishing.example.com',
				}),
			})
		);
		renderRow(buildMessage({ verdict: 'malicious' }));

		expandRow();

		expect(await screen.findByText(/phishing\.example\.com\/login/)).toBeInTheDocument();
		expect(screen.queryByRole('link')).toBeNull();
	});
});
