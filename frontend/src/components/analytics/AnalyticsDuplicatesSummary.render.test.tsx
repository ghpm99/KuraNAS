import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsDuplicatesSummary from './AnalyticsDuplicatesSummary';

describe('AnalyticsDuplicatesSummary without a backend', () => {
    it('mounts without crashing and shows an error with retry instead of zeros', async () => {
        renderWithoutBackend(<AnalyticsDuplicatesSummary />);

        expect(await screen.findByRole('button')).toBeInTheDocument();
        expect(screen.queryByText('0 B')).not.toBeInTheDocument();
        expect(screen.queryByText('0')).not.toBeInTheDocument();
    });
});
