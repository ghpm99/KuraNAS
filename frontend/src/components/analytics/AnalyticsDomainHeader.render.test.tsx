import { screen } from '@testing-library/react';
import AnalyticsDomainHeader from './AnalyticsDomainHeader';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('AnalyticsDomainHeader without a backend', () => {
    it('renders the overview heading on the analytics root', () => {
        renderWithoutBackend(<AnalyticsDomainHeader />, ['/analytics']);

        expect(screen.getByRole('heading')).toBeInTheDocument();
    });

    it('renders a heading on an unknown analytics path', () => {
        renderWithoutBackend(<AnalyticsDomainHeader />, ['/analytics/unknown-section']);

        expect(screen.getByRole('heading')).toBeInTheDocument();
    });
});
