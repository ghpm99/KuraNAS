import { fireEvent, screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import EmailFocusedMessagePanel from './EmailFocusedMessagePanel';

describe('EmailFocusedMessagePanel', () => {
	it('renders without any backend', async () => {
		expect(() =>
			renderWithoutBackend(<EmailFocusedMessagePanel messageId={7} onClose={jest.fn()} />)
		).not.toThrow();

		expect(
			screen.getByRole('heading', { name: 'EMAIL_FOCUSED_MESSAGE_TITLE' })
		).toBeInTheDocument();
		expect(await screen.findByRole('alert')).toBeInTheDocument();
	});

	it('calls onClose from the close button', () => {
		const onClose = jest.fn();
		renderWithoutBackend(<EmailFocusedMessagePanel messageId={7} onClose={onClose} />);

		fireEvent.click(screen.getByRole('button', { name: 'EMAIL_FOCUSED_MESSAGE_CLOSE' }));

		expect(onClose).toHaveBeenCalledTimes(1);
	});
});
