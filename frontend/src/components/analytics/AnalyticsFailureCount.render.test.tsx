import { screen } from '@testing-library/react';
import AnalyticsFailureCount from './AnalyticsFailureCount';
import { renderWithoutBackend } from '@/shared/test/renderWithoutBackend';

describe('AnalyticsFailureCount without a backend', () => {
    it('renders a positive count as a link to the failures block', () => {
        renderWithoutBackend(<AnalyticsFailureCount count={3} stage="thumbnail" />);

        expect(screen.getByRole('link', { name: '3' })).toHaveAttribute(
            'href',
            expect.stringContaining('stage=thumbnail')
        );
    });

    it('renders a positive count without a stage as a link', () => {
        renderWithoutBackend(<AnalyticsFailureCount count={2} />);

        expect(screen.getByRole('link', { name: '2' })).toBeInTheDocument();
    });

    it('renders a zero count as plain text without a link', () => {
        renderWithoutBackend(<AnalyticsFailureCount count={0} />);

        expect(screen.getByText('0')).toBeInTheDocument();
        expect(screen.queryByRole('link')).not.toBeInTheDocument();
    });
});
