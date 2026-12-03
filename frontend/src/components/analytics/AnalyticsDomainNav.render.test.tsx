import { screen } from '@testing-library/react';
import AnalyticsDomainNav from './AnalyticsDomainNav';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('AnalyticsDomainNav without a backend', () => {
    it('renders the navigation with one link per analytics section', () => {
        renderWithoutBackend(<AnalyticsDomainNav />, ['/analytics']);

        expect(screen.getByRole('navigation')).toBeInTheDocument();
        expect(screen.getAllByRole('link').length).toBeGreaterThan(1);
    });

    it('renders the navigation on an unknown analytics path', () => {
        renderWithoutBackend(<AnalyticsDomainNav />, ['/analytics/unknown-section']);

        expect(screen.getByRole('navigation')).toBeInTheDocument();
    });
});
