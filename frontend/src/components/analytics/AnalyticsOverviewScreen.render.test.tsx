import { screen, waitFor } from '@testing-library/react';
import AnalyticsOverviewScreen from './AnalyticsOverviewScreen';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('AnalyticsOverviewScreen without a backend', () => {
    it('mounts with its title and every block showing its own error with retry', async () => {
        renderWithoutBackend(<AnalyticsOverviewScreen />);

        expect(screen.getByText('ANALYTICS_OVERVIEW_TITLE')).toBeInTheDocument();
        await waitFor(() =>
            expect(screen.getAllByRole('button', { name: /Tentar novamente/ }).length).toBeGreaterThan(1)
        );
        expect(screen.queryByText('0 B')).not.toBeInTheDocument();
    });
});
