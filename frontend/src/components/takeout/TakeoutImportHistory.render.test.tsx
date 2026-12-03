import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import TakeoutImportHistory from './TakeoutImportHistory';

describe('TakeoutImportHistory without mocks', () => {
	it('renders the title against an absent backend without crashing', () => {
		const { container } = renderWithoutBackend(<TakeoutImportHistory />);

		expect(screen.getByText('TAKEOUT_HISTORY_TITLE')).toBeInTheDocument();
		expect(container.textContent).not.toContain('undefined');
	});
});
