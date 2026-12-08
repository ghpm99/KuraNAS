import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { EmailMessageDto } from '@/types/email';
import EmailMessageRow from './EmailMessageRow';

const buildMessage = (overrides: Partial<EmailMessageDto> = {}): EmailMessageDto => ({
	id: 1,
	account_id: 7,
	sender_name: 'Maria',
	sender_address: 'maria@example.com',
	subject: 'Reunião',
	snippet: 'trecho',
	received_at: '2026-06-12T10:00:00Z',
	status: 'analyzed',
	...overrides,
});

describe('EmailMessageRow', () => {
	it('renders a partial message without crashing', () => {
		const partialMessage = { id: 1 } as unknown as EmailMessageDto;

		expect(() =>
			renderWithoutBackend(
				<ul>
					<EmailMessageRow message={partialMessage} />
				</ul>
			)
		).not.toThrow();

		expect(screen.getByText('EMAIL_NO_SUBJECT')).toBeInTheDocument();
	});

	it('shows sender name, subject and account address', () => {
		renderWithoutBackend(
			<ul>
				<EmailMessageRow message={buildMessage()} accountAddress="eu@example.com" />
			</ul>
		);

		expect(screen.getByText('Maria')).toBeInTheDocument();
		expect(screen.getByText('Reunião')).toBeInTheDocument();
		expect(screen.getByText('eu@example.com')).toBeInTheDocument();
	});

	it('falls back to the sender address and omits the account when unknown', () => {
		renderWithoutBackend(
			<ul>
				<EmailMessageRow message={buildMessage({ sender_name: '' })} />
			</ul>
		);

		expect(screen.getByText('maria@example.com')).toBeInTheDocument();
		expect(screen.queryByText('eu@example.com')).not.toBeInTheDocument();
	});

	it('shows the summary and importance only with a legitimate verdict summary', () => {
		renderWithoutBackend(
			<ul>
				<EmailMessageRow
					message={buildMessage({
						verdict: 'legitimate',
						importance: 'high',
						summary: 'Resumo da mensagem',
					})}
				/>
			</ul>
		);

		expect(screen.getByText('EMAIL_VERDICT_LEGITIMATE')).toBeInTheDocument();
		expect(screen.getByText('EMAIL_IMPORTANCE_HIGH')).toBeInTheDocument();
		expect(screen.getByText('Resumo da mensagem')).toBeInTheDocument();
	});

	it.each(['suspicious', 'malicious'] as const)(
		'hides the summary of a %s message',
		(verdict) => {
			renderWithoutBackend(
				<ul>
					<EmailMessageRow message={buildMessage({ verdict, summary: 'não mostrar' })} />
				</ul>
			);

			expect(
				screen.getByText(
					verdict === 'suspicious'
						? 'EMAIL_VERDICT_SUSPICIOUS'
						: 'EMAIL_VERDICT_MALICIOUS'
				)
			).toBeInTheDocument();
			expect(screen.queryByText('não mostrar')).not.toBeInTheDocument();
		}
	);

	it('shows its own badge for pre-filtered spam and for pending messages', () => {
		const { unmount } = renderWithoutBackend(
			<ul>
				<EmailMessageRow message={buildMessage({ status: 'prefiltered_spam' })} />
			</ul>
		);
		expect(screen.getByText('EMAIL_STATUS_SPAM')).toBeInTheDocument();
		unmount();

		renderWithoutBackend(
			<ul>
				<EmailMessageRow message={buildMessage({ status: 'pending' })} />
			</ul>
		);
		expect(screen.getByText('EMAIL_STATUS_PENDING')).toBeInTheDocument();
	});

	it('renders e-mail text as plain text, never as a link', () => {
		renderWithoutBackend(
			<ul>
				<EmailMessageRow
					message={buildMessage({
						subject: 'veja http://evil.example/x',
						verdict: 'legitimate',
						summary: '<a href="http://evil.example">clique</a>',
					})}
				/>
			</ul>
		);

		expect(screen.queryByRole('link')).not.toBeInTheDocument();
	});
});
