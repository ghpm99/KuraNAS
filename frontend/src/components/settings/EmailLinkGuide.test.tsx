import { fireEvent, render, screen } from '@testing-library/react';
import EmailLinkGuide from './EmailLinkGuide';

describe('components/settings/EmailLinkGuide', () => {
	it('renders closed with only its title', () => {
		render(<EmailLinkGuide title="Como vincular" steps={['Abrir', 'Autorizar']} />);

		expect(screen.getByRole('button', { name: 'Como vincular' })).toHaveAttribute(
			'aria-expanded',
			'false'
		);
		expect(screen.queryByRole('list')).not.toBeInTheDocument();
	});

	it('renders without steps', () => {
		render(<EmailLinkGuide title="Como vincular" steps={[]} />);
		fireEvent.click(screen.getByRole('button', { name: 'Como vincular' }));

		expect(screen.getByRole('list')).toBeEmptyDOMElement();
	});

	it('toggles the ordered steps', () => {
		render(<EmailLinkGuide title="Como vincular" steps={['Abrir', 'Autorizar']} />);
		const guideToggle = screen.getByRole('button', { name: 'Como vincular' });

		fireEvent.click(guideToggle);
		expect(screen.getAllByRole('listitem').map((step) => step.textContent)).toEqual([
			'Abrir',
			'Autorizar',
		]);

		fireEvent.click(guideToggle);
		expect(screen.queryByRole('list')).not.toBeInTheDocument();
	});
});
