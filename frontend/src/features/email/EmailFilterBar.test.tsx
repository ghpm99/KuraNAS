import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import type { EmailAccountDto } from '@/types/email';
import EmailFilterBar from './EmailFilterBar';

const linkedAccount: EmailAccountDto = {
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

describe('EmailFilterBar', () => {
	it('renders without any backend and without accounts', () => {
		expect(() =>
			renderWithoutBackend(<EmailFilterBar filter={{}} accounts={[]} onChange={jest.fn()} />)
		).not.toThrow();

		expect(screen.getByLabelText('EMAIL_FILTER_ACCOUNT')).toBeInTheDocument();
		expect(screen.getByLabelText('EMAIL_FILTER_PENDING_ONLY')).not.toBeChecked();
	});

	it('lists the account addresses and reports the chosen one as a number', () => {
		const onChange = jest.fn();
		renderWithoutBackend(
			<EmailFilterBar filter={{}} accounts={[linkedAccount]} onChange={onChange} />
		);

		fireEvent.change(screen.getByLabelText('EMAIL_FILTER_ACCOUNT'), { target: { value: '7' } });

		expect(screen.getByRole('option', { name: 'conta@example.com' })).toBeInTheDocument();
		expect(onChange).toHaveBeenCalledWith({ accountId: 7 });
	});

	it('reports clearing a select as undefined and toggling pending', () => {
		const onChange = jest.fn();
		renderWithoutBackend(
			<EmailFilterBar filter={{ verdict: 'malicious' }} accounts={[]} onChange={onChange} />
		);

		fireEvent.change(screen.getByLabelText('EMAIL_FILTER_VERDICT'), { target: { value: '' } });
		fireEvent.click(screen.getByLabelText('EMAIL_FILTER_PENDING_ONLY'));

		expect(onChange).toHaveBeenNthCalledWith(1, { verdict: undefined });
		expect(onChange).toHaveBeenNthCalledWith(2, { pendingOnly: true });
	});
});
