import { screen, waitFor } from '@testing-library/react';
import AnalyticsContent from './AnalyticsContent';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('AnalyticsContent without a backend', () => {
    it.each([
        ['overview', '/analytics', 'ANALYTICS_OVERVIEW_TITLE'],
        ['library', '/analytics/library', 'ANALYTICS_LIBRARY_TITLE'],
    ])('mounts the %s route and settles on block errors', async (_section, path, titleKey) => {
        renderWithoutBackend(<AnalyticsContent />, [path]);

        expect(screen.getByText(titleKey)).toBeInTheDocument();
        await waitFor(() =>
            expect(screen.getAllByRole('button', { name: /Tentar novamente/ }).length).toBeGreaterThan(1)
        );
        expect(screen.queryByText('0 B')).not.toBeInTheDocument();
    });

    it('mounts the largest files route and settles on its error state', async () => {
        renderWithoutBackend(<AnalyticsContent />, ['/analytics/largest']);

        expect(await screen.findByText('ANALYTICS_LARGEST_ERROR_TITLE')).toBeInTheDocument();
    });

    it('mounts the duplicates route without throwing', async () => {
        renderWithoutBackend(<AnalyticsContent />, ['/analytics/duplicates']);

        expect((await screen.findAllByRole('button')).length).toBeGreaterThan(0);
    });
});
