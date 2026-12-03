import { screen } from '@testing-library/react';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';
import AnalyticsIndexingHealth from './AnalyticsIndexingHealth';

describe('AnalyticsIndexingHealth without a backend', () => {
    it('mounts without crashing and shows an error with retry instead of zeros', async () => {
        renderWithoutBackend(<AnalyticsIndexingHealth />);

        expect(await screen.findByRole('button')).toBeInTheDocument();
        expect(screen.queryByText(/ANALYTICS_ERRORS_24H.*0/)).not.toBeInTheDocument();
        expect(screen.queryByText('ANALYTICS_ACTION_REINDEX')).not.toBeInTheDocument();
    });
});
